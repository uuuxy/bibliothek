import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import Bestandsbuch from './Bestandsbuch.svelte';

const antwort = /** @type {any} */ ({
	ok: true,
	json: async () => ({ von: '2026-03-16', bis: '2026-09-15', abschnitte: [] })
});

/** Die erste Antwort kommt erst, wenn der Test sie freigibt; die Rückgabe gibt sie frei. */
function zeigeMitSpaeterAntwort() {
	/** @type {(wert: any) => void} */
	let freigeben = () => {};
	vi.mocked(apiFetch).mockReturnValue(new Promise((r) => (freigeben = r)));
	const screen = render(Bestandsbuch, {
		pfad: 'zugangsbuch',
		buchname: 'Zugangsbuch',
		wortSingular: 'Zugang',
		spalten: [{ kopf: 'Titel', feld: 'titel' }]
	});
	const feld = (/** @type {string} */ name) =>
		/** @type {HTMLInputElement} */ (screen.getByLabelText(name));
	return { screen, von: feld('Von'), bis: feld('Bis'), freigeben: () => freigeben(antwort) };
}

beforeEach(() => {
	vi.clearAllMocks();
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(new Date(2026, 7, 10, 9, 0));
});
afterEach(() => vi.useRealTimers());

// Wer den Zeitraum eingibt, während das Buch noch lädt, verliert die Eingabe nicht an die
// Vorgabe des Servers; das Feld, das niemand angefasst hat, zeigt den geladenen Zeitraum.
describe('Bestandsbuch: Zeitraum eingeben, während das Buch lädt', () => {
	it('lässt ein angefangenes Datum stehen und füllt das andere Feld', async () => {
		const { screen, von, bis, freigeben } = zeigeMitSpaeterAntwort();

		await fireEvent.input(von, { target: { value: '01.0' } });
		freigeben();

		await screen.findByText('Kein Zugang in diesem Zeitraum');
		expect(von.value).toBe('01.0');
		expect(bis.value).toBe('15.09.2026');

		await fireEvent.input(von, { target: { value: '01.04.2026' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Anzeigen' }));
		expect(apiFetch).toHaveBeenLastCalledWith(
			'/api/bestand/zugangsbuch?von=2026-04-01&bis=2026-09-15'
		);
	});

	it('lässt ein im Kalender gewähltes Datum stehen', async () => {
		const { screen, von, bis, freigeben } = zeigeMitSpaeterAntwort();

		await fireEvent.click(screen.getAllByRole('button', { name: 'Kalender öffnen' })[1]);
		await fireEvent.click(screen.getByRole('button', { name: 'Montag, 3. August 2026' }));
		await fireEvent.click(screen.getByRole('button', { name: 'OK' }));
		freigeben();

		await screen.findByText('Kein Zugang in diesem Zeitraum');
		expect(von.value).toBe('16.03.2026');
		expect(bis.value).toBe('03.08.2026');
	});
});

/** @param {number} status @param {string} meldung */
const abgelehnt = (status, meldung) =>
	/** @type {any} */ ({ ok: false, status, text: async () => JSON.stringify({ error: meldung }) });

// Einen abgelehnten Zeitraum lehnt der Server auch beim zweiten Versuch ab: Die Meldung steht am
// Feld, die geladene Liste bleibt, und „Erneut versuchen“ gibt es nur, wo Warten hilft.
describe('Bestandsbuch: Der Server lehnt ab', () => {
	it('zeigt die Ablehnung des Zeitraums unter „Bis“, bis ein Datum sich ändert', async () => {
		const { screen, von, bis, freigeben } = zeigeMitSpaeterAntwort();
		freigeben();
		await screen.findByText('Kein Zugang in diesem Zeitraum');

		vi.mocked(apiFetch).mockResolvedValue(
			abgelehnt(400, 'Der Zeitraum darf höchstens ein Jahr umfassen')
		);
		await fireEvent.input(von, { target: { value: '01.01.2025' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Anzeigen' }));

		await vi.waitFor(() => expect(bis.getAttribute('aria-invalid')).toBe('true'));
		expect(screen.getByText('Der Zeitraum darf höchstens ein Jahr umfassen')).toBeTruthy();
		expect(document.activeElement).toBe(bis);
		expect(screen.queryByRole('button', { name: 'Erneut versuchen' })).toBeNull();
		expect(screen.getByText('Kein Zugang in diesem Zeitraum')).toBeTruthy();

		await fireEvent.input(von, { target: { value: '01.10.2025' } });
		expect(bis.getAttribute('aria-invalid')).toBeNull();
		expect(screen.queryByText('Der Zeitraum darf höchstens ein Jahr umfassen')).toBeNull();
	});

	it('bietet nach einem Serverfehler einen neuen Versuch an, nach fehlendem Recht nicht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(abgelehnt(500, 'Interner Fehler'));
		const props = {
			pfad: 'zugangsbuch',
			buchname: 'Zugangsbuch',
			wortSingular: 'Zugang',
			spalten: []
		};
		const erst = render(Bestandsbuch, props);
		expect(await erst.findByRole('button', { name: 'Erneut versuchen' })).toBeTruthy();
		erst.unmount();

		vi.mocked(apiFetch).mockResolvedValue(abgelehnt(403, 'Keine Berechtigung'));
		const dann = render(Bestandsbuch, props);
		await dann.findByText('Keine Berechtigung');
		expect(dann.queryByRole('button', { name: 'Erneut versuchen' })).toBeNull();
	});
});
