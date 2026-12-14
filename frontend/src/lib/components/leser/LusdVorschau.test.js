import { describe, it, expect } from 'vitest';
import { render, within } from '@testing-library/svelte';
import { SvelteSet } from 'svelte/reactivity';
import LusdVorschau from './LusdVorschau.svelte';

const schueler = { id: 's1', vorname: 'Ada', nachname: 'Muster', alte_klasse: '05A' };
const leitung = { klasse: '07G1', vorname: 'Max', nachname: 'Beispiel' };
const paar = {
	zeile: 2,
	schueler_id: 's2',
	alt_vorname: 'Ada',
	alt_nachname: 'Alt',
	alt_klasse: '05A',
	neu_vorname: 'Ada',
	neu_nachname: 'Neu',
	neu_klasse: '06A',
	grund: 'Gleicher Schuleintritt',
	sicher: true,
	war_abgaenger: false,
	bestaetigt: true
};
const voll = {
	modus: 'lusd_id',
	karenz_tage: 90,
	umbenennungen: [paar],
	new_students: [schueler],
	adoptions: [{ ...schueler, schueler_id: 's1' }],
	class_changes: [schueler],
	rueckkehrer: [schueler],
	graduates: [schueler],
	nicht_im_export: [schueler],
	nicht_abgleichbar: [schueler],
	dubletten_abweichend: [schueler],
	mehrdeutig: [schueler],
	klassenleitungen: { geaendert: [leitung], ohne_konto: [leitung] }
};

/** Je Gruppe ihre Überschrift und die Rubriken darunter. @param {any} ergebnis @param {boolean} [abgeschlossen] */
function gruppen(ergebnis, abgeschlossen = false) {
	const { container } = render(LusdVorschau, {
		props: { ergebnis, gewaehlt: new SvelteSet(), abgeschlossen }
	});
	return within(container)
		.getAllByRole('region')
		.map((region) => ({
			titel: within(region).getByRole('heading').textContent,
			rubriken: [...region.querySelectorAll('summary p:first-child')].map((p) => p.textContent),
			text: region.textContent
		}));
}
const aendert = [
	'Neue Schüler',
	'Zusammengeführt',
	'Klassenwechsel',
	'Rückkehrer',
	'Ehemalige',
	'Klassenleitungen'
];
const klaeren = [
	'Nicht abgleichbar',
	'Doppelt in der Datei',
	'Mehrdeutig',
	'Klassenleitungen ohne Konto'
];

describe('LusdVorschau: drei Gruppen', () => {
	it('stellt voran, was zu klären ist', () => {
		expect(gruppen(voll).map((g) => [g.titel, g.rubriken])).toEqual([
			['Zu klären', ['Vermutlich dieselbe Person', ...klaeren]],
			['Ändert sich', aendert],
			['Bleibt', ['Nicht im Export']]
		]);
	});

	// Der Import hat über die Paare entschieden: Unter „Zu klären“ verlangten sie eine Wahl, die es
	// nicht mehr gibt.
	it('führt die Paare nach dem Import unter den Änderungen', () => {
		expect(gruppen(voll, true).map((g) => [g.titel, g.rubriken])).toEqual([
			['Zu klären', klaeren],
			['Ändert sich', ['Vermutlich dieselbe Person', ...aendert]],
			['Bleibt', ['Nicht im Export']]
		]);
	});

	// Über der Vorschau kann eine Warnung stehen, etwa vor auffällig vielen Ehemaligen: Ein „Nichts zu
	// klären“ darunter nähme sie zurück.
	it('lässt weg, was leer ist, auch die Gruppe „Zu klären“', () => {
		const ergebnis = { modus: 'lusd_id', umbenennungen: [], new_students: [schueler] };

		expect(gruppen(ergebnis).map((g) => [g.titel, g.rubriken])).toEqual([
			['Ändert sich', ['Neue Schüler']]
		]);
	});

	it('sagt, wenn die Datei nichts ändert', () => {
		const [, gruppe] = gruppen({ modus: 'lusd_id', umbenennungen: [], mehrdeutig: [schueler] });

		expect(gruppe.titel).toBe('Ändert sich');
		expect(gruppe.text).toContain('Keine Änderungen');
	});
});
