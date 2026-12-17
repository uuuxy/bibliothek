import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(),
	apiGet: vi.fn(),
	apiPost: vi.fn(),
	apiDelete: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	loeschenBestaetigen: vi.fn(async () => true)
}));

// Der Verlassen-Schutz der Seite fragt, was das Formular hier meldet.
const gemeldet = vi.hoisted(() => {
	/** @type {Array<() => boolean>} */
	const liste = [];
	return { liste };
});
vi.mock('../../stores/verlassenSchutz.svelte.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	meldeFormular: (/** @type {() => boolean} */ f) => gemeldet.liste.push(f)
}));
const ungespeichert = () => gemeldet.liste.at(-1)?.();

import { apiFetch, apiGet, apiPost, apiDelete } from '../../apiFetch.js';
import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
import Klassenleitungen from './Klassenleitungen.svelte';

// Scheitert das Laden, steht weder „Noch keine Zuordnungen" noch das Formular da: Hinzufügen
// ersetzt die Zuordnung derselben Klasse, und die stünde gerade nicht in der Liste.
describe('Klassenleitungen', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ['05F'] })
		);
	});

	it('zeigt nach einem gescheiterten Laden den Fehler statt einer leeren Liste', async () => {
		vi.mocked(apiGet).mockRejectedValueOnce(new Error('Netz weg'));
		const screen = render(Klassenleitungen);

		await waitFor(() => expect(screen.getByRole('alert')).toBeTruthy());
		expect(screen.queryByText('Noch keine Zuordnungen vorhanden')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Hinzufügen' })).toBeNull();
	});

	it('lädt auf „Erneut versuchen" neu und zeigt dann Liste und Formular', async () => {
		vi.mocked(apiGet).mockRejectedValueOnce(new Error('Netz weg'));
		vi.mocked(apiGet).mockResolvedValueOnce([
			{ klasse: '05F', lehrer_email: 'lehrkraft@schule.example' }
		]);
		const screen = render(Klassenleitungen);

		await fireEvent.click(await screen.findByRole('button', { name: 'Erneut versuchen' }));

		expect(await screen.findByText('lehrkraft@schule.example')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Hinzufügen' })).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});
});

const ZEILE = { klasse: '05F', lehrer_email: 'lehrkraft@schule.example' };

// Ein zweiter Klick vor der Antwort schickte ein zweites DELETE: Nach „Zuordnung für 05F
// gelöscht." stand „Kein Eintrag für diese Klasse". Ging die Antwort verloren, blieb die gelöschte
// Zeile stehen. Beides in Chromium, Firefox und WebKit.
describe('Klassenleitungen: Löschen', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		// Ganz zurück: Ein unverbrauchter Wert aus einem Fall davor käme sonst als erste Antwort.
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiDelete).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ['05F'] })
		);
	});

	it('schickt bei einem zweiten Klick vor der Antwort kein zweites DELETE', async () => {
		vi.mocked(apiGet).mockResolvedValue([ZEILE]);
		/** @type {(wert?: any) => void} */
		let antworte = () => {};
		vi.mocked(apiDelete).mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
		const screen = render(Klassenleitungen);
		const knopf = await screen.findByRole('button', { name: 'Zuordnung für 05F löschen' });

		await fireEvent.click(knopf);
		await fireEvent.click(knopf);

		expect(apiDelete).toHaveBeenCalledTimes(1);
		expect(
			/** @type {HTMLButtonElement} */ (knopf).disabled,
			'gesperrt, solange das Löschen läuft'
		).toBe(true);
		antworte();
		await waitFor(() => expect(apiGet).toHaveBeenCalledTimes(2));
	});

	// Nichts nimmt das Löschen zurück, und der Versand an die Klasse entfällt danach still.
	it('fragt vorher und löscht nach „Abbrechen" nicht', async () => {
		vi.mocked(apiGet).mockResolvedValue([ZEILE]);
		vi.mocked(apiDelete).mockResolvedValue(undefined);
		const screen = render(Klassenleitungen);
		const knopf = await screen.findByRole('button', { name: 'Zuordnung für 05F löschen' });

		vi.mocked(loeschenBestaetigen).mockResolvedValueOnce(false);
		await fireEvent.click(knopf);
		await waitFor(() =>
			expect(loeschenBestaetigen).toHaveBeenCalledWith(
				'Zuordnung für 05F löschen?',
				expect.stringContaining('beim Versand übersprungen')
			)
		);
		expect(apiDelete).not.toHaveBeenCalled();

		await fireEvent.click(knopf);
		await waitFor(() => expect(apiDelete).toHaveBeenCalledTimes(1));
	});

	it('lädt die Liste auch nach einem Fehler neu', async () => {
		vi.mocked(apiGet).mockResolvedValueOnce([ZEILE]).mockResolvedValueOnce([]);
		vi.mocked(apiDelete).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		const screen = render(Klassenleitungen);

		await fireEvent.click(await screen.findByRole('button', { name: 'Zuordnung für 05F löschen' }));

		await waitFor(() => expect(screen.queryByText(ZEILE.lehrer_email)).toBeNull());
		expect(apiGet).toHaveBeenCalledTimes(2);
	});

	// docs/sweeps.md, „Abschnitt leer statt gescheitert": Scheitert nur das Auffrischen, bleibt die
	// Liste von vorhin stehen; den Grund meldet apiGet selbst.
	it('lässt Liste und Formular stehen, wenn nach dem Löschen auch das Neuladen scheitert', async () => {
		vi.mocked(apiGet)
			.mockResolvedValueOnce([ZEILE])
			.mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		vi.mocked(apiDelete).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		const screen = render(Klassenleitungen);

		await fireEvent.click(await screen.findByRole('button', { name: 'Zuordnung für 05F löschen' }));

		await waitFor(() => expect(apiGet).toHaveBeenCalledTimes(2));
		expect(await screen.findByText(ZEILE.lehrer_email)).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Hinzufügen' })).toBeTruthy();
		expect(screen.queryByRole('alert')).toBeNull();
	});
});

// docs/sweeps.md, „Ladekreis nimmt der Liste den Platz": Wiche die Liste ihm, stünde danach wieder
// der Anfang der Seite im Bild.
describe('Klassenleitungen: Nachladen', () => {
	const A = { klasse: '05F', lehrer_email: 'a@schule.example' };
	const B = { klasse: '06F', lehrer_email: 'b@schule.example' };
	beforeEach(() => {
		vi.mocked(apiGet).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ['05F'] })
		);
	});

	it('lässt die Liste stehen, bis die neue da ist', async () => {
		/** @type {(zeilen: any[]) => void} */
		let antworte = () => {};
		vi.mocked(apiGet)
			.mockResolvedValueOnce([A, B])
			.mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
		vi.mocked(apiDelete).mockResolvedValueOnce(undefined);
		const screen = render(Klassenleitungen);
		await fireEvent.click(await screen.findByRole('button', { name: 'Zuordnung für 05F löschen' }));

		await waitFor(() => expect(apiGet).toHaveBeenCalledTimes(2));
		expect(screen.getByText(B.lehrer_email)).toBeTruthy();
		antworte([B]);
		await waitFor(() => expect(screen.queryByText(A.lehrer_email)).toBeNull());
		expect(screen.getByText(B.lehrer_email)).toBeTruthy();
	});

	it('zeigt von zwei Antworten die zur jüngeren Anfrage', async () => {
		/** @type {(zeilen: any[]) => void} */
		let spaet = () => {};
		vi.mocked(apiGet)
			.mockReturnValueOnce(new Promise((fertig) => (spaet = fertig)))
			.mockResolvedValueOnce([A]);
		vi.mocked(apiPost).mockResolvedValue({});
		const screen = render(Klassenleitungen);
		await fireEvent.click(await screen.findByRole('combobox'));
		await fireEvent.click(await screen.findByRole('option', { name: '05F' }));
		await fireEvent.input(screen.getByLabelText(/^E-Mail/), { target: { value: A.lehrer_email } });
		await fireEvent.click(screen.getByRole('button', { name: 'Hinzufügen' }));
		expect(await screen.findByText(A.lehrer_email)).toBeTruthy();

		spaet([]);
		await new Promise((weiter) => setTimeout(weiter));
		expect(screen.getByText(A.lehrer_email)).toBeTruthy();
	});
});

// Hinzufügen schreibt die Zuordnung mit Klasse und Adresse.
describe('Klassenleitungen: Hinzufügen', () => {
	it('schickt Klasse und Adresse an den Server', async () => {
		vi.clearAllMocks();
		vi.mocked(apiGet).mockResolvedValue([]);
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ['05F'] })
		);
		vi.mocked(apiPost).mockResolvedValue({});
		const screen = render(Klassenleitungen);

		const klasse = await screen.findByRole('combobox');
		await fireEvent.click(klasse);
		await fireEvent.click(await screen.findByRole('option', { name: '05F' }));
		await fireEvent.input(screen.getByLabelText(/^E-Mail/), {
			target: { value: 'lehrkraft@schule.de' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Hinzufügen' }));

		await waitFor(() =>
			expect(apiPost).toHaveBeenCalledWith('/api/klassen-mapping', {
				klasse: '05F',
				lehrer_email: 'lehrkraft@schule.de'
			})
		);
	});

	// Die Klasse ist eine Auswahl: ohne sie gesperrt. Eine fehlende Adresse nennt der Klick am
	// Feld, führt dorthin und schickt nichts.
	it('sperrt ohne Klasse und nennt eine fehlende Adresse beim Klick', async () => {
		vi.clearAllMocks();
		vi.mocked(apiGet).mockResolvedValue([]);
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ['05F'] })
		);
		const screen = render(Klassenleitungen);
		const knopf = /** @type {HTMLButtonElement} */ (
			await screen.findByRole('button', { name: 'Hinzufügen' })
		);
		expect(knopf.disabled).toBe(true);
		expect(ungespeichert(), 'leeres Formular').toBe(false);
		const adresse = screen.getByLabelText(/^E-Mail/);
		await fireEvent.input(adresse, { target: { value: 'l@schule.example' } });
		expect(ungespeichert(), 'nur die Adresse').toBe(true);
		await fireEvent.input(adresse, { target: { value: '' } });
		await fireEvent.click(await screen.findByRole('combobox'));
		await fireEvent.click(await screen.findByRole('option', { name: '05F' }));
		expect(ungespeichert(), 'nur die Klasse').toBe(true);
		expect(knopf.disabled).toBe(false);

		const feld = screen.getByLabelText(/^E-Mail/);
		expect(feld.getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		await fireEvent.click(knopf);
		expect(screen.getByText('Bitte die E-Mail-Adresse der Klassenleitung eintragen')).toBeTruthy();
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		await waitFor(() => expect(document.activeElement).toBe(feld));
		expect(apiPost).not.toHaveBeenCalled();
	});
});

// Die Klasse ordnet nach Jahrgang und Buchstabe, 5b vor 10a; die E-Mail-Adresse ordnet nicht, sie
// ist eine Kennung wie in der Benutzerliste.
describe('Klassenleitungen: Sortieren', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ['05F'] })
		);
		vi.mocked(apiGet).mockResolvedValue([
			{ klasse: '10a', lehrer_email: 'a@schule.example' },
			{ klasse: '5b', lehrer_email: 'b@schule.example' },
			{ klasse: '7c', lehrer_email: 'c@schule.example' }
		]);
	});

	it('ordnet nach der Klasse und dreht mit einem Klick um', async () => {
		const screen = render(Klassenleitungen);
		await screen.findByText('5b');
		const folge = () =>
			screen
				.getAllByRole('row')
				.slice(1)
				.map((z) => z.querySelector('td')?.textContent?.trim())
				.join(' ');

		expect(folge()).toBe('5b 7c 10a');
		await fireEvent.click(screen.getByRole('button', { name: 'Nach Klasse absteigend sortieren' }));
		expect(folge()).toBe('10a 7c 5b');
		expect(screen.queryByRole('button', { name: /Nach Lehrer/ })).toBeNull();
	});
});
