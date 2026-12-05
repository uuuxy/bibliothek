import { apiFetch, leseApiFehler } from '../../lib/apiFetch.js';
/**
 * Laden und Zusammenfassen je Buch für den Medienkatalog (Suche & Filter); gesucht wird mit
 * titelsuche.js.
 */

/**
 * Lädt alle Bücher aus der API.
 * @returns {Promise<any[]>} Liste der Bücher
 */
export async function buecherLaden() {
	const antwort = await apiFetch('/api/books', {
		credentials: 'include'
	});
	if (!antwort.ok) throw new Error(await leseApiFehler(antwort, 'Fehler beim Laden der Bücher'));
	return await antwort.json();
}

/**
 * Ein Buch in mehreren Auflagen ist eine Kachel: oben die neueste der getroffenen Auflagen
 * (kleinster werkRang), gezählt über alle Auflagen der ganzen Liste — wer eine alte Auflage
 * scannt, fragt, ob die Schule das Buch hat. Zusammengefasst wird nur in der Anzeige;
 * Titel-Verwaltung und Zuordnen-Dialog lesen dieselbe Liste und brauchen jede Auflage einzeln.
 * @param {any[]} alle die ganze Katalogliste
 * @param {any[]} treffer das, was buecherSuchen davon übrig lässt
 */
export function buecherJeBuch(alle, treffer) {
	/** @type {Map<string, any[]>} */
	const auflagen = new Map();
	for (const b of alle) {
		if (b.werkId) auflagen.set(b.werkId, [...(auflagen.get(b.werkId) ?? []), b]);
	}
	/** @type {Map<string, any>} je Buch die getroffene Auflage mit dem kleinsten Rang */
	const vertreter = new Map();
	for (const b of treffer) {
		const bisher = b.werkId && vertreter.get(b.werkId);
		if (b.werkId && (!bisher || b.werkRang < bisher.werkRang)) vertreter.set(b.werkId, b);
	}
	const gezeigt = new Set();
	/** @type {any[]} */
	const karten = [];
	for (const b of treffer) {
		if (!b.werkId) karten.push(b);
		else if (!gezeigt.has(b.werkId)) {
			gezeigt.add(b.werkId);
			const liste = [...(auflagen.get(b.werkId) ?? [b])].sort((x, y) => x.werkRang - y.werkRang);
			const v = vertreter.get(b.werkId);
			karten.push(liste.length < 2 ? v : { ...v, buch: summeDesBuchs(liste) });
		}
	}
	return karten;
}

/**
 * Die Zahlen eines Buchs über seine Auflagen und die Liste für die Aufschlüsselung — in der
 * Form, die auflagenAufschluesselung auch im Bestellbedarf bekommt (gesamt_bestand).
 * @param {any[]} liste die Auflagen, die neueste zuerst
 */
function summeDesBuchs(liste) {
	const summe = (/** @type {string} */ feld) => liste.reduce((s, a) => s + (a[feld] ?? 0), 0);
	return {
		gesamt: summe('gesamt'),
		verfuegbar: summe('verfuegbar'),
		imZulauf: summe('imZulauf'),
		auflagen: liste.map((a) => ({
			id: a.id,
			auflage: a.auflage,
			erscheinungsjahr: a.erscheinungsjahr,
			gesamt_bestand: a.gesamt ?? 0
		}))
	};
}
