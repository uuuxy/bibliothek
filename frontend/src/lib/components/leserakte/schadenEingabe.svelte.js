import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { fehlertext } from '../../utils/fehlertext.js';

/**
 * Grund und Ersatzbetrag eines Verlusts oder Schadens, mit dem Vorschlag des Servers: für „Verlust oder
 * Schaden melden“ (SchadenMeldenDialog) und „Gesuchtes Buch abhaken“ (anfragen/GesuchtAbhaken). Die
 * Felder dazu stehen in SchadenFelder. Aufruf beim Erzeugen des Bauteils.
 *
 * `ohneForderung` an der Ausleihe heißt, der Entleiher ist ein Kollege. Dann entsteht keine Forderung:
 * Der Bescheid ist ein Schreiben an Erziehungsberechtigte und braucht Klasse und Anschrift, die von
 * einer Lehrkraft nirgends stehen; gehaftet wird gegenüber dem Dienstherrn und nur bei Vorsatz oder
 * grober Fahrlässigkeit, und das stellt die Schulleitung fest, nicht die Bücherei. Gebucht wird
 * trotzdem, was den Bestand angeht. Entschieden wird es am Server
 * (internal/repository/schaden_melden.go); hier steht nur, was der Dialog zeigt und fragt.
 * @param {() => any} ausleihe null, solange nichts zu fragen ist
 * @param {() => string} art die gewählte Meldung; „gesucht“ bucht nichts und hat keinen Betrag
 */
export function erzeugeSchadenEingabe(ausleihe, art) {
	const exemplarId = $derived(ausleihe()?.id);
	const ohneForderung = $derived(!!ausleihe()?.ohneForderung);
	// Ein Gerät bleibt in der Geräteverwaltung: beschädigt als defekt, verloren als verloren
	// (internal/repository/schaden_geraet.go). Die Forderung entsteht wie beim Buch; einen Vorschlag
	// gibt es nicht, weil keine Regel einen Ersatzwert für Geräte nennt.
	const geraet = $derived(!!ausleihe()?.ist_geraet);
	const mitBetrag = $derived(!ohneForderung && art() !== 'gesucht');
	let grund = $state('Verloren');
	// Startwert 0, kein fester Betrag: Der Server rechnet den Vorschlag am Buch und sagt dazu,
	// wie er entstanden ist. Bis seine Antwort da ist, steht hier lieber 0 als eine Zahl, die
	// gleich wegspringt.
	let betrag = $state(/** @type {number | null} */ (0));
	// Leer oder keine Zahl hieße beim Server 0 €, also „ohne Forderung“, ohne dass es jemand wählte.
	const betragFehlt = $derived(mitBetrag && !(Number.isFinite(betrag) && Number(betrag) >= 0));
	// Hat jemand den Betrag selbst eingetragen? Dann bleibt er stehen, auch wenn der Vorschlag
	// erst danach eintrifft — sonst entstünde die Forderung über den Vorschlag statt den Betrag.
	let vonHand = $state(false);
	// Solange der Vorschlag unterwegs ist, ist die 0 im Feld nur der Startwert und keine Wahl: Ein
	// Klick schickte sonst eine Forderung über 0 €. Wer selbst einen Betrag tippt, hat gewählt.
	let vorschlagLaeuft = $state(false);
	const wartet = $derived(mitBetrag && vorschlagLaeuft && !vonHand);
	/** Der Satz unter dem Betragsfeld: Herleitung, Ladehinweis oder Fehlermeldung. */
	let herleitung = $state('');

	// Der Vorschlag kommt vom Server, weil dort die Regeln liegen: die Staffel der
	// Arbeitshilfe für Lernmittel, der Neuwert ohne Abschlag für den Bücherei-Bestand
	// (internal/service/ersatzwert_vorschlag.go). Zwei Rechnungen an zwei Orten wären dieselbe
	// Geschichte wie bei den Fristen — und die Zahl landet in einer Forderung.
	//
	// Ohne Forderung (Kollege) wird nicht gefragt: Dann gibt es kein Betragsfeld.
	$effect(() => {
		// GesuchtAbhaken bleibt eingehängt und öffnet für das nächste Buch: Es beginnt wieder vorn.
		grund = 'Verloren';
		betrag = 0;
		vonHand = false;
		vorschlagLaeuft = false;
		if (!exemplarId || ohneForderung || geraet) return;

		let abgebrochen = false;
		vorschlagLaeuft = true;
		herleitung = 'Vorschlag wird berechnet …';

		apiFetch(`/api/buecher/exemplare/${exemplarId}/ersatzwert-vorschlag`)
			.then(async (res) => {
				if (!res.ok) throw new Error(await leseApiFehler(res));
				return res.json();
			})
			.then((v) => {
				if (abgebrochen) return;
				vorschlagLaeuft = false;
				if (!vonHand) betrag = v.betrag ?? 0;
				herleitung = v.herleitung ?? '';
			})
			.catch((e) => {
				if (abgebrochen) return;
				vorschlagLaeuft = false;
				// Ohne Vorschlag bleibt das Feld leer: Den Startwert 0 hat niemand gewählt, und „Melden"
				// legte eine Forderung über 0 € an. Der Grund steht dabei, etwa „Keine Verbindung zum Server".
				if (!vonHand) betrag = null;
				herleitung = `Vorschlag konnte nicht berechnet werden: ${fehlertext(e).replace(/\.$/, '')}. Bitte Betrag selbst eintragen.`;
			});

		return () => {
			abgebrochen = true;
		};
	});

	return /** @satisfies {object} */ ({
		get grund() {
			return grund;
		},
		set grund(wert) {
			grund = wert;
		},
		get betrag() {
			return betrag;
		},
		/** Nur das Feld schreibt hierher; der Vorschlag setzt den Betrag innen. */
		set betrag(wert) {
			betrag = wert;
			vonHand = true;
		},
		get ohneForderung() {
			return ohneForderung;
		},
		get geraet() {
			return geraet;
		},
		get mitBetrag() {
			return mitBetrag;
		},
		get grundFehlt() {
			return !grund.trim();
		},
		get betragFehlt() {
			return betragFehlt;
		},
		get herleitung() {
			return geraet ? 'Für Geräte gibt es keinen Vorschlag' : herleitung;
		},
		/** Der Vorschlag ist unterwegs: Die Aktion des Dialogs wartet auf ihn. */
		get wartet() {
			return wartet;
		},
		/** 0 € heißt keine Forderung (repository.SchadensAbfragen.Melde); SchadenMeldenHinweis sagt es. */
		get ohneBetrag() {
			return mitBetrag && !wartet && betrag === 0;
		},
		/** Was an den Server geht; ohne Betragsfeld 0. */
		get gemeldeterBetrag() {
			return mitBetrag ? Number(betrag) : 0;
		}
	});
}
