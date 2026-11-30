// utils/buecherlisteDruck.js
// Baut das Druckdokument der Bücherliste: die im Medienkatalog angekreuzten Bücher nach Signatur
// geordnet, damit man sie der Reihe nach findet.

import { baueListenDruckHtml, ORDNUNG } from './listenDruck.js';
import { anzahlText, formatDatum } from './format.js';
import { regaladresseVon, signaturMitName, signaturZu } from './signaturen.js';
import { standorteZusammen, standortZeile } from './standorte.js';

/** @param {any[]} liste @param {string} feld */
const summe = (liste, feld) => liste.reduce((s, x) => s + (x[feld] ?? 0), 0);

/**
 * Was man zurzeit vorfindet. Kein freies Exemplar heißt nicht verliehen: Die übrigen können
 * gesperrt sein oder im Abholfach liegen.
 * @param {any[]} auflagen
 */
function zurzeit(auflagen) {
	if (summe(auflagen, 'verfuegbar') > 0) return 'da';
	if (summe(auflagen, 'verliehen') > 0) return 'verliehen';
	if (summe(auflagen, 'gesamt') > 0) return 'nicht ausleihbar';
	return summe(auflagen, 'imZulauf') > 0 ? 'bestellt' : '';
}

/**
 * Wo die Exemplare stehen, wenn nicht an ihrem Platz nach der Signatur. Die Zahlen stehen nur
 * dabei, wenn sie sich verteilen.
 * @param {any[]} auflagen
 */
function standortText(auflagen) {
	const standorte = standorteZusammen(auflagen.flatMap((a) => a.standorte ?? []));
	if (standorte.length === 0) return '';
	const uebrige = summe(auflagen, 'gesamt') - summe(standorte, 'anzahl');
	if (uebrige > 0) standorte.push({ standort: 'Nach Signatur', anzahl: uebrige });
	return standorte.length === 1 ? standorte[0].standort : standortZeile(standorte);
}

/**
 * Ein Buch ist eine Zeile, auch in mehreren Auflagen. Tragen sie verschiedene Signaturen, steht es
 * an jeder: Die Liste führt zum Platz.
 * @param {any[]} auflagen die neueste zuerst
 */
function zeilenDesBuchs(auflagen) {
	/** @type {Map<string, any[]>} */
	const jeSignatur = new Map();
	for (const a of auflagen) {
		const signatur = (a.signatur ?? '').trim();
		jeSignatur.set(signatur, [...(jeSignatur.get(signatur) ?? []), a]);
	}
	return [...jeSignatur].map(([signatur, liste]) => ({
		signatur,
		regaladresse: regaladresseVon(signatur),
		titel: liste[0].title ?? '',
		autor: liste[0].author ?? '',
		standort: standortText(liste),
		zurzeit: zurzeit(liste)
	}));
}

/**
 * @param {any[][]} buecher je angekreuztem Buch seine Auflagen aus der Katalogliste
 * @param {{ suchwoerter: string[], signaturen: import('./signaturen.js').Signatur[] }} zur
 *   die Suchwörter, unter denen angekreuzt wurde, und die Namen der Signaturen
 * @param {Date} [jetzt] Druckdatum (Tests setzen es)
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueBuecherlisteDruckHtml(
	buecher,
	{ suchwoerter, signaturen },
	jetzt = new Date()
) {
	// Ohne Signatur gibt es keinen Platz zum Nachsehen; diese Bücher stehen am Ende.
	const geordnet = buecher
		.flatMap(zeilenDesBuchs)
		.sort(
			(a, b) =>
				Number(!a.regaladresse) - Number(!b.regaladresse) ||
				ORDNUNG.compare(a.regaladresse, b.regaladresse) ||
				ORDNUNG.compare(a.signatur, b.signatur) ||
				ORDNUNG.compare(a.titel, b.titel)
		);

	/** @type {import('./listenDruck.js').Zeile[]} */
	const zeilen = [];
	geordnet.forEach((z, i) => {
		if (i === 0 || z.regaladresse !== geordnet[i - 1].regaladresse) {
			const name = signaturZu(z.regaladresse, signaturen)?.name;
			zeilen.push({
				gruppe: z.regaladresse
					? signaturMitName({ signatur: z.regaladresse, name })
					: 'Ohne Signatur'
			});
		}
		zeilen.push([z.signatur, z.titel, z.autor, z.standort, z.zurzeit]);
	});

	return baueListenDruckHtml({
		ueberschrift: ['Bücherliste', suchwoerter.map((w) => `„${w}“`).join(', ')]
			.filter(Boolean)
			.join(' '),
		meta: `Erstellt am: ${formatDatum(jetzt)} | ${anzahlText(buecher.length, 'Buch', 'Bücher')} | nach Signatur sortiert`,
		spalten: [
			{ text: 'Signatur', klasse: 'schmal' },
			'Titel',
			'Autor',
			'Standort',
			{ text: 'Zurzeit', klasse: 'schmal' }
		],
		zeilen
	});
}
