// utils/mahnlisteDruck.js
// Die Mahnliste für den Druck: je überfälligem Buch eine Zeile, geordnet nach Klasse und Name.
// Gedruckt wird, was Reiter, Klassenfilter und Suche gerade zeigen; das Blatt zählt keine
// Mahnung.

import { ORDNUNG } from './listenDruck.js';
import { anzahlText, verbindeAngaben } from './format.js';
import { ANSICHTEN, gemahntSatz } from '../components/mahnwesen/mahnungen.js';

/**
 * @param {any[]} kinder Zeilen der Mahnliste, bereits gefiltert
 * @param {{ ansicht: string, klasse: string, suche: string }} sicht Was die Liste gerade zeigt
 * @returns {import('./listenDruck.js').Liste}
 */
export function baueMahnliste(kinder, sicht) {
	const geordnet = [...kinder].sort(
		(a, b) =>
			ORDNUNG.compare(a.klasse ?? '', b.klasse ?? '') || ORDNUNG.compare(a.name ?? '', b.name ?? '')
	);
	const zeilen = geordnet.flatMap((kind) =>
		(kind.medien ?? []).map((/** @type {any} */ m) => ({
			zellen: [
				kind.klasse ?? '',
				kind.name ?? '',
				m.titel ?? '',
				m.faellig_am ?? '',
				gemahntSatz(m.mahnstufe, m.letztes_mahndatum)
			]
		}))
	);
	const suche = sicht.suche.trim();

	return {
		titel: 'Mahnliste',
		// Die Nebenzeile nennt den Ausschnitt: Ein Blatt aus „Eskaliert" oder aus einer Klasse
		// sähe sonst aus wie die ganze Liste.
		nebenzeile: verbindeAngaben(
			sicht.ansicht === 'Alle' ? '' : (ANSICHTEN[sicht.ansicht] ?? sicht.ansicht),
			sicht.klasse ? `Klasse ${sicht.klasse}` : 'alle Klassen',
			suche ? `Suche: ${suche}` : '',
			`${anzahlText(geordnet.length, 'Kind', 'Kinder')}, ${anzahlText(zeilen.length, 'Ausleihe', 'Ausleihen')}`
		),
		spalten: [
			{ kopf: 'Klasse', art: 'einzeilig' },
			{ kopf: 'Schüler' },
			{ kopf: 'Titel' },
			{ kopf: 'Fällig seit', art: 'einzeilig' },
			{ kopf: 'Gemahnt', art: 'einzeilig' }
		],
		zeilen
	};
}
