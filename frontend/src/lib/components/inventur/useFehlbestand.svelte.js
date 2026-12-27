import { snackbars } from '../../stores/snackbars.svelte.js';
import { ladeFehlbestand, meldeVerlustGefunden, loescheVerlustEndgueltig } from './inventurApi.js';
import { formatEuro, formatZahl, anzahlText, verbindeSaetze } from '../../utils/format.js';

/**
 * Der Fehlbestandsbericht: Liste und die zwei Handlungen darauf (Gefunden / endgültig
 * löschen). Aus useInventur herausgelöst — die Session-Scan-Mechanik und der Bericht über eine
 * ABGESCHLOSSENE Inventur sind zwei verschiedene Zuständigkeiten, die nur zufällig denselben
 * Bildschirm teilen. Die Liste der früheren Läufe führt useFruehereInventuren.
 */
export function useFehlbestand() {
	/** Fehlbestand der zuletzt abgeschlossenen (oder nachträglich aufgerufenen)
	 *  Inventur — bleibt stehen, bis er ausdruecklich geschlossen wird. */
	let fehlbestand = $state.raw(/** @type {any[]} */ ([]));
	let fehlbestandBezeichnung = $state('');
	// Der Lauf, zu dem der Bericht gehört: Wird er gelöscht, schließt sich der Bericht.
	let fehlbestandLauf = '';
	// Zählt jedes Zeigen: Danach rollt die Seite zum Bericht (Inventur.svelte).
	let fehlbestandNr = $state(0);
	let ladeFruehereLaeuft = $state(false);

	/** Setzt den Bericht neu — Aufrufer ist der Session-Abschluss.
	 * @param {any[]} liste @param {string} label @param {string} laufId */
	function setzeFehlbestand(liste, label, laufId) {
		fehlbestand = liste;
		fehlbestandBezeichnung = label;
		fehlbestandLauf = laufId;
		fehlbestandNr++;
	}

	function fehlbestandSchliessen() {
		fehlbestand = [];
		fehlbestandBezeichnung = '';
		fehlbestandLauf = '';
	}

	/** @param {string} laufId der gelöschte Lauf */
	function schliesseBerichtVon(laufId) {
		if (laufId === fehlbestandLauf) fehlbestandSchliessen();
	}

	/** Ein Buch wurde beim Regal-Absuchen doch gefunden — zurück in Umlauf, im Bericht
	 *  als geklärt markiert statt aus der Liste zu verschwinden (der Bericht dokumentiert
	 *  auch, DASS es gefunden wurde, nicht nur das Ergebnis). Wartet jemand auf den Titel, hat der
	 *  Server ihm das Buch zugeteilt; geliefert wird dann der Eintrag fürs Abholfach (AbholfachDialog).
	 * @param {string} exemplarId
	 * @returns {Promise<{ barcode_id: string, titel: string, abholfach: string }[]>} */
	async function fehlbestandGefunden(exemplarId) {
		const r = await meldeVerlustGefunden(exemplarId);
		if (!r.ok) {
			snackbars.addToast(r.error || 'Fund konnte nicht verbucht werden', 'error');
			return [];
		}
		const eintrag = fehlbestand.find((e) => e.exemplar_id === exemplarId);
		// Nur ein Wahrheitswert nötig — die Karte zeigt "Gefunden" statt Datum an, ein
		// exaktes ISO-Datum wäre hier ungenutzt. Date.now() statt `new Date(...)`, damit
		// keine mutable Date-Instanz in diesem $state.raw-Baum landet.
		fehlbestand = fehlbestand.map((e) =>
			e.exemplar_id === exemplarId ? { ...e, gefunden_am: Date.now() } : e
		);
		// Der Fund beendet auch die Forderung, die das Buch abgerechnet hatte (dieselbe Regel
		// wie an der Theke). Liegt der Bescheid dazu schon bei
		// der Aufsicht, bleibt sie offen — dann sagt der Server, wer zu informieren ist.
		const storniert = Number(r.data?.stornierte_forderungen) || 0;
		// Eine Meldung, weil die zweite die erste ersetzte.
		snackbars.addToast(
			verbindeSaetze(
				'Als gefunden verbucht, das Exemplar ist wieder verfügbar',
				storniert > 0 &&
					`Die Forderung über ${formatEuro(r.data.stornierter_betrag)} wurde storniert`,
				r.data?.hinweis
			),
			r.data?.hinweis ? 'warning' : 'success'
		);
		const fuer = r.data?.abholfach_fuer;
		return fuer
			? [{ barcode_id: eintrag?.barcode_id ?? '', titel: eintrag?.titel ?? '', abholfach: fuer }]
			: [];
	}

	/**
	 * Liefert den Grund, wenn der Server ablehnte, sonst ''; den nennt die Rückfrage
	 * (FehlbestandBericht).
	 * @param {string[]} exemplarIds
	 */
	async function fehlbestandEndgueltigLoeschen(exemplarIds) {
		const r = await loescheVerlustEndgueltig(exemplarIds);
		if (!r.ok) return r.error || 'Löschen fehlgeschlagen';
		// Entfernt wird, was der Server WIRKLICH gelöscht hat — nicht, was angefragt
		// wurde. Vorher filterte diese Zeile über `exemplarIds`: Wer fünf auswählte, von
		// denen zwei inzwischen als „gefunden" markiert oder gar nicht als Verlust
		// gebucht waren, sah alle fünf verschwinden. Zwei davon nur auf seinem
		// Bildschirm; nach dem nächsten Laden waren sie wieder da.
		// Plain Array statt Set: die Liste bleibt zweistellig, ein .includes() ist hier
		// klarer als eine weitere Set-Instanz im reaktiven Zustand zu rechtfertigen.
		const geloeschteIds = r.data.geloeschte_ids ?? [];
		fehlbestand = fehlbestand.filter((e) => !geloeschteIds.includes(e.exemplar_id));

		// Und die Meldung sagt, was geschah — nicht, was verlangt wurde. „0 Exemplare
		// endgültig gelöscht" als grüne Erfolgsmeldung war die Bauform, an der dieses
		// Projekt schon einmal eine falsche Sortier-Bilanz hatte.
		const uebersprungen = exemplarIds.length - geloeschteIds.length;
		if (geloeschteIds.length === 0) {
			snackbars.addToast(
				'Nichts gelöscht, keines der ausgewählten Exemplare ist als Verlust gebucht',
				'warning'
			);
		} else if (uebersprungen > 0) {
			snackbars.addToast(
				`${formatZahl(geloeschteIds.length)} endgültig gelöscht, ${formatZahl(uebersprungen)} übersprungen, weil nicht mehr als Verlust gebucht`,
				'warning'
			);
		} else {
			snackbars.addToast(
				`${anzahlText(geloeschteIds.length, 'Exemplar', 'Exemplare')} endgültig gelöscht`,
				'success'
			);
		}
		return '';
	}

	/** @param {{session_id: string, label: string, abgeschlossen_am: string}} inventur */
	async function zeigeFrueherenFehlbestand(inventur) {
		ladeFruehereLaeuft = true;
		try {
			const r = await ladeFehlbestand(inventur.session_id);
			if (!r.ok) {
				snackbars.addToast(r.error || 'Fehlbestand konnte nicht geladen werden', 'error');
				return;
			}
			setzeFehlbestand(r.data ?? [], inventur.label, inventur.session_id);
			if (fehlbestand.length === 0) {
				snackbars.addToast('Diese Inventur war vollständig, kein Fehlbestand', 'success');
			}
		} finally {
			ladeFruehereLaeuft = false;
		}
	}

	return /** @satisfies {object} */ ({
		get fehlbestand() {
			return fehlbestand;
		},
		get fehlbestandBezeichnung() {
			return fehlbestandBezeichnung;
		},
		get fehlbestandNr() {
			return fehlbestandNr;
		},
		setzeFehlbestand,
		fehlbestandSchliessen,
		fehlbestandGefunden,
		fehlbestandEndgueltigLoeschen,
		schliesseBerichtVon,
		get ladeFruehereLaeuft() {
			return ladeFruehereLaeuft;
		},
		zeigeFrueherenFehlbestand
	});
}
