import { describe, it, expect } from 'vitest';
import { eigentumZeile } from './exemplarEigentum.js';

describe('eigentumZeile', () => {
	it('nennt Wert und Herkunft je Quelle', () => {
		expect(
			eigentumZeile({
				eigentum: 'land',
				eigentum_herkunft: 'altsoftware',
				altsoftware_eigentumsvermerk: 'Land Hessen'
			})
		).toEqual({ wer: 'Land', herkunft: 'laut der bisherigen Bibliothekssoftware: „Land Hessen“' });
		expect(eigentumZeile({ eigentum: 'schultraeger', eigentum_herkunft: 'hand' })).toEqual({
			wer: 'Schulträger',
			herkunft: 'von Hand gesetzt'
		});
		expect(eigentumZeile({ eigentum: 'land', eigentum_herkunft: 'bestellung' })).toEqual({
			wer: 'Land',
			herkunft: 'aus der Bestellung'
		});
		expect(eigentumZeile({ eigentum: 'land', eigentum_herkunft: 'vorgabe' })?.herkunft).toBe(
			'Vorgabe, weil Lernmittel'
		);
		expect(
			eigentumZeile({ eigentum: 'schultraeger', eigentum_herkunft: 'vorgabe' })?.herkunft
		).toBe('Vorgabe, weil kein Lernmittel');
	});

	it('zeigt einen Wortlaut aus der bisherigen Bibliothekssoftware, der das Eigentum nicht gesetzt hat', () => {
		expect(
			eigentumZeile({
				eigentum: 'schultraeger',
				eigentum_herkunft: 'vorgabe',
				altsoftware_eigentumsvermerk: 'Förderverein'
			})?.herkunft
		).toBe(
			'Vorgabe, weil kein Lernmittel · laut der bisherigen Bibliothekssoftware: „Förderverein“'
		);
		expect(
			eigentumZeile({
				eigentum: 'schultraeger',
				eigentum_herkunft: 'hand',
				altsoftware_eigentumsvermerk: 'Land Hessen'
			})?.herkunft
		).toBe('von Hand gesetzt · laut der bisherigen Bibliothekssoftware: „Land Hessen“');
	});

	it('erfindet nichts, wenn der Server kein Eigentum liefert', () => {
		expect(eigentumZeile({})).toBeNull();
		expect(eigentumZeile({ eigentum: 'stadt', eigentum_herkunft: 'hand' })).toBeNull();
	});
});
