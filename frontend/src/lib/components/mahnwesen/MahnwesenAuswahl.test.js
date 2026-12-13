import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';
import { tick } from 'svelte';
import MahnwesenAuswahl from './MahnwesenAuswahl.svelte';
import MahnwesenSuchleiste from './MahnwesenSuchleiste.svelte';
import { apiFetch } from '../../apiFetch.js';
import { mahnwesenStore } from '../../stores/mahnwesen.svelte.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	...(await importOriginal()),
	apiFetch: vi.fn()
}));

/** @param {string} id */
const kind = (id) => ({ schueler_id: id, name: `Kind ${id}`, klasse: '5a', medien: [] });

beforeEach(async () => {
	/** @type {any} */ (apiFetch).mockResolvedValue({
		ok: true,
		json: async () => ({ klassen: [{ klasse: '5a', schueler: [kind('s1'), kind('s2')] }] })
	});
	await mahnwesenStore.lade();
	if (mahnwesenStore.klassen.length === 0) throw new Error('Testdaten nicht geladen');
});
afterEach(() => mahnwesenStore.waehleKeine());

const LEISTE = { name: 'Aktionen für die ausgewählten Schüler' };
/** @param {HTMLElement} leiste */
const knoepfe = (leiste) =>
	[...leiste.querySelectorAll('button')].map((b) =>
		(b.getAttribute('aria-label') ?? b.textContent ?? '').trim()
	);

// Die Aktionen für angekreuzte Kinder stehen unten in der Leiste wie in jeder anderen Liste. Der Druck
// zählt die Mahnung (POST /api/admin/mahnungen/bulk-print verlangt send_dunning), der Bescheid
// verbraucht eine Referenznummer (issue_notices) und gilt genau einem Kind.
describe('MahnwesenAuswahl', () => {
	it('erscheint mit dem ersten Kästchen und geht mit dem X', async () => {
		const r = render(MahnwesenAuswahl, {
			onBescheid: () => {},
			darfBescheid: true,
			darfMahnen: true
		});
		expect(r.queryByRole('region', LEISTE)).toBeNull();

		mahnwesenStore.schalteAuswahl('s1');
		await tick();
		const leiste = r.getByRole('region', LEISTE);
		expect(leiste.textContent).toContain('1 ausgewählt');
		expect(knoepfe(leiste)).toEqual([
			'Mahnbriefe drucken',
			'Bescheid erstellen',
			'Auswahl aufheben'
		]);

		await fireEvent.click(r.getByRole('button', { name: 'Auswahl aufheben' }));
		expect(r.queryByRole('region', LEISTE)).toBeNull();
		expect(mahnwesenStore.gewaehlteKennungen.size).toBe(0);
	});

	it.each([
		['darfMahnen', { darfMahnen: true, darfBescheid: false }, ['Mahnbriefe drucken']],
		['darfBescheid', { darfMahnen: false, darfBescheid: true }, ['Bescheid erstellen']],
		['keinem Recht', { darfMahnen: false, darfBescheid: false }, []]
	])('zeigt mit %s nur, was die Route dahinter annimmt', (_name, rechte, erwartet) => {
		mahnwesenStore.schalteAuswahl('s1');
		const r = render(MahnwesenAuswahl, { onBescheid: () => {}, ...rechte });
		expect(knoepfe(r.getByRole('region', LEISTE))).toEqual([...erwartet, 'Auswahl aufheben']);
	});

	it('zeigt den Bescheid nur bei genau einem Kind, für genau dieses', async () => {
		const onBescheid = vi.fn();
		mahnwesenStore.schalteAuswahl('s1');
		const r = render(MahnwesenAuswahl, { onBescheid, darfBescheid: true, darfMahnen: false });
		// Umrandet: In der Leiste trägt nur „Mahnbriefe drucken“ Gewicht (docs/sweeps.md, Toolbars).
		const knopf = r.getByRole('button', { name: 'Bescheid erstellen' });
		expect(knopf.className).toContain('border-outline-variant');
		await fireEvent.click(knopf);
		expect(onBescheid).toHaveBeenCalledWith('s1');

		mahnwesenStore.schalteAuswahl('s2');
		await tick();
		expect(r.queryByRole('button', { name: 'Bescheid erstellen' })).toBeNull();
	});
});

// „Alle anmahnen“ träfe neben zwei angekreuzten Kindern die ganze Liste. Unsichtbar statt weg: Fehlte
// die Zeile, spränge die Liste beim ersten Haken.
it('die Knöpfe für die ganze Liste weichen der Auswahl und behalten ihren Platz', async () => {
	const r = render(MahnwesenSuchleiste, { onMahnlauf: () => {}, darfMahnen: true });
	const alle = ['Aktualisieren', 'Liste drucken', /^Alle anmahnen/].map((name) =>
		r.getByRole('button', { name })
	);
	const unsichtbar = () => alle.map((b) => b.isConnected && b.closest('.invisible') !== null);
	expect(unsichtbar()).toEqual([false, false, false]);

	mahnwesenStore.schalteAuswahl('s1');
	await tick();
	expect(unsichtbar()).toEqual([true, true, true]);

	mahnwesenStore.waehleKeine();
	await tick();
	expect(unsichtbar()).toEqual([false, false, false]);
});
