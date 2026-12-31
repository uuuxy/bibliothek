// utils/meldungenDruck.js
// Die offenen Meldungen der Lehrkräfte für den Druck: wie auf dem Bildschirm die Meldungen und
// gesuchten Bücher, darunter ältere Wünsche unter eigener Überschrift, je mit einem Kästchen zum
// Abhaken. Welche Meldungen das Konto sieht, entscheidet der Server.

import { aufgedruckteNummer } from './altsoftwareEtikett.js';
import { formatDatum, verbindeAngaben } from './format.js';
import { werUndWann } from './zettelDruck.js';
import { istKollegium } from '../components/leser/leserArt.js';

/**
 * Was zu einem gesuchten Buch neben dem Namen steht, auf dem Bildschirm wie auf dem Blatt.
 * @param {{ barcode_id?: string, leser_art?: string, erstellt_am: string }} a
 */
export function gesuchtNeben(a) {
	const wer = istKollegium({ art: a.leser_art }) ? 'Ausleiher' : 'Schüler';
	return `Exemplar ${aufgedruckteNummer(a.barcode_id)} · laut ${wer} zurückgegeben, gesucht seit ${formatDatum(a.erstellt_am)}`;
}

/**
 * @param {any[]} offene Die offenen Anliegen; `art` ist „meldung“, „gesucht“ oder „wunsch“
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueMeldungenListe(offene) {
	/** @param {any} a */
	const zeile = (a) => ({
		zellen: [
			verbindeAngaben(a.titel_text, a.isbn),
			a.klasse ?? '',
			a.art === 'gesucht' ? verbindeAngaben(gesuchtNeben(a), a.kommentar) : (a.kommentar ?? ''),
			a.art === 'gesucht'
				? (a.leser_name ?? '')
				: verbindeAngaben(a.von, formatDatum(a.erstellt_am))
		]
	});
	const meldungen = offene.filter((a) => a.art !== 'wunsch');
	const wuensche = offene.filter((a) => a.art === 'wunsch');

	return {
		titel: offene.some((a) => a.art === 'gesucht')
			? 'Meldungen der Lehrkräfte und gesuchte Bücher'
			: 'Meldungen der Lehrkräfte',
		nebenzeile: `${offene.length} offen · die älteste zuerst`,
		spalten: [
			{ kopf: 'Titel' },
			{ kopf: 'Klasse', art: 'einzeilig' },
			{ kopf: 'Meldung' },
			{ kopf: 'Von' },
			{ kopf: 'Erledigt', art: 'kaestchen' }
		],
		zeilen: [
			...meldungen.map(zeile),
			...(wuensche.length > 0 ? [{ gruppe: 'Wünsche' }, ...wuensche.map(zeile)] : [])
		]
	};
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
	return verbindeAngaben(leser, gesuchtNeben(a));
}

/**
 * Je markierte Meldung ein Blatt für den zurückgelegten Stapel.
 * @param {any[]} markierte in der Reihenfolge der Liste
 * @returns {import('./listenDruck.js').Zettel[]}
 */
export function baueMeldungenZettel(markierte) {
	return markierte.map((a) => ({
		fuer: zettelKopf(a),
		titel: a.titel_text ?? '',
		zeilen: [zettelZeile(a), a.kommentar ? `„${a.kommentar}“` : '']
	}));
}

/** Beide Drucke der Liste, für anfragen/druckAuswahl. */
export const MELDUNGEN_DRUCK = { liste: baueMeldungenListe, zettel: baueMeldungenZettel };
