// bescheidFormular.svelte.js
// Der Zustand des Bescheid-Dialogs: Vorschlag laden, Auswahl und Beträge halten, erstellen.
//
// Eigene Datei, damit BescheidDialog.svelte unter der 200-Zeilen-Marke bleibt und die
// Zusammenführung von Forderungen und überfälligen Büchern ohne Browser prüfbar ist.
//
// Der Vorschlag kennt zwei Quellen: offene Forderungen (Verlust oder Schaden schon gemeldet)
// und überfällige Bücher ohne Forderung.
// Der Dialog zeigt beide in einer Liste; beim Erstellen bucht der Server die Bücher als
// Verlust und schreibt den Brief in einer Transaktion. Der Rumpf trennt die Quellen
// wieder, wie der Server sie kennt.

import { apiClient, apiGet, leseApiFehler } from '../../apiFetch.js';
import { fehlertext } from '../../utils/fehlertext.js';

/**
 * Forderungen und überfällige Bücher in EINER Liste. `key` ist die ID der Quelle
 * (Schadensfall oder Ausleihe), `quelle` sagt, welche. Bücher zuerst: Sie sind der
 * häufige Fall, seit der Brief ohne Verlustmeldung je Buch entsteht.
 * @param {any} vorschlag
 * @returns {any[]}
 */
export function zeilenAus(vorschlag) {
	const buecher = (vorschlag?.ausleihen ?? []).map((/** @type {any} */ a) => ({
		...a,
		key: a.ausleihe_id,
		quelle: 'ausleihe',
		art: 'nicht_zurueckgegeben'
	}));
	const forderungen = (vorschlag?.positionen ?? []).map((/** @type {any} */ p) => ({
		...p,
		key: p.schadensfall_id,
		quelle: 'forderung'
	}));
	return [...buecher, ...forderungen];
}

/** Ein Betrag gilt ab einem Cent; leer, 0 und negativ nicht. Der Server rundet auf den Cent
 *  und weist dieselben Beträge ab (internal/api/schaden/bescheid_erstellen.go, pruefeBescheidBetraege).
 *  @param {unknown} wert */
export function betragGueltig(wert) {
	return Math.round(Number(wert) * 100) > 0;
}

export class BescheidFormular {
	/** @type {any} */
	vorschlag = $state(null);
	laedt = $state(true);
	/** Der Grund, wenn der Vorschlag nicht kam. Ohne ihn hieße die leere Liste „nichts offen". */
	ladefehler = $state('');
	sendet = $state(false);
	/** Der Grund, wenn das letzte Erstellen scheiterte; der Dialog nennt ihn in „Nicht erstellt“. */
	fehlschlag = '';
	/** @type {Record<string, boolean>} */
	gewaehlt = $state({});
	/** @type {Record<string, number>} */
	betraege = $state({});
	frist = $state('');
	/** Ein Klick auf „Bescheid erstellen" hat die Felder geprüft; danach nennen sie ihren Fehler. */
	verlangt = $state(false);
	/** Der Brief ist der des Landes (Wortlaut und Konto der Lernmittelfreiheit). Die
	 *  Rechnung der Schülerbücherei ist noch nicht gebaut (Konzept 4.7, Etappe 3); ihre
	 *  Zeilen stehen gesperrt in der Liste, und der Server weist alles andere ab. */
	topf = 'land';
	/** @type {string} */
	#schuelerId;

	/** @param {string} schuelerId */
	constructor(schuelerId) {
		this.#schuelerId = schuelerId;
	}

	positionen = $derived(zeilenAus(this.vorschlag));
	ausgewaehlt = $derived(this.positionen.filter((p) => this.gewaehlt[p.key]));
	summe = $derived(this.ausgewaehlt.reduce((s, p) => s + (Number(this.betraege[p.key]) || 0), 0));
	/** @type {string[]} */
	fehlt = $derived(this.vorschlag?.fehlende_angaben ?? []);
	/** Gesperrt nur ohne Wahl, ohne die Angaben aus den Einstellungen und beim Senden (M3
	 *  Dialogs: „Disable confirming actions until a choice is made"); ein fehlender Betrag oder
	 *  eine fehlende Frist nennt beim Klick ihr Feld. */
	gesperrt = $derived(this.ausgewaehlt.length === 0 || this.fehlt.length > 0 || this.sendet);
	fristFehlt = $derived(this.verlangt && this.frist === '');
	bereit = $derived(
		!this.gesperrt &&
			this.ausgewaehlt.every((p) => betragGueltig(this.betraege[p.key])) &&
			this.frist !== ''
	);

	/** Der Vorschlag wird EINMAL geholt; danach gehört das Formular dem Menschen.
	 *  Vorgewählt ist, was auf den Brief des Landes darf: ein Buch des Landes (topf,
	 *  das Eigentum nach der Regel des Servers — nicht mehr ist_lernmittel des Titels). */
	async laden() {
		this.laedt = true;
		this.ladefehler = '';
		try {
			const daten = await apiGet(`/api/schueler/${this.#schuelerId}/bescheid-vorschlag`);
			this.vorschlag = daten;
			this.frist = daten?.frist_bis ?? '';
			for (const p of this.positionen) {
				this.gewaehlt[p.key] = p.topf === 'land';
				this.betraege[p.key] = p.betrag;
			}
		} catch (e) {
			this.vorschlag = null;
			this.ladefehler = fehlertext(e);
		} finally {
			this.laedt = false;
		}
	}

	/** Der Rumpf für POST /api/schueler/{id}/bescheide: Forderungen und Bücher getrennt. */
	rumpf() {
		const betrag = (/** @type {any} */ p) => Number(this.betraege[p.key]) || 0;
		return {
			topf: this.topf,
			frist_bis: this.frist,
			positionen: this.ausgewaehlt
				.filter((p) => p.quelle === 'forderung')
				.map((p) => ({ schadensfall_id: p.key, betrag: betrag(p) })),
			ausleihen: this.ausgewaehlt
				.filter((p) => p.quelle === 'ausleihe')
				.map((p) => ({ ausleihe_id: p.key, betrag: betrag(p) }))
		};
	}

	/** Erstellt den Brief; null, wenn es scheiterte, den Grund nennt dann `fehlschlag`.
	 *  @returns {Promise<any>} */
	async erstellen() {
		if (!this.bereit) return null;
		this.sendet = true;
		this.fehlschlag = '';
		try {
			const res = await apiClient.post(`/api/schueler/${this.#schuelerId}/bescheide`, this.rumpf());
			if (res.ok) return await res.json();
			this.fehlschlag = await leseApiFehler(res, 'Bescheid nicht erstellt');
		} catch {
			this.fehlschlag = 'Netzwerkfehler beim Erstellen des Bescheids';
		} finally {
			this.sendet = false;
		}
		return null;
	}
}
