// utils/klassensatzDruck.js
// Die offenen Klassensatz-Reservierungen für den Druck: die Liste vom Bildschirm in derselben
// Reihenfolge, die älteste zuerst, mit einem Kästchen zum Abhaken am Regal. Welche Reservierungen
// das Konto sieht, entscheidet der Server; gedruckt wird genau diese Liste.

import { verbindeAngaben } from './format.js';
import { werUndWann } from './zettelDruck.js';
import { freiNachSchlange, vorgaengerJeReservierung } from './klassensatzSchlange.js';

/**
 * @param {any[]} offene Die offenen Reservierungen in der Reihenfolge der Liste; `erstellt_am`
 *   kommt vom Server schon als Datum
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueKlassensatzListe(offene) {
	const vorgaenger = vorgaengerJeReservierung(offene);
	return {
		titel: 'Klassensatz-Reservierungen',
		nebenzeile: `${offene.length} offen · die älteste zuerst`,
		spalten: [
			{ kopf: 'Titel' },
			{ kopf: 'Klasse', art: 'einzeilig' },
			{ kopf: 'Anzahl', art: 'zahl' },
			{ kopf: 'Verfügbar', art: 'einzeilig' },
			{ kopf: 'Angefragt' },
			{ kopf: 'Notiz' },
			{ kopf: 'Erledigt', art: 'kaestchen' }
		],
		zeilen: offene.map((r) => ({
			zellen: [
				// Die ISBN steht beim Titel: Eine eigene Spalte nähme ihm auf dem Blatt die Breite.
				verbindeAngaben(r.titel_name, r.isbn),
				r.klasse ?? '',
				String(r.anzahl ?? ''),
				verfuegbarText(r, vorgaenger.get(r.id) ?? []),
				verbindeAngaben(r.angefordert_von, r.erstellt_am),
				r.notiz ?? ''
			]
		}))
	};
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
 * @returns {import('./listenDruck.js').Zettel[]}
 */
export function baueKlassensatzZettel(markierte) {
	return markierte.map((r) => ({
		fuer: `Klasse ${r.klasse ?? ''}`,
		titel: r.titel_name ?? '',
		zeilen: [
			`${r.anzahl} ${r.anzahl === 1 ? 'Exemplar' : 'Exemplare'}`,
			werUndWann('Angefragt', r.angefordert_von, r.erstellt_am),
			r.notiz ? `„${r.notiz}“` : ''
		]
	}));
}

/** Beide Drucke der Liste, für bestellungen/druckAuswahl. */
export const KLASSENSATZ_DRUCK = { liste: baueKlassensatzListe, zettel: baueKlassensatzZettel };
