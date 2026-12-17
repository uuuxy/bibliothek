import { describe, it, expect } from 'vitest';
import { ordneBescheide } from './BescheideKopf.svelte';

/**
 * Die Ordnung der Bescheide. Die Namen sind so gewählt, dass Vorname und Nachname verschieden
 * ordnen; die Stände decken die fünf Fälle von bescheidStatus ab, ohne „erledigt“, das die
 * Liste nicht zeigt.
 */
const bescheide = [
	{
		referenznummer: 'S-3',
		schueler_name: 'Anna Zeidler',
		nachname: 'Zeidler',
		gesamtbetrag: 900,
		frist_bis: '2026-12-03T00:00:00+01:00',
		status: 'uebergeben'
	},
	{
		referenznummer: 'S-1',
		schueler_name: 'Bodo Ahrens',
		nachname: 'Ahrens',
		gesamtbetrag: 2500,
		frist_bis: '2026-12-01T00:00:00+01:00',
		status: 'offen',
		frist_abgelaufen: true
	},
	{
		referenznummer: 'S-2',
		schueler_name: 'Clara Maier',
		nachname: 'Maier',
		gesamtbetrag: 1200,
		frist_bis: '2026-12-02T00:00:00+01:00',
		status: 'offen'
	},
	{
		referenznummer: 'S-4',
		schueler_name: 'Dora Berg',
		nachname: 'Berg',
		gesamtbetrag: 400,
		frist_bis: '2026-12-04T00:00:00+01:00',
		status: 'uebergeben',
		rueckgabe_nach_uebergabe: true
	}
];
const forderungen = [
	{ schueler_name: 'Emil Weber', nachname: 'Weber', summe: 300, land: false },
	{ schueler_name: 'Fritz Becker', nachname: 'Becker', summe: 700, land: true }
];

/** @param {string} spalte @param {boolean} [absteigend] */
const nach = (spalte, absteigend = false) =>
	ordneBescheide(forderungen, bescheide, { spalte, absteigend });
/** @param {any[]} l */
const namen = (l) => l.map((z) => z.nachname);

describe('ordneBescheide', () => {
	it('ordnet „Schüler“ in beiden Gruppen nach dem Nachnamen', () => {
		expect(namen(nach('name').zeilen)).toEqual(['Ahrens', 'Berg', 'Maier', 'Zeidler']);
		expect(namen(nach('name').ausstehend)).toEqual(['Becker', 'Weber']);
	});

	it('ordnet „Stand“ nach Dringlichkeit: was eine Handlung verlangt, steht vorn', () => {
		expect(namen(nach('stand').zeilen)).toEqual(['Berg', 'Ahrens', 'Maier', 'Zeidler']);
		expect(namen(nach('stand').ausstehend)).toEqual(['Becker', 'Weber']);
	});

	it('ordnet Betrag und Frist nach dem Wert und dreht sie um', () => {
		expect(namen(nach('betrag').zeilen)).toEqual(['Berg', 'Zeidler', 'Maier', 'Ahrens']);
		expect(namen(nach('betrag', true).ausstehend)).toEqual(['Becker', 'Weber']);
		expect(namen(nach('frist', true).zeilen)).toEqual(['Berg', 'Zeidler', 'Maier', 'Ahrens']);
	});

	it('lässt Forderungen ohne Nummer und Frist in ihrer Reihenfolge', () => {
		expect(nach('referenz').ausstehend).toBe(forderungen);
		expect(nach('frist').ausstehend).toBe(forderungen);
		expect(namen(nach('referenz').zeilen)).toEqual(['Ahrens', 'Maier', 'Zeidler', 'Berg']);
	});
});
