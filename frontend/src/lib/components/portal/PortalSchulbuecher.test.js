import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import PortalSchulbuecher from './PortalSchulbuecher.svelte';
import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

const LISTE = {
	faecher: [{ fach: 'Mathematik', titel: 1, gesamt: 30, verliehen: 0, verfuegbar: 30 }],
	titel: []
};

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
});

// Lehnt der Server ab, steht sein Grund an der Stelle der Liste. Auch das Lesen des Grundes
// dauert: Hat inzwischen ein neuer Abruf begonnen, verdeckt der alte die neue Liste nicht.
describe('PortalSchulbuecher: der Server lehnt ab', () => {
	it('nennt den Grund, den der Server angibt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(403, { error: 'Keine Berechtigung für diese Aktion' })
		);
		const screen = render(PortalSchulbuecher);

		expect(await screen.findByText('Keine Berechtigung für diese Aktion')).toBeTruthy();
	});

	it('lädt mit „Erneut versuchen“ noch einmal und zeigt danach die Liste', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(serverAntwort(500, { error: 'Die Datenbank antwortet nicht' }))
			.mockResolvedValue(serverAntwort(200, LISTE));
		const screen = render(PortalSchulbuecher);
		await screen.findByText('Die Datenbank antwortet nicht');

		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));

		expect(await screen.findByTestId('schulbuecher-faecher')).toBeTruthy();
		expect(screen.queryByText('Die Datenbank antwortet nicht')).toBeNull();
	});

	it('lässt die Ablehnung eines überholten Abrufs nicht über der neuen Liste stehen', async () => {
		/** @type {(rumpf: string) => void} */
		let alterGrund = () => {};
		vi.mocked(apiFetch)
			.mockResolvedValueOnce({
				...serverAntwort(500),
				text: () => new Promise((ja) => (alterGrund = ja))
			})
			.mockResolvedValue(serverAntwort(200, LISTE));
		const screen = render(PortalSchulbuecher);
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1));

		await fireEvent.click(screen.getByRole('combobox', { name: 'Nach Jahrgang filtern' }));
		await fireEvent.click(screen.getByRole('option', { name: 'Jahrgang 6' }));
		await screen.findByTestId('schulbuecher-faecher');

		alterGrund(JSON.stringify({ error: 'Ein interner Serverfehler ist aufgetreten' }));
		await new Promise((weiter) => setTimeout(weiter, 0));

		expect(screen.queryByText('Ein interner Serverfehler ist aufgetreten')).toBeNull();
		expect(screen.getByTestId('schulbuecher-faecher')).toBeTruthy();
	});
});

// Der Fachsprecher braucht zum Nachbestellen die genaue ISBN: Ein Klick auf die Kachel öffnet das
// Seitenblatt mit Bestand und ISBN zum Kopieren; ein zweiter Klick oder das Kreuz schließt es.
describe('PortalSchulbuecher: das Seitenblatt', () => {
	const BUCH = {
		id: 'm-7',
		title: 'Lambacher Schweizer 7',
		subject: 'Mathematik',
		isbn: '9783127345678',
		coverUrl: '',
		gesamt: 30,
		verfuegbar: 12,
		jahrgangVon: 7,
		jahrgangBis: 7
	};

	it('ein Klick auf die Kachel zeigt Bestand und ISBN, ein zweiter und das Kreuz schließen', async () => {
		vi.mocked(apiFetch).mockResolvedValue(serverAntwort(200, { ...LISTE, titel: [BUCH] }));
		const screen = render(PortalSchulbuecher);
		await fireEvent.click(await screen.findByRole('button', { name: /Mathematik/ }));
		const kachel = await screen.findByRole('button', {
			name: /^Lambacher Schweizer 7 .*Angaben zeigen$/
		});

		await fireEvent.click(kachel);
		const blatt = screen.getByRole('complementary', { name: 'Lambacher Schweizer 7' });
		expect(blatt.textContent).toContain('Mathematik · Jahrgang 7');
		expect(blatt.textContent).toContain('12 von 30');
		expect(screen.getByRole('button', { name: 'ISBN: 9783127345678' })).toBeTruthy();

		await fireEvent.click(kachel);
		expect(screen.queryByRole('complementary')).toBeNull();

		await fireEvent.click(kachel);
		await fireEvent.click(screen.getByRole('button', { name: 'Schließen' }));
		expect(screen.queryByRole('complementary')).toBeNull();
	});

	// Ein Buch, das nur bestellt ist, steht mit da. Ohne das Zeichen sähe es aus wie eines, das
	// die Schule nicht hat, und jemand bestellte es ein zweites Mal.
	it('ein nur bestelltes Buch trägt auf der Kachel „30 bestellt“', async () => {
		const nurBestellt = { ...BUCH, gesamt: 0, verfuegbar: 0, imZulauf: 30 };
		vi.mocked(apiFetch).mockResolvedValue(serverAntwort(200, { ...LISTE, titel: [nurBestellt] }));
		const screen = render(PortalSchulbuecher);
		await fireEvent.click(await screen.findByRole('button', { name: /Mathematik/ }));

		const raster = await screen.findByTestId('schulbuecher-raster');
		expect(raster.querySelector('[data-chip]')?.textContent?.trim()).toBe('30 bestellt');
	});
});

// Dieselben Bausteine wie in den anderen Reitern: die Suchpille mit Lupe, der Ladekreis und
// der Ladefehler (docs/sweeps.md: ui/Suchpille, ui/Ladekreis, ui/LadeFehler).
describe('PortalSchulbuecher: Suche, Laden, Ladefehler', () => {
	it('sucht in der Pille und zeigt beim Laden den Ladekreis', () => {
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));
		const screen = render(PortalSchulbuecher);

		const feld = screen.getByRole('searchbox', { name: 'Schulbücher durchsuchen' });
		expect(feld.closest('.rounded-full')?.className).toContain('h-12');
		expect(screen.getByRole('progressbar')).toBeTruthy();
		expect(screen.queryByText('Wird geladen …')).toBeNull();
	});

	it('zeigt den Ladefehler mit Titel', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('Netz weg'));
		const screen = render(PortalSchulbuecher);

		expect(await screen.findByText('Schulbücher nicht geladen')).toBeTruthy();
		expect(screen.getByRole('alert').textContent).toContain(
			'Schulbücher konnten nicht geladen werden'
		);
	});
});
