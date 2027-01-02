// utils/zuruecklegenDruck.js
// Die Reservierungen, für die ein Buch aus dem Regal zu holen ist, für den Druck: nach Signatur
// geordnet, damit man das Regal einmal abgeht, mit einem Kästchen zum Abhaken. Für wen das Buch
// ist, sagt das Fenster beim Scannen; auf dem Blatt genügt die Klasse, es bleibt leicht liegen.

import { verbindeAngaben } from './format.js';
import { ORDNUNG } from './listenDruck.js';

/**
 * @param {{ titel: string, isbn?: string, signatur?: string, standort?: string, klasse: string }[]} vormerkungen
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueZuruecklegenListe(vormerkungen) {
	// Ohne Signatur gibt es keinen Platz zum Nachsehen; diese Bücher stehen am Ende.
	const geordnet = vormerkungen.toSorted(
		(a, b) =>
			Number(!a.signatur) - Number(!b.signatur) ||
			ORDNUNG.compare(a.signatur ?? '', b.signatur ?? '') ||
			ORDNUNG.compare(a.titel, b.titel)
	);
	return {
		titel: 'Für Schüler zurücklegen',
		nebenzeile: `${geordnet.length} offen · nach Signatur sortiert`,
		spalten: [
			{ kopf: 'Signatur', art: 'einzeilig' },
			{ kopf: 'Titel' },
			{ kopf: 'Standort' },
			{ kopf: 'Klasse', art: 'einzeilig' },
			{ kopf: 'Erledigt', art: 'kaestchen' }
		],
		zeilen: geordnet.map((v) => ({
			zellen: [v.signatur || '–', verbindeAngaben(v.titel, v.isbn), v.standort ?? '', v.klasse]
		}))
	};
}
