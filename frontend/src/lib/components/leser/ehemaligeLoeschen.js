/**
 * Ehemalige löschen: der eine Weg für die angekreuzten Zeilen unter „Ehemalige“. Die Rückfrage
 * nennt, wer noch Bücher oder Geräte hat. Die gehen nur mit dem eigenen Kästchen mit, und was sie
 * haben, wird dann als Verlust ausgebucht, ohne Forderung (DELETE /api/schueler mit „verlust“).
 * Das Kästchen verlangt „Leser endgültig löschen“; ohne das Recht steht es gesperrt da und nennt
 * das Recht (M3, Dialogs: „Disable confirming actions until a choice is made.“).
 */
import { apiFetch, leseApiFehler } from '../../apiFetch.js';
import { loeschenMitKaestchen } from '../../stores/bestaetigung.svelte.js';
import { anzahlText } from '../../utils/format.js';

/** Mehr Namen stehen nicht im Dialog; der Rest heißt „und n weitere“, wie bei „Titel löschen“. */
const MAX_NAMEN = 5;

/**
 * @typedef {{ id: string, vorname: string, nachname: string, klasse?: string, ausgeliehen_count?: number, geraete_count?: number }} Ehemaliger
 * @typedef {{ im_papierkorb: string[], geblieben: { id: string, grund: string }[] }} Ergebnis
 * @typedef {{ b: number, g: number }} Offen Bücher und Geräte, die noch ausgeliehen sind
 */

/** Die Geräte zählt der Server unter den Ausleihen mit (`geraete_count`). @param {Ehemaliger} z */
const offenBei = (z) => {
	const n = z.ausgeliehen_count ?? 0;
	const g = Math.min(z.geraete_count ?? 0, n);
	return { b: n - g, g };
};

/**
 * Benennt Bücher und Geräte getrennt: Ein Gerät ist kein Buch (wie im Kontoauszug). `form` bekommt
 * Anzahl, Einzahl und Mehrzahl.
 * @param {Offen} o @param {(n: number, ein: string, viele: string) => string} form
 */
const benenne = (o, form) =>
	[o.b > 0 && form(o.b, 'Buch', 'Bücher'), o.g > 0 && form(o.g, 'Gerät', 'Geräte')]
		.filter(Boolean)
		.join(' und ');
/** „1 Buch“, „2 Bücher und 1 Gerät“ @param {Offen} o */
const mitZahl = (o) => benenne(o, anzahlText);
/** „das Gerät“, „die 3 Bücher“ @param {Offen} o */
const dieMitZahl = (o) =>
	benenne(o, (n, ein, viele) => (n === 1 ? `das ${ein}` : `die ${anzahlText(n, ein, viele)}`));
/** „das Buch“, „die Bücher und das Gerät“ @param {Offen} o */
const die = (o) => benenne(o, (n, ein, viele) => (n === 1 ? `das ${ein}` : `die ${viele}`));
/** „ein Gerät“, „Bücher“ @param {Offen} o */
const ein = (o) => benenne(o, (n, e, viele) => (n === 1 ? `ein ${e}` : viele));
/** „ihr Gerät“, „ihre Bücher“ @param {Offen} o */
const ihre = (o) => benenne(o, (n, e, viele) => (n === 1 ? `ihr ${e}` : `ihre ${viele}`));
/** „bis das Gerät zurück ist“ @param {Offen} o */
const bisZurueck = (o) => `bis ${die(o)} zurück ${o.b + o.g === 1 ? 'ist' : 'sind'}`;

/** @param {Ehemaliger} z */
const name = (z) => `${z.vorname} ${z.nachname}`;
/** Der Name mit Klasse („… aus der 10R1“), ohne Klasse nur der Name @param {Ehemaliger} z */
const mitKlasse = (z) => (z.klasse ? `${name(z)} aus der ${z.klasse}` : name(z));

/** Der Satz unter dem gesperrten Kästchen. */
const GESPERRT = 'Nur mit dem Recht „Leser endgültig löschen“';

/**
 * Das Kästchen für einen Ehemaligen mit Büchern oder Geräten, in der Liste mit nur einer Zeile und
 * in der Akte.
 * @param {Ehemaliger} z
 * @param {boolean} darfVerlust „Leser endgültig löschen“
 */
export function kaestchenFuerEinen(z, darfVerlust) {
	const o = offenBei(z);
	return {
		hinweis: `Noch ausgeliehen: ${mitZahl(o)}`,
		nachsatz: `Der Eintrag bleibt unter „Ehemalige“, ${bisZurueck(o)}`,
		kaestchen: `Auch diesen Eintrag löschen und ${dieMitZahl(o)} als Verlust ausbuchen`,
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
 * @param {boolean} darfVerlust „Leser endgültig löschen“
 * @returns {import('../../stores/bestaetigung.svelte.js').Rueckfrage}
 */
export function baueEhemaligeFrage(zeilen, darfVerlust) {
	const n = zeilen.length;
	if (n === 1) return frageFuerEinen(zeilen[0], darfVerlust);
	const mitAusleihen = zeilen.filter((z) => (z.ausgeliehen_count ?? 0) > 0);
	const titel = `${n} Ehemalige löschen?`;
	const text =
		'Sie kommen in den Papierkorb der Leserdatei und lassen sich dort bis zu 180 Tage lang ' +
		'wiederherstellen. Danach werden die Einträge endgültig gelöscht.';
	const ohne = n - mitAusleihen.length;
	if (mitAusleihen.length === 0) return { titel, text, aktion: `${n} in den Papierkorb` };

	const k = mitAusleihen.length;
	const summe = mitAusleihen
		.map(offenBei)
		.reduce((s, o) => ({ b: s.b + o.b, g: s.g + o.g }), { b: 0, g: 0 });
	const liste = mitAusleihen
		.slice(0, MAX_NAMEN)
		.map((z) => `${mitKlasse(z)}: ${mitZahl(offenBei(z))}`);
	if (k > MAX_NAMEN) liste.push(`und ${k - MAX_NAMEN} weitere`);
	const alle = `Alle ${n} in den Papierkorb`;
	return {
		titel,
		text,
		aktion: ohne === 0 ? alle : `${ohne} in den Papierkorb`,
		zusatz: {
			hinweis: `${k} von ihnen ${k === 1 ? 'hat' : 'haben'} noch ${ein(summe)}:`,
			liste,
			nachsatz:
				k === 1
					? `Der Eintrag bleibt unter „Ehemalige“, ${bisZurueck(summe)}`
					: `Sie bleiben unter „Ehemalige“, bis ${ihre(summe)} zurück sind`,
			kaestchen:
				k === 1
					? `Auch diesen Eintrag löschen und ${dieMitZahl(summe)} als Verlust ausbuchen`
					: `Auch diese ${k} löschen und ihre ${mitZahl(summe)} als Verlust ausbuchen`,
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
 * Blieb einer stehen, ist das kein Erfolg: Grün mit Häkchen läse sich als „alle erledigt“.
 * @param {Ergebnis} ergebnis
 * @returns {'warning' | 'success'}
 */
export const typZumErgebnis = (ergebnis) => (ergebnis.geblieben.length > 0 ? 'warning' : 'success');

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
	const ids = zeilen.filter((z) => verlust || (z.ausgeliehen_count ?? 0) <= 0).map((z) => z.id);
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
