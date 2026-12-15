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
 * Oben auf dem Zettel die Klasse, ohne Klasse, wer gemeldet hat. Ein gesuchtes Buch hat keinen
 * Melder; dort steht der Ausleiher.
 * @param {any} a
 */
function zettelKopf(a) {
	if (a.klasse) return `Klasse ${a.klasse}`;
	return (a.art === 'gesucht' ? a.leser_name : a.von) ?? '';
}

/**
 * Unter dem Titel, wer wann gemeldet hat; bei einem gesuchten Buch Leser und Exemplar, der Leser
 * nur, wenn er nicht schon oben steht.
 * @param {any} a
 */
function zettelZeile(a) {
	if (a.art !== 'gesucht') {
		return werUndWann('Gemeldet', a.von, a.erstellt_am ? formatDatum(a.erstellt_am) : '');
	}
	const leser = a.klasse ? a.leser_name : '';
	return [leser, gesuchtNeben(a)].filter(Boolean).join(' · ');
}

/**
 * Je markierte Meldung ein Blatt für den zurückgelegten Stapel.
 * @param {any[]} markierte in der Reihenfolge der Liste
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueMeldungenZettelHtml(markierte) {
	return baueZettelDruckHtml({
		fenstertitel: 'Meldungen der Lehrkräfte',
		zettel: markierte.map((a) => ({
			gross: zettelKopf(a),
			titel: a.titel_text ?? '',
			zeilen: [zettelZeile(a), a.kommentar ? `„${a.kommentar}“` : '']
		}))
	});
}

/** Beide Drucke der Liste, für bestellungen/druckAuswahl. */
export const MELDUNGEN_DRUCK = { liste: baueMeldungenDruckHtml, zettel: baueMeldungenZettelHtml };
