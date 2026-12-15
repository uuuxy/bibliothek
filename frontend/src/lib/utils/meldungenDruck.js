// utils/meldungenDruck.js
// Baut das Druckdokument der offenen Meldungen der Lehrkräfte: wie auf dem Bildschirm die
// Meldungen und gesuchten Bücher, darunter ältere Wünsche unter eigener Überschrift, je mit einem
// Kästchen zum Abhaken. Welche Meldungen das Konto sieht, entscheidet der Server.

import { baueListenDruckHtml } from './listenDruck.js';
import { formatDatum } from './format.js';
import { baueZettelDruckHtml, werUndWann } from './zettelDruck.js';
import { istKollegium } from '../components/leser/leserArt.js';

/**
 * Was zu einem gesuchten Buch neben dem Namen steht, auf dem Bildschirm wie auf dem Blatt.
 * @param {{ barcode_id?: string, leser_art?: string, erstellt_am: string }} a
 */
export function gesuchtNeben(a) {
	const wer = istKollegium({ art: a.leser_art }) ? 'Ausleiher' : 'Schüler';
	return `Exemplar ${a.barcode_id ?? ''} · laut ${wer} zurückgegeben, gesucht seit ${formatDatum(a.erstellt_am)}`;
}

/**
 * @param {any[]} offene Die offenen Anliegen; `art` ist „meldung“, „gesucht“ oder „wunsch“
 * @param {Date} [jetzt] Druckdatum (Tests setzen es)
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueMeldungenDruckHtml(offene, jetzt = new Date()) {
	/** @param {any} a */
	const zeile = (a) => [
		a.titel_text ?? '',
		{ text: a.isbn ?? '', klasse: 'mono' },
		a.klasse ?? '',
		a.art === 'gesucht'
			? [gesuchtNeben(a), a.kommentar].filter(Boolean).join(' · ')
			: (a.kommentar ?? ''),
		a.art === 'gesucht'
			? (a.leser_name ?? '')
			: [a.von, formatDatum(a.erstellt_am)].filter(Boolean).join(' · '),
		{ text: '', klasse: 'kaestchen' }
	];
	const meldungen = offene.filter((a) => a.art !== 'wunsch');
	const wuensche = offene.filter((a) => a.art === 'wunsch');

	return baueListenDruckHtml({
		ueberschrift: offene.some((a) => a.art === 'gesucht')
			? 'Meldungen der Lehrkräfte und gesuchte Bücher'
			: 'Meldungen der Lehrkräfte',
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

/**
 * Je markierte Meldung ein Blatt für den zurückgelegten Stapel, oben die Klasse; ohne Klasse,
 * wer gemeldet hat, bei einem gesuchten Buch der Ausleiher.
 * @param {any[]} markierte in der Reihenfolge der Liste
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueMeldungenZettelHtml(markierte) {
	return baueZettelDruckHtml({
		fenstertitel: 'Meldungen der Lehrkräfte',
		zettel: markierte.map((a) => {
			// Ein gesuchtes Buch hat keinen Melder; ohne Klasse steht oben deshalb der Ausleiher.
			const nameOben = a.art === 'gesucht' && !a.klasse;
			return {
				gross: a.klasse ? `Klasse ${a.klasse}` : ((nameOben ? a.leser_name : a.von) ?? ''),
				titel: a.titel_text ?? '',
				zeilen: [
					a.art === 'gesucht'
						? [nameOben ? '' : a.leser_name, gesuchtNeben(a)].filter(Boolean).join(' · ')
						: werUndWann('Gemeldet', a.von, a.erstellt_am ? formatDatum(a.erstellt_am) : ''),
					a.kommentar ? `„${a.kommentar}“` : ''
				]
			};
		})
	});
}

/** Beide Drucke der Liste, für bestellungen/druckAuswahl. */
export const MELDUNGEN_DRUCK = { liste: baueMeldungenDruckHtml, zettel: baueMeldungenZettelHtml };
