import { describe, it, expect } from 'vitest';
import { klassenleitungsRubriken } from './lusdKlassenleitungen.js';
import { rubriken } from './lusdVorschauRubriken.js';

const vorschau = {
	geaendert: [{ klasse: '05F3', vorname: 'Erika', nachname: 'Muster' }],
	ohne_konto: [{ klasse: '07G1', vorname: 'Max', nachname: 'Beispiel' }]
};

/** @param {import('./lusdVorschauRubriken.js').Rubrik[]} liste @param {string} label */
const finde = (liste, label) => liste.find((r) => r.label === label);

describe('LUSD-Vorschau: Klassenleitungen', () => {
	it('nennt je Klasse die Lehrkraft, getrennt nach gefundenem und fehlendem Konto', () => {
		const alle = rubriken(/** @type {any} */ ({ modus: 'lusd_id', klassenleitungen: vorschau }));

		expect(finde(alle, 'Klassenleitungen')?.items).toEqual([
			{ id: '05F3', vorname: 'Erika', nachname: 'Muster', neue_klasse: '05F3' }
		]);
		expect(finde(alle, 'Klassenleitungen ohne Konto')?.items).toEqual([
			{ id: '07G1', vorname: 'Max', nachname: 'Beispiel', neue_klasse: '07G1' }
		]);
	});

	// Ohne die Spalte stünden zwei Nullen da, als hätte die Datei die Klassenleitungen genannt.
	it.each([null, undefined])('fehlt, wenn die Datei keine nennt (%s)', (klassenleitungen) => {
		const alle = rubriken(/** @type {any} */ ({ modus: 'lusd_id', klassenleitungen }));

		expect(alle.length).toBeGreaterThan(0);
		expect(alle.filter((r) => r.label.startsWith('Klassenleitungen'))).toEqual([]);
	});

	it('sagt, was ohne Konto geschieht, und nennt den Weg nur dem, der ihn gehen darf', () => {
		const hinweis = (/** @type {boolean} */ darf) =>
			finde(klassenleitungsRubriken(vorschau, darf), 'Klassenleitungen ohne Konto')?.hint;

		for (const darf of [true, false]) {
			expect(hinweis(darf)).toContain('Eingetragen wird niemand');
			expect(hinweis(darf)).toContain('der erkennbar jemand anderem gehört, entfällt');
		}
		expect(hinweis(true)).toContain('unter Einstellungen › Klassenleitungen');
		expect(hinweis(true)).not.toContain('Recht');
		expect(hinweis(false)).toContain('das Recht „Klassenleitungen eintragen“');
		expect(hinweis(false)).not.toContain('Einstellungen ›');
	});
});
