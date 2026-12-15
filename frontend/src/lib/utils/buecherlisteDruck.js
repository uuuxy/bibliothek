// utils/buecherlisteDruck.js
// Baut das Druckdokument der Bücherliste: die im Medienkatalog angekreuzten Bücher nach Signatur
// geordnet, damit man sie der Reihe nach findet.

import { baueListenDruckHtml, ORDNUNG } from './listenDruck.js';
import { anzahlText, formatDatum } from './format.js';
import { regaladresseVon, signaturMitName, signaturZu } from './signaturen.js';
import { standorteZusammen, standortZeile } from './standorte.js';

/** @param {any[]} liste @param {string} feld */
const summe = (liste, feld) => liste.reduce((s, x) => s + (x[feld] ?? 0), 0);
/** Die Exemplare an einem Standort. @param {any[]} standorte @param {string} standort */
const anzahlAn = (standorte, standort) =>
	summe(
		standorte.filter((s) => s.standort === standort),
		'anzahl'
	);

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
 * Wo die Exemplare stehen, wenn nicht an ihrem Platz nach der Signatur.
 * @param {any[]} auflagen
 */
function standortText(auflagen) {
	const standorte = standorteZusammen(auflagen.flatMap((a) => a.standorte ?? []));
	if (standorte.length === 0) return '';
	const bestand = summe(auflagen, 'gesamt');
	const uebrige = bestand - summe(standorte, 'anzahl');
	if (uebrige > 0) standorte.push({ standort: 'Nach Signatur', anzahl: uebrige });
	return standortZeile(standorte, bestand);
}

/**
 * Die Auflage an jeder Signatur, unter der Exemplare stehen: je eigene Signatur von Exemplaren mit
 * deren Zahlen und Standorten (`signaturen` aus GET /api/books), die übrigen unter der des Titels.
 * @param {any} a
 */
function anJederSignatur(a) {
	/** @type {any[]} */
	const eigene = a.signaturen ?? [];
	if (eigene.length === 0) return [a];
	const abzug = eigene.flatMap((e) => e.standorte ?? []);
	const rest = {
		...a,
		gesamt: (a.gesamt ?? 0) - summe(eigene, 'gesamt'),
		verfuegbar: (a.verfuegbar ?? 0) - summe(eigene, 'verfuegbar'),
		verliehen: (a.verliehen ?? 0) - summe(eigene, 'verliehen'),
		standorte: (a.standorte ?? [])
			.map((/** @type {any} */ s) => ({ ...s, anzahl: s.anzahl - anzahlAn(abzug, s.standort) }))
			.filter((/** @type {any} */ s) => s.anzahl > 0)
	};
	const teile = eigene.map((e) => ({ ...a, ...e, imZulauf: 0, standorte: e.standorte ?? [] }));
	return rest.gesamt > 0 || (rest.imZulauf ?? 0) > 0 ? [rest, ...teile] : teile;
}

/**
 * Ein Buch ist eine Zeile, auch in mehreren Auflagen. Stehen Exemplare unter verschiedenen
 * Signaturen, steht es an jeder: Die Liste führt zum Platz.
 * @param {any[]} auflagen die neueste zuerst
 */
function zeilenDesBuchs(auflagen) {
	/** @type {Map<string, any[]>} */
	const jeSignatur = new Map();
	for (const a of auflagen.flatMap(anJederSignatur)) {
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
