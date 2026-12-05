/**
 * Ehemalige löschen: der eine Weg für die angekreuzten Zeilen unter „Ehemalige“. Die Rückfrage
 * nennt, wer noch Bücher hat. Die gehen nur mit dem eigenen Kästchen mit, und ihre Bücher werden
 * dann als Verlust ausgebucht, ohne Forderung (DELETE /api/schueler mit „verlust“). Das Kästchen
 * verlangt „Leserdatei: Sonderrechte“; ohne das Recht steht es gesperrt da und nennt das Recht
 * (M3, Dialogs: „Disable confirming actions until a choice is made.“).
 */
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { loeschenMitKaestchen } from '../../stores/bestaetigung.svelte.js';
import { anzahlText } from '../../utils/format.js';

/** Mehr Namen stehen nicht im Dialog; der Rest heißt „und n weitere“, wie bei „Titel löschen“. */
const MAX_NAMEN = 5;

/**
 * @typedef {{ id: string, vorname: string, nachname: string, klasse?: string, ausgeliehen_count?: number }} Ehemaliger
 * @typedef {{ im_papierkorb: string[], geblieben: { id: string, grund: string }[] }} Ergebnis
 */

/** @param {number} n */
const buecher = (n) => anzahlText(n, 'Buch', 'Bücher');

/** @param {Ehemaliger} z */
const name = (z) => `${z.vorname} ${z.nachname}`;

/** Der Satz unter dem gesperrten Kästchen. */
const GESPERRT = 'Nur mit dem Recht „Leserdatei: Sonderrechte“';

/**
 * Das Kästchen für einen Ehemaligen mit Büchern, in der Liste mit nur einer Zeile und in der Akte.
 * @param {Ehemaliger} z
 * @param {boolean} darfVerlust „Leserdatei: Sonderrechte“
 */
export function kaestchenFuerEinen(z, darfVerlust) {
	const n = z.ausgeliehen_count ?? 0;
	return {
		hinweis: `Noch ausgeliehen: ${buecher(n)}`,
		nachsatz: 'Der Eintrag bleibt unter „Ehemalige“, bis die Bücher zurück sind',
		kaestchen: `Auch diesen Eintrag löschen und ${n === 1 ? 'das Buch' : `die ${buecher(n)}`} als Verlust ausbuchen`,
		aktionMit: 'In den Papierkorb',
		noetig: true,
		gesperrt: darfVerlust ? undefined : GESPERRT
	};
}

/**
 * Die Rückfrage für einen: sein Name statt einer Zahl.
 * @param {Ehemaliger} z @param {boolean} darfVerlust
 * @returns {import('../../stores/bestaetigung.svelte.js').Rueckfrage}
 */
function frageFuerEinen(z, darfVerlust) {
	const frage = {
		titel: `${name(z)} löschen?`,
		text:
			'Der Eintrag kommt in den Papierkorb der Leserdatei und lässt sich dort bis zu 180 Tage ' +
			'lang wiederherstellen. Danach wird er endgültig gelöscht.',
		aktion: 'In den Papierkorb'
	};
	return (z.ausgeliehen_count ?? 0) > 0
		? { ...frage, zusatz: kaestchenFuerEinen(z, darfVerlust) }
		: frage;
}

/**
 * Baut die Rückfrage für die angekreuzten Ehemaligen.
 * @param {Ehemaliger[]} zeilen
 * @param {boolean} darfVerlust „Leserdatei: Sonderrechte“
 * @returns {import('../../stores/bestaetigung.svelte.js').Rueckfrage}
 */
export function baueEhemaligeFrage(zeilen, darfVerlust) {
	const n = zeilen.length;
	if (n === 1) return frageFuerEinen(zeilen[0], darfVerlust);
	const mitBuechern = zeilen.filter((z) => (z.ausgeliehen_count ?? 0) > 0);
	const titel = `${n} Ehemalige löschen?`;
	const text =
		'Sie kommen in den Papierkorb der Leserdatei und lassen sich dort bis zu 180 Tage lang ' +
		'wiederherstellen. Danach werden die Einträge endgültig gelöscht.';
	const ohne = n - mitBuechern.length;
	if (mitBuechern.length === 0) return { titel, text, aktion: `${n} in den Papierkorb` };

	const k = mitBuechern.length;
	const summe = mitBuechern.reduce((s, z) => s + (z.ausgeliehen_count ?? 0), 0);
	const liste = mitBuechern
		.slice(0, MAX_NAMEN)
		.map(
			(z) =>
				`${z.klasse ? `${name(z)} aus der ${z.klasse}` : name(z)}: ${buecher(z.ausgeliehen_count ?? 0)}`
		);
	if (k > MAX_NAMEN) liste.push(`und ${k - MAX_NAMEN} weitere`);
	const alle = `Alle ${n} in den Papierkorb`;
	return {
		titel,
		text,
		aktion: ohne === 0 ? alle : `${ohne} in den Papierkorb`,
		zusatz: {
			hinweis: k === 1 ? '1 von ihnen hat noch Bücher:' : `${k} von ihnen haben noch Bücher:`,
			liste,
			nachsatz:
				k === 1
					? 'Der Eintrag bleibt unter „Ehemalige“, bis die Bücher zurück sind'
					: 'Sie bleiben unter „Ehemalige“, bis ihre Bücher zurück sind',
			kaestchen:
				k === 1
					? `Auch diesen Eintrag löschen und ${summe === 1 ? 'das Buch' : `die ${buecher(summe)}`} als Verlust ausbuchen`
					: `Auch diese ${k} löschen und ihre ${buecher(summe)} als Verlust ausbuchen`,
			aktionMit: alle,
			noetig: ohne === 0,
			gesperrt: darfVerlust ? undefined : GESPERRT
		}
	};
}

/**
 * Die Zeile nach dem Löschen (M3, Snackbar: „Keep the snackbar text label to one line long when
 * possible“), mit dem Grund für jeden, der blieb.
 * @param {Ergebnis} ergebnis
 * @param {Ehemaliger[]} zeilen die angekreuzten, für den Namen, wenn es einer ist
 */
export function meldungZumErgebnis(ergebnis, zeilen) {
	const g = ergebnis.im_papierkorb.length;
	const b = ergebnis.geblieben.length;
	if (b === 0) {
		const einer = g === 1 ? zeilen.find((z) => z.id === ergebnis.im_papierkorb[0]) : undefined;
		return einer ? `${name(einer)} liegt im Papierkorb` : `${g} Ehemalige im Papierkorb`;
	}
	const gruende = [...new Set(ergebnis.geblieben.map((x) => x.grund))].join(', ');
	return `${g} im Papierkorb, ${b} nicht: ${gruende}`;
}

/**
 * Löscht die angekreuzten Ehemaligen nach der Rückfrage. Ohne Häkchen gehen nur die ohne Bücher.
 * @param {Ehemaliger[]} zeilen
 * @param {boolean} darfVerlust
 * @returns {Promise<Ergebnis | null>} null: abgebrochen
 * @throws {Error} mit der Meldung des Servers
 */
export async function loescheEhemaligeMitRueckfrage(zeilen, darfVerlust) {
	const wahl = await loeschenMitKaestchen(baueEhemaligeFrage(zeilen, darfVerlust));
	if (!wahl) return null;
	const verlust = wahl.zusatz && darfVerlust;
	const ids = zeilen.filter((z) => verlust || !((z.ausgeliehen_count ?? 0) > 0)).map((z) => z.id);
	if (ids.length === 0) return null;
	return loescheEhemalige(ids, verlust);
}

/**
 * Die Anfrage selbst, für die Liste und für die Akte eines Ehemaligen mit Büchern.
 * @param {string[]} ids
 * @param {boolean} verlust
 * @returns {Promise<Ergebnis>}
 * @throws {Error} mit der Meldung des Servers
 */
export async function loescheEhemalige(ids, verlust) {
	const res = await apiFetch('/api/schueler', {
		method: 'DELETE',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ ids, verlust })
	});
	if (!res.ok)
		throw new Error(await leseApiFehler(res, 'Die Ehemaligen ließen sich nicht löschen'));
	return await res.json();
}
