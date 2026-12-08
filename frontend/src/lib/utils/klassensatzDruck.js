// utils/klassensatzDruck.js
// Baut das Druckdokument der offenen Klassensatz-Reservierungen: die Liste vom Bildschirm in
// derselben Reihenfolge, die älteste zuerst, mit einem Kästchen zum Abhaken am Regal. Welche
// Reservierungen das Konto sieht, entscheidet der Server; gedruckt wird genau diese Liste.

import { baueListenDruckHtml } from './listenDruck.js';
import { formatDatum } from './format.js';

/**
 * @param {any[]} offene Die offenen Reservierungen in der Reihenfolge der Liste; `erstellt_am`
 *   kommt vom Server schon als Datum
 * @param {Date} [jetzt] Druckdatum (Tests setzen es)
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueKlassensatzDruckHtml(offene, jetzt = new Date()) {
	return baueListenDruckHtml({
		ueberschrift: 'Klassensatz-Reservierungen',
		meta: [
			`Erstellt am: ${formatDatum(jetzt)}`,
			`offen: ${offene.length}`,
			'die älteste zuerst'
		].join(' | '),
		// Titel, Anfrage und Notiz teilen sich die Breite; die kurzen Spalten nehmen die ihres Inhalts.
		spalten: [
			'Titel',
			{ text: 'ISBN', klasse: 'schmal' },
			{ text: 'Klasse', klasse: 'schmal' },
			{ text: 'Anzahl', klasse: 'schmal' },
			{ text: 'Verfügbar', klasse: 'schmal' },
			'Angefragt',
			'Notiz',
			{ text: 'Erledigt', klasse: 'schmal' }
		],
		zeilen: offene.map((r) => [
			r.titel_name ?? '',
			{ text: r.isbn ?? '', klasse: 'mono' },
			r.klasse ?? '',
			String(r.anzahl ?? ''),
			r.verfuegbar == null ? '–' : String(r.verfuegbar),
			[r.angefordert_von, r.erstellt_am].filter(Boolean).join(' · '),
			r.notiz ?? '',
			{ text: '', klasse: 'kaestchen' }
		])
	});
}
