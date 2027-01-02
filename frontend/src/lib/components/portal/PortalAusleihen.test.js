import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, within } from '@testing-library/svelte';
import PortalAusleihen from './PortalAusleihen.svelte';
import { apiFetch } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

let nummer = 0;
/** @param {Record<string, any>} felder */
const ausleihe = (felder) => ({
	ausleihe_id: `a${nummer++}`,
	barcode_id: `B-${nummer}`,
	titel: 'Tschick',
	isbn: '9783120000001',
	cover_url: '/uploads/covers/tschick.webp',
	ist_geraet: false,
	ausgeliehen_am: '2026-08-17T08:00:00+02:00',
	...felder
});

/** @param {any} antwort */
const serverLiefert = (antwort) =>
	vi
		.mocked(apiFetch)
		.mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => antwort }));

const zeilentexte = async () =>
	(await screen.findAllByRole('listitem')).map((li) => li.textContent?.replace(/\s+/g, ' ').trim());

describe('PortalAusleihen', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('zeigt Cover, Titel und seit wann, in der Reihenfolge des Servers', async () => {
		serverLiefert([
			ausleihe({ titel: 'Zebra', ausgeliehen_am: '2026-12-01T09:15:00+01:00' }),
			ausleihe({ titel: 'Anton', ausgeliehen_am: '2026-08-17T08:00:00+02:00' })
		]);
		render(PortalAusleihen);

		expect(await zeilentexte()).toEqual(['Zebra seit 01.12.2026', 'Anton seit 17.08.2026']);
		expect(screen.getByRole('button', { name: 'Cover von Zebra anzeigen' })).toBeTruthy();
		expect(apiFetch).toHaveBeenCalledWith('/api/ausleihen/eigene');
	});

	// Ein Klassensatz kommt als 28 Ausleihen, jede mit ihrer Uhrzeit und ihrem Barcode und womöglich
	// mit einem anderen Buch dazwischen.
	it('fasst gleiche Titel vom selben Tag zusammen, nicht über Tage oder Auflagen hinweg', async () => {
		serverLiefert([
			ausleihe({ ausgeliehen_am: '2026-12-01T09:15:00+01:00' }),
			ausleihe({ ausgeliehen_am: '2026-08-17T08:02:00+02:00' }),
			ausleihe({ titel: 'Anton', ausgeliehen_am: '2026-08-17T08:01:00+02:00' }),
			ausleihe({ ausgeliehen_am: '2026-08-17T08:00:00+02:00' }),
			ausleihe({ isbn: '9783120000002', ausgeliehen_am: '2026-08-17T07:59:00+02:00' })
		]);
		render(PortalAusleihen);

		expect(await zeilentexte()).toEqual([
			'Tschick seit 01.12.2026',
			'Tschick 2 Stück · seit 17.08.2026',
			'Anton seit 17.08.2026',
			'Tschick seit 17.08.2026'
		]);
	});

	// Beide Angaben schickt der Server mit. Eine Ausleihe an das Kollegium hat keine Frist, und ob die
	// Bibliothek das Buch sucht, steht in der Akte.
	it('setzt kein „Überfällig“ und kein „Gesucht“ an die Zeile', async () => {
		serverLiefert([
			ausleihe({ rueckgabe_frist: '2026-09-01T00:00:00+02:00' }),
			ausleihe({ titel: 'Anton', gesucht_seit: '2026-12-15T10:00:00+01:00' })
		]);
		render(PortalAusleihen);

		expect(await zeilentexte()).toEqual(['Tschick seit 17.08.2026', 'Anton seit 17.08.2026']);
	});

	it('zeigt ein Gerät mit seinem Symbol statt eines Covers', async () => {
		serverLiefert([ausleihe({ titel: 'Tablet 3', ist_geraet: true, isbn: '', cover_url: '' })]);
		render(PortalAusleihen);

		const zeile = await screen.findByRole('listitem');
		expect(zeile.querySelector('[data-icon="devices"]')).toBeTruthy();
		expect(within(zeile).queryByRole('button')).toBeNull();
	});

	it('sagt, wenn nichts ausgeliehen ist und wohin man sich wendet', async () => {
		serverLiefert([]);
		render(PortalAusleihen);

		expect(await screen.findByText('Keine Ausleihen')).toBeTruthy();
		expect(screen.getByText('Fehlt hier etwas, sag der Bibliothek Bescheid')).toBeTruthy();
	});

	// „Keine Ausleihen“ nach einem gescheiterten Abruf wäre eine falsche Auskunft.
	it.each([
		['der Server einen Fehler meldet', () => Promise.resolve({ ok: false, status: 500 })],
		['keine Antwort kommt', () => Promise.reject(new TypeError('Failed to fetch'))]
	])('zeigt den Fehler und lädt auf Wunsch neu, wenn %s', async (_, antwort) => {
		vi.mocked(apiFetch).mockImplementationOnce(/** @type {any} */ (antwort));
		render(PortalAusleihen);

		expect(await screen.findByText('Deine Ausleihen konnten nicht geladen werden')).toBeTruthy();
		expect(screen.queryByText('Keine Ausleihen')).toBeNull();

		serverLiefert([ausleihe({})]);
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		expect(await zeilentexte()).toEqual(['Tschick seit 17.08.2026']);
	});
});
