// utils/ausleiherDruck.js
// Die Ausleiher eines Titels als Liste für den Druck. Das Blatt nennt alle, nicht nur die mit
// überschrittener Frist; die Mahnliste steht im Mahnwesen.

import { aufgedruckteNummer } from './altsoftwareEtikett.js';
import { anzahlText, formatDatum, verbindeAngaben } from './format.js';
import { istUeberfaellig } from './ueberfaellig.js';

/**
 * @param {any[]} ausleiher bereits gefilterte Zeilen
 * @param {any} buch
 * @param {{ klasse: string, name: string }} filter was die Seite gerade zeigt; „Alle“ ist jede Klasse
 * @param {Date} [jetzt] Vergleichszeitpunkt für die Überfälligkeit (Tests setzen ihn)
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueAusleiherListe(ausleiher, buch, { klasse, name }, jetzt = new Date()) {
	return {
		titel: 'Ausleiher-Liste',
		nebenzeile: verbindeAngaben(
			buch?.title || 'Buch',
			klasse === 'Alle' ? 'alle Klassen' : `Klasse ${klasse}`,
			name.trim() ? `Suche: ${name.trim()}` : '',
			anzahlText(ausleiher.length, 'Ausleihe', 'Ausleihen')
		),
		spalten: [
			{ kopf: 'Schüler' },
			{ kopf: 'Klasse', art: 'einzeilig' },
			{ kopf: 'Exemplar', art: 'einzeilig' },
			{ kopf: 'Ausgeliehen am', art: 'einzeilig' },
			{ kopf: 'Rückgabe bis', art: 'frist' }
		],
		zeilen: ausleiher.map((b) => {
			// Dauerleihe (Kollegium): keine Frist, nie überfällig — wie in der Akte.
			const frist = b.ist_dauerleihe ? 'ohne Frist' : formatDatum(b.rueckgabe_frist);
			// Ein gesuchtes Buch heißt auf Papier nicht überfällig, wie auf dem Kontoauszug.
			const suche = b.gesucht_seit ? `, gesucht seit ${formatDatum(b.gesucht_seit)}` : '';
			return {
				zellen: [
					[b.schueler_name, b.schueler_nachname].filter(Boolean).join(' '),
					b.klasse || '–',
					aufgedruckteNummer(b.exemplar_barcode),
					formatDatum(b.ausgeliehen_am),
					frist + suche
				],
				ueberfaellig: istUeberfaellig(b, jetzt) && !suche
			};
		})
	};
}
