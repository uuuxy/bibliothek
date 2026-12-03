/**
 * @file hilfeSuche.js
 * Die Suche in der Hilfe. Jedes Wort der Frage muss im Blatt vorkommen; Umlaute, Endungen und
 * Füllwörter zählen nicht, damit „Wie kann ich verlängern?“ dasselbe findet wie „Verlängerung“.
 */

const FUELLWOERTER = new Set(
	(
		'der die das den dem des ein eine einen einem einer und oder ich du wo wie was wer ist sind ' +
		'kann man finde finden macht mache wenn mir mein meine zu zum zur im in am an auf fur mit ' +
		'von nach es steht gibt muss soll darf durfen'
	).split(' ')
);

/** @param {string} text */
const normiere = (text) =>
	text
		.toLowerCase()
		.replace(/ä|ae/g, 'a')
		.replace(/ö|oe/g, 'o')
		.replace(/ü|ue/g, 'u')
		.replaceAll('ß', 'ss')
		.replace(/[^a-z0-9]+/g, ' ')
		.trim();

/** @param {string} wort */
const stamm = (wort) => /^(.{4,}?)(?:ern|en|er|es|e|n|s)$/.exec(wort)?.[1] ?? wort;

/** @param {string} frage */
function woerter(frage) {
	const alle = normiere(frage).split(' ').filter(Boolean);
	const wichtig = alle.filter((w) => !FUELLWOERTER.has(w));
	return (wichtig.length ? wichtig : alle).map((ganz) => ({ ganz, stamm: stamm(ganz) }));
}

/**
 * Die Texte eines Blatts mit ihrem Gewicht: Was im Titel steht, ist eher gemeint als ein Wort im
 * Hinweis.
 * @param {import('./hilfeInhalt.js').Kapitel} k
 * @param {import('./hilfeInhalt.js').Blatt} b
 * @returns {[number, string][]}
 */
function felder(k, b) {
	/** @type {[number, string][]} */
	const texte = [
		[12, b.titel],
		[10, b.worte],
		[5, k.titel],
		[4, b.weg.join(' ')],
		[3, b.satz],
		...b.schritte.map((s) => /** @type {[number, string]} */ ([3, s])),
		...b.eintraege.flatMap(
			(e) =>
				/** @type {[number, string][]} */ ([
					[7, e.name],
					[2, e.text]
				])
		),
		...b.hinweise.flatMap(
			(h) =>
				/** @type {[number, string][]} */ ([
					[6, h.name ?? ''],
					[2, h.text]
				])
		)
	];
	return texte.map(([gewicht, text]) => [gewicht, normiere(text)]);
}

/**
 * @param {import('./hilfeInhalt.js').Kapitel[]} kapitel - was der Benutzer sehen darf
 * @param {string} frage
 * @returns {{ kapitel: import('./hilfeInhalt.js').Kapitel, blatt: import('./hilfeInhalt.js').Blatt }[]}
 *   beste Treffer zuerst
 */
export function sucheBlaetter(kapitel, frage) {
	const gesucht = woerter(frage);
	if (gesucht.length === 0) return [];
	const treffer = [];
	for (const k of kapitel) {
		for (const blatt of k.blaetter) {
			const texte = felder(k, blatt);
			const punkte = gesucht.map((w) =>
				Math.max(
					0,
					...texte
						.filter(([, t]) => t.includes(w.stamm))
						.map(([gewicht, t]) => gewicht + (` ${t} `.includes(` ${w.ganz} `) ? 1 : 0))
				)
			);
			if (punkte.includes(0)) continue;
			const imTitel = gesucht.every((w) => normiere(blatt.titel).includes(w.stamm));
			const summe = punkte.reduce((a, b) => a + b, imTitel ? 8 : 0);
			treffer.push({ kapitel: k, blatt, summe });
		}
	}
	treffer.sort((a, b) => b.summe - a.summe);
	return treffer.map(({ kapitel: k, blatt }) => ({ kapitel: k, blatt }));
}
