import { apiFetch } from '../../../../lib/apiFetch.js';
import { melde } from '$lib/store.svelte.js';
import { frageWennVergeben } from '../../buch_vorhanden.js';
import { setzeArt } from './buchFormularRegeln.js';
import { angabenFuer } from './isbnAngaben.js';

/** @typedef {{ text: string, fehler: boolean }} Ausgang */

const VON_HAND = 'Angaben von Hand eintragen oder später erneut abfragen';
/** @type {Ausgang} */
const NICHTS_BEKANNT = {
	text: 'Zu dieser ISBN ist bei den Katalogdiensten nichts bekannt',
	fehler: false
};
/** @type {Ausgang} */
const GESCHEITERT = { text: `Die ISBN-Abfrage ist fehlgeschlagen. ${VON_HAND}.`, fehler: true };
/** @type {Ausgang} */
const SCHULBUCH = { text: 'Laut DNB ein Schulbuch, „Lernmittel“ ist vorgewählt', fehler: false };
/** Was eine Abfrage ohne Treffer bedeutet, je Status der Antwort.
 * @type {Record<number, Ausgang>} */
const AUSGAENGE = {
	400: { text: 'Die Nummer hat nicht die Form einer ISBN mit 10 oder 13 Stellen', fehler: true },
	404: NICHTS_BEKANNT,
	502: { text: `Die Katalogdienste sind nicht erreichbar. ${VON_HAND}.`, fehler: true }
};

/**
 * Die ISBN-Abfrage einer Buchmaske, für jeden Weg der Eingabe dieselbe: erst der eigene
 * Katalog, dann die Katalogdienste. In einer neuen Maske führt eine ISBN, die schon ein Titel
 * trägt, zu ihm, statt Angaben für ein zweites Buch zu laden.
 * @param {() => any} maske liefert ihr Formular, geschlossen `null`: Dann schweigt die Abfrage
 * @param {() => ({ lade: (isbn: string) => void } | undefined)} dnbVorschlag holt nach einem
 *   Treffer die Schlagworte der DNB dazu
 */
export function erzeugeIsbnAbfrage(maske, dnbVorschlag) {
	let aktiv = $state(false);
	// Bleibt stehen, bis neu gefragt oder die ISBN geändert wird: Eine Meldung, die nach Sekunden
	// verschwindet, sähe aus wie „nichts bekannt", auch wenn nur der Dienst kurz fort war.
	/** @type {Ausgang | null} */
	let ausgang = $state(null);
	// Ein Klick auf den Knopf verlässt zugleich das Feld: Der zweite Auslöser schließt sich
	// dem laufenden Ablauf an, statt Katalog und Katalogdienste doppelt zu fragen.
	/** @type {Promise<boolean> | null} */
	let lauf = null;
	let aufWunsch = false;
	// Was die letzte Abfrage in welches Formular geschrieben hat, und zu welcher ISBN. Eine
	// andere ISBN nimmt es zurück, soweit niemand es geändert hat: Sonst stünden die Angaben
	// des ersten Buchs unter der Nummer des zweiten.
	/** @type {Record<string, { vorher: any, geschrieben: any }>} */
	let uebernommen = {};
	let uebernommenZu = '';
	/** @type {any} */
	let uebernommenIn = null;

	/** @param {any} formular */
	function nimmZurueck(formular) {
		if (formular === uebernommenIn) {
			for (const [feld, { vorher, geschrieben }] of Object.entries(uebernommen)) {
				if (formular[feld] !== geschrieben) continue;
				if (feld === 'istLernmittel') setzeArt(formular, vorher);
				else formular[feld] = vorher;
			}
		}
		uebernommen = {};
		uebernommenZu = '';
		uebernommenIn = formular;
	}

	/** @param {any} formular @param {string} feld @param {any} wert */
	function schreibe(formular, feld, wert) {
		const bisher = uebernommen[feld];
		const unberuehrt = bisher && formular[feld] === bisher.geschrieben;
		uebernommen[feld] = { vorher: unberuehrt ? bisher.vorher : formular[feld], geschrieben: wert };
		formular[feld] = wert;
	}

	/** @param {Ausgang} ergebnis */
	function meldeAusgang(ergebnis) {
		ausgang = ergebnis;
		melde(ergebnis.text, ergebnis.fehler ? 'error' : 'info');
	}

	/** @param {any} formular */
	async function holeAngaben(formular) {
		const isbn = formular.isbn;
		// Die ISBN hat sich während der Abfrage geändert, etwa durch einen zweiten Scan: Die
		// Antwort gehört zum vorigen Buch und stünde sonst unter der neuen Nummer.
		const veraltet = () => maske() !== formular || formular.isbn !== isbn;
		const beimBeginn = { ...formular };
		aktiv = true;
		ausgang = null;
		try {
			const antwort = await apiFetch(`/api/lookup/${encodeURIComponent(isbn)}`);
			if (veraltet()) return;
			if (!antwort.ok) return meldeAusgang(AUSGAENGE[antwort.status] ?? GESCHEITERT);
			const daten = (await antwort.json()) ?? {};
			if (veraltet()) return;
			for (const [feld, wert] of angabenFuer(formular, beimBeginn, daten)) {
				schreibe(formular, feld, wert);
			}
			uebernommenZu = isbn;
			if (!daten.title) return meldeAusgang(NICHTS_BEKANNT);
			// Die Art steht weiter unten in der Maske, und ein Lernmittel speichert ohne Signatur: Ohne
			// diesen Satz ginge die Vorauswahl hinaus, ohne dass jemand sie gesehen hat.
			if (uebernommen.istLernmittel && formular.istLernmittel) ausgang = SCHULBUCH;
			dnbVorschlag()?.lade(isbn);
			melde(`Metadaten übernommen: ${daten.title}`, 'success');
		} catch (err) {
			console.error('Fehler beim Nachschlagen der ISBN', err);
			if (!veraltet()) meldeAusgang(GESCHEITERT);
		} finally {
			aktiv = false;
		}
	}

	/**
	 * Fragt zu der ISBN, die beim Beginn im Formular steht. Ändert sie sich unterwegs, endet der
	 * Durchlauf ohne Frage und ohne Angaben; der Ablauf fragt dann mit der neuen.
	 * @param {any} formular
	 * @returns {Promise<boolean>} ob die Maske nach einem vorhandenen Titel gefragt hat
	 */
	async function durchlauf(formular) {
		const isbn = formular.isbn;
		if (formular !== uebernommenIn || isbn !== uebernommenZu) nimmZurueck(formular);
		const gilt = () => maske() === formular && formular.isbn === isbn;
		if (!formular.id && (await frageWennVergeben(isbn, gilt))) return true;
		if (gilt() && (aufWunsch || !formular.title)) await holeAngaben(formular);
		return false;
	}

	/**
	 * Ein zweiter Scan ersetzt die ISBN, während zur ersten noch gefragt wird, und seine
	 * Eingabetaste schließt sich dem laufenden Ablauf an. Der Ablauf endet deshalb erst, wenn
	 * zu der ISBN gefragt ist, die im Formular steht.
	 * @returns {Promise<boolean>} ob die Maske nach einem vorhandenen Titel gefragt hat
	 */
	async function ablauf() {
		const formular = maske();
		while (formular) {
			const isbn = formular.isbn;
			if (await durchlauf(formular)) return true;
			if (maske() !== formular || !formular.isbn || formular.isbn === isbn) break;
		}
		return false;
	}

	/** @param {boolean} wunsch true: der Knopf lädt auch, wenn schon ein Titel dasteht */
	function nachschlagen(wunsch) {
		aufWunsch ||= wunsch;
		lauf ??= ablauf().finally(() => {
			lauf = null;
			aufWunsch = false;
		});
		return lauf;
	}

	return /** @satisfies {object} */ ({
		/** Läuft gerade eine Abfrage bei den Katalogdiensten? */
		get aktiv() {
			return aktiv;
		},
		get ausgang() {
			// Der Satz zur Vorauswahl gilt nur, solange sie steht.
			return ausgang?.text === SCHULBUCH.text && !maske()?.istLernmittel ? null : ausgang;
		},
		/** Steht „Lernmittel" da, weil die Abfrage es vorgewählt hat? */
		get artVorgewaehlt() {
			return Boolean(uebernommen.istLernmittel && maske()?.istLernmittel);
		},
		/** Die ISBN wurde geändert: Der Satz zur vorigen gilt nicht mehr. */
		vergissAusgang() {
			ausgang = null;
		},
		nachschlagen,
		/**
		 * Wartet auf einen laufenden Ablauf: Wer speichert, braucht dessen Angaben.
		 * @returns {Promise<boolean>} ob dabei nach einem vorhandenen Titel gefragt wurde
		 */
		ruht: () => lauf ?? Promise.resolve(false)
	});
}
