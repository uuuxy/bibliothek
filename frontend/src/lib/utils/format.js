/**
 * @file format.js
 * Zahlen, Prozent und Zeitpunkte in einer deutschen Schreibweise: Formatiert jeder
 * Bildschirm selbst, stehen „23.94 %" neben „0,00 €" und drei Formate für dasselbe Datum.
 * Hier ist die eine Stelle, an der sie entstehen.
 */

/** @param {number | null | undefined} wert */
export function formatZahl(wert) {
	return (wert ?? 0).toLocaleString('de-DE');
}

/**
 * „12,3 kB“, „1,4 MB“: eine Dateigröße in SI-Einheiten wie bei Android (kB = 1000 Bytes), mit
 * Komma und höchstens einer Nachkommastelle.
 * @param {number | null | undefined} bytes
 */
export function formatDateigroesse(bytes) {
	const b = bytes ?? 0;
	const [wert, einheit] = b >= 1_000_000 ? [b / 1_000_000, 'MB'] : [b / 1000, 'kB'];
	return `${wert.toLocaleString('de-DE', { maximumFractionDigits: 1 })} ${einheit}`;
}

const mehrzahlRegel = new Intl.PluralRules('de-DE');

/**
 * „1 Exemplar", „1.234 Exemplare": die Zahl wie formatZahl, das Wort danach in der Form, die
 * die Sprachregel für diese Zahl verlangt. Feste Mehrzahl ergab „1 Exemplare". Am Server
 * dasselbe in internal/pdf/anzahl_text.go.
 * @param {number | null | undefined} wert
 * @param {string} einzahl
 * @param {string} mehrzahl
 */
export function anzahlText(wert, einzahl, mehrzahl) {
	const n = wert ?? 0;
	return `${formatZahl(n)} ${mehrzahlRegel.select(n) === 'one' ? einzahl : mehrzahl}`;
}

/**
 * „19,92 €" — Beträge stehen in Forderungen und Bescheiden, deshalb immer zwei
 * Nachkommastellen und immer dieselbe Schreibweise.
 * @param {number | null | undefined} wert
 */
export function formatEuro(wert) {
	return (wert ?? 0).toLocaleString('de-DE', { style: 'currency', currency: 'EUR' });
}

/**
 * „TT.MM.JJJJ" — immer zweistellig, damit Spalten bündig bleiben.
 * @param {string | number | Date | null | undefined} wert
 */
export function formatDatum(wert) {
	if (!wert) return '';
	const d = new Date(wert);
	if (Number.isNaN(d.getTime())) return '';
	return d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' });
}

/**
 * „TT.MM.JJJJ, hh:mm" — Datum wie formatDatum, Uhrzeit ohne Sekunden.
 * @param {string | number | Date | null | undefined} wert
 */
export function formatZeitpunkt(wert) {
	if (!wert) return '';
	const d = new Date(wert);
	if (Number.isNaN(d.getTime())) return '';
	return d.toLocaleString('de-DE', {
		day: '2-digit',
		month: '2-digit',
		year: 'numeric',
		hour: '2-digit',
		minute: '2-digit'
	});
}

/**
 * Der Bestand eines Titels als Satz: „3 von 5 verfügbar", „Keine Exemplare",
 * „2 bestellt", und nichts, wenn niemand gezählt hat.
 *
 * Die drei Fälle sind der Grund für diese Funktion: Katalog (BuchKarte,
 * KlassenBuchKachel) und Theke zeigen dieselbe Zahl über denselben Titel, und jede eigene
 * Auslegung des dritten Falls wäre eine zu viel.
 *
 * `null`/`undefined` heißt nicht null: Nur die Suchabfragen liefern die Zahlen mit
 * (siehe internal/repository/titel.go, Bestand/Verfuegbar als Zeiger); alle anderen lassen
 * sie weg. Über einen Titel, dessen Bestand niemand gezählt hat, schreibt die
 * Oberfläche gar nichts statt „Keine Exemplare".
 *
 * Steht nichts im Regal, aber etwas im Zulauf, heißt der Satz „2 bestellt" statt „Keine
 * Exemplare": Der Titel steht in der Trefferliste, weil der Zulauf als vorhanden zählt, und
 * „Keine Exemplare" schickte den Kollegen ins Regal.
 *
 * @param {number | null | undefined} gesamt
 * @param {number | null | undefined} verfuegbar
 * @param {number | null | undefined} [imZulauf] bestellt, noch nicht eingetroffen
 * @returns {string} leer, wenn keine Zahl vorliegt
 */
export function bestandSatz(gesamt, verfuegbar, imZulauf) {
	if (gesamt == null) return '';
	if (gesamt === 0 && imZulauf) return zulaufSatz(imZulauf);
	if (gesamt === 0) return 'Keine Exemplare';
	return `${verfuegbar ?? 0} von ${gesamt} verfügbar`;
}

/**
 * Der Zulauf eines Titels als Satz: „2 bestellt". Wo er zur Frage gehört, steht er neben dem
 * Bestand in denselben Worten wie beim Titel, der nur bestellt ist.
 *
 * @param {number | null | undefined} imZulauf bestellt, noch nicht eingetroffen
 * @returns {string} leer, wenn nichts bestellt ist
 */
export function zulaufSatz(imZulauf) {
	return imZulauf ? `${imZulauf} bestellt` : '';
}

/**
 * Verbindet Sätze zu einem Text. Ein einzelner Satz steht ohne Punkt, mehrere tragen je einen
 * (M3, Content design: „Avoid using periods to end single sentences“, „Use periods on: Multiple
 * sentences“). Die Teile kommen ohne Punkt, auch die Meldungen des Servers (STIL.md 11).
 *
 * @param {...(string | false | null | undefined)} saetze leere Teile fallen weg
 * @returns {string}
 */
export function verbindeSaetze(...saetze) {
	const teile = saetze.map((s) => (s || '').trim()).filter(Boolean);
	if (teile.length === 1) return teile[0];
	return teile.map((s) => (/[.!?:…]$/.test(s) ? s : `${s}.`)).join(' ');
}

/**
 * Reiht Angaben in einer Zeile auf: „Natura 7 · 9783127330716“; leere fallen weg.
 * @param {...(string | null | undefined)} angaben
 */
export const verbindeAngaben = (...angaben) => angaben.filter(Boolean).join(' · ');

/**
 * Fasst die Sätze eines Vorgangs zu einer Meldung (M3 Snackbar: „Only one snackbar may be
 * displayed at a time“; eine zweite ersetzte die erste, bevor jemand sie lesen konnte). Ein Satz,
 * der etwas zu tun gibt, macht die ganze Meldung zur Warnung; grün würde er überlesen.
 *
 * @param {{ text?: string, typ?: import('../stores/snackbars.svelte.js').ToastTyp }[]} teile
 * @returns {[string, import('../stores/snackbars.svelte.js').ToastTyp | undefined]}
 */
export function meldungAusTeilen(teile) {
	const da = teile.filter((t) => t.text);
	// Der erste Treffer gilt: Eine Warnung geht vor.
	const rang = /** @type {const} */ (['warning', 'success']);
	const typ = rang.find((r) => da.some((t) => t.typ === r));
	return [verbindeSaetze(...da.map((t) => t.text)), typ];
}

/**
 * Der Bestand für einen Chip: „27 / 28". Ohne Exemplare bleibt es bei den Worten aus
 * bestandSatz („Keine Exemplare", „2 bestellt"), sonst stünde dort „0 / 0".
 *
 * @param {number | null | undefined} gesamt
 * @param {number | null | undefined} verfuegbar
 * @param {number | null | undefined} [imZulauf] bestellt, noch nicht eingetroffen
 * @returns {string} leer, wenn keine Zahl vorliegt
 */
export function bestandKurz(gesamt, verfuegbar, imZulauf) {
	if (!gesamt) return bestandSatz(gesamt, verfuegbar, imZulauf);
	return `${verfuegbar ?? 0} von ${gesamt}`;
}

/**
 * Wie viel vom Bestand im Regal steht: alles, ein Teil oder nichts. Ein Titel ohne Exemplare
 * hat nichts im Regal, auch wenn etwas bestellt ist.
 *
 * @param {number | null | undefined} gesamt
 * @param {number | null | undefined} verfuegbar
 * @returns {'alle' | 'teil' | 'keins'}
 */
export function bestandLage(gesamt, verfuegbar) {
	const imRegal = verfuegbar ?? 0;
	if (!gesamt || imRegal <= 0) return 'keins';
	return imRegal >= gesamt ? 'alle' : 'teil';
}

/**
 * Der Jahrgang eines Titels als Text: „7" für ein Jahr, „7–10" für eine Spanne. Ohne Eintrag
 * ist er unbekannt und der Text leer. Dieselbe Regel wie im Ausdruck der Schulbuchliste
 * (internal/pdf/schulbuecher.go, jahrgangText); beide Seiten lesen dieselben Prüffälle
 * (jahrgangSpanne.faelle.json).
 *
 * @param {number | string | null | undefined} von
 * @param {number | string | null | undefined} bis
 * @returns {string} leer, wenn kein Jahrgang eingetragen ist
 */
export function jahrgangSpanne(von, bis) {
	const v = Number(von);
	const b = Number(bis);
	if (!v || !b) return '';
	return v === b ? String(v) : `${v}–${b}`;
}
