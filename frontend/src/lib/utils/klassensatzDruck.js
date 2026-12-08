// utils/klassensatzDruck.js
// Baut das Druckdokument der offenen Klassensatz-Reservierungen: die Liste vom Bildschirm in
// derselben Reihenfolge, die älteste zuerst, mit einem Kästchen zum Abhaken am Regal. Welche
// Reservierungen das Konto sieht, entscheidet der Server; gedruckt wird genau diese Liste.

import { baueListenDruckHtml } from './listenDruck.js';
import { formatDatum } from './format.js';
import { baueZettelDruckHtml, werUndWann } from './zettelDruck.js';
import { freiNachSchlange, vorgaengerJeReservierung } from './klassensatzSchlange.js';

/**
 * @param {any[]} offene Die offenen Reservierungen in der Reihenfolge der Liste; `erstellt_am`
 *   kommt vom Server schon als Datum
 * @param {Date} [jetzt] Druckdatum (Tests setzen es)
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueKlassensatzDruckHtml(offene, jetzt = new Date()) {
	const vorgaenger = vorgaengerJeReservierung(offene);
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
			verfuegbarText(r, vorgaenger.get(r.id) ?? []),
			[r.angefordert_von, r.erstellt_am].filter(Boolean).join(' · '),
			r.notiz ?? '',
			{ text: '', klasse: 'kaestchen' }
		])
	});
}

/**
 * Was die Zeile aus dem Regal holen kann, wie der Chip in der Liste: abzüglich der
 * Reservierungen desselben Titels davor, und wer davor steht, steht dahinter.
 * @param {any} r
 * @param {{ klasse: string, anzahl?: number }[]} davor
 */
function verfuegbarText(r, davor) {
	const frei = freiNachSchlange(r.verfuegbar, davor);
	if (frei == null) return '–';
	return davor.length === 0
		? String(frei)
		: `${frei} nach ${davor.map((o) => o.klasse).join(', ')}`;
}

/**
 * Je markierte Reservierung ein Blatt für den zurückgelegten Stapel, oben die Klasse.
 * @param {any[]} markierte in der Reihenfolge der Liste
 * @returns {string} Vollständiges HTML-Dokument
 */
export function baueKlassensatzZettelHtml(markierte) {
	return baueZettelDruckHtml({
		fenstertitel: 'Klassensatz-Reservierungen',
		zettel: markierte.map((r) => ({
			gross: `Klasse ${r.klasse ?? ''}`,
			titel: r.titel_name ?? '',
			zeilen: [
				`${r.anzahl} ${r.anzahl === 1 ? 'Exemplar' : 'Exemplare'}`,
				werUndWann('Angefragt', r.angefordert_von, r.erstellt_am),
				r.notiz ? `„${r.notiz}“` : ''
			]
		}))
	});
}

/** Beide Drucke der Liste, für bestellungen/druckAuswahl. */
export const KLASSENSATZ_DRUCK = {
	liste: baueKlassensatzDruckHtml,
	zettel: baueKlassensatzZettelHtml
};
