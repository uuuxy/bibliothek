import { apiFetch, leseApiFehler } from '../../../../lib/apiFetch.js';
import { erzeugeSucheBeimTippen } from '../../../../lib/utils/sucheBeimTippen.svelte.js';
import { vornNachTitelanfang } from '../../titelsuche.js';

/**
 * Die Suche nach einem anderen Titel in den Dialogen „Andere Auflage zuordnen" und „Titel
 * zusammenführen".
 *
 * Gesucht wird über die Tür der Titel-Verwaltung (GET /api/books?q=), zweimal: Sie liefert
 * entweder die Titel mit Exemplaren oder mit `bestand=ohne` die ohne. Beide Hälften gehören
 * hierher — eine alte Auflage hat oft kein Exemplar mehr und steht trotzdem in der
 * Nachbestell-Liste. Für die Auflagen werden nur Lernmittel angeboten (die Vorgabe von passt);
 * zusammengefasst werden nur Auflagen eines Schulbuchs (internal/repository/auflagen.go), und alles
 * andere wiese der Server ab. Zusammenführen lassen sich alle Titel.
 *
 * @param {() => string[]} bekannte — IDs, die schon zu diesem Buch gehören (der Titel
 *   selbst eingeschlossen); sie sind keine Kandidaten.
 * @param {(titel: any) => boolean} [passt] welche Titel angeboten werden
 */
export const erzeugeAuflagenSuche = (bekannte, passt = istLernmittel) =>
	erzeugeSucheBeimTippen(async (q) => {
		const pfad = `/api/books?q=${encodeURIComponent(q)}`;
		const [mit, ohne] = await Promise.all([apiFetch(pfad), apiFetch(`${pfad}&bestand=ohne`)]);
		const abgelehnt = [mit, ohne].find((a) => !a.ok);
		if (abgelehnt) return { treffer: [], fehler: await leseApiFehler(abgelehnt) };
		const antworten = [await mit.json(), await ohne.json()];
		return { treffer: kandidaten(antworten, bekannte(), passt, q.split(/\s+/)), fehler: '' };
	});

/** Höchstens so viele Treffer; wer mehr braucht, tippt weiter. */
export const AUFLAGEN_TREFFER_MAX = 20;

/** @param {any} titel */
const istLernmittel = (titel) => Boolean(titel.istLernmittel);

/**
 * Führt die beiden Antworten zusammen: nur die passenden (Vorgabe: Lernmittel), ohne die
 * bekannten, jeder Titel einmal, nach Titel und dann dem jüngsten Jahr. Vorn steht, wessen Titel
 * mit den Wörtern der Suche beginnt, wie in jeder Trefferliste; erst danach wird gekappt, sonst
 * fiele der gesuchte Titel hinter zwanzig früheren im Alphabet weg.
 * @param {any[]} antworten — die Körper der beiden Aufrufe, je eine Liste von Titeln
 * @param {string[]} bekannte
 * @param {(titel: any) => boolean} [passt]
 * @param {string[]} [woerter] die Wörter der Suche
 */
export function kandidaten(antworten, bekannte, passt = istLernmittel, woerter = []) {
	// Liste und Objekt statt Set und Map: Die Rechnung ist ein Durchgang ohne Zustand, und
	// svelte/prefer-svelte-reactivity verlangt in .svelte.js-Dateien sonst SvelteSet/SvelteMap.
	const aus = bekannte.map((id) => id.toLowerCase());
	/** @type {Record<string, any>} */
	const gesehen = {};
	for (const antwort of antworten) {
		for (const t of antwort ?? []) {
			const id = String(t.id).toLowerCase();
			if (!passt(t) || aus.includes(id) || id in gesehen) continue;
			gesehen[id] = t;
		}
	}
	const nachTitel = Object.values(gesehen).sort(
		(a, b) =>
			String(a.title).localeCompare(String(b.title), 'de', { numeric: true }) ||
			(b.erscheinungsjahr || 0) - (a.erscheinungsjahr || 0)
	);
	return vornNachTitelanfang(nachTitel, woerter).slice(0, AUFLAGEN_TREFFER_MAX);
}
