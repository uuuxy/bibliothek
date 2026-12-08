// utils/meldungenDruck.js
// Baut das Druckdokument der offenen Meldungen der Lehrkräfte: wie auf dem Bildschirm die
// Meldungen, darunter ältere Wünsche unter eigener Überschrift, je mit einem Kästchen zum
// Abhaken. Welche Meldungen das Konto sieht, entscheidet der Server.

import { baueListenDruckHtml } from './listenDruck.js';
import { formatDatum } from './format.js';

/**
 * @param {any[]} offene Die offenen Anliegen; `art` ist „meldung“ oder „wunsch“
 * @param {Date} [jetzt] Druckdatum (Tests setzen es)
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueMeldungenDruckHtml(offene, jetzt = new Date()) {
	/** @param {any} a */
	const zeile = (a) => [
		a.titel_text ?? '',
		{ text: a.isbn ?? '', klasse: 'mono' },
		a.klasse ?? '',
		a.kommentar ?? '',
		[a.von, formatDatum(a.erstellt_am)].filter(Boolean).join(' · '),
		{ text: '', klasse: 'kaestchen' }
	];
	const meldungen = offene.filter((a) => a.art === 'meldung');
	const wuensche = offene.filter((a) => a.art !== 'meldung');

	return baueListenDruckHtml({
		ueberschrift: 'Meldungen der Lehrkräfte',
		meta: [
			`Erstellt am: ${formatDatum(jetzt)}`,
			`offen: ${offene.length}`,
			'die älteste zuerst'
		].join(' | '),
		spalten: [
			'Titel',
			{ text: 'ISBN', klasse: 'schmal' },
			{ text: 'Klasse', klasse: 'schmal' },
			'Meldung',
			'Von',
			{ text: 'Erledigt', klasse: 'schmal' }
		],
		zeilen: [
			...meldungen.map(zeile),
			...(wuensche.length > 0 ? [{ gruppe: 'Wünsche' }, ...wuensche.map(zeile)] : [])
		]
	});
}
