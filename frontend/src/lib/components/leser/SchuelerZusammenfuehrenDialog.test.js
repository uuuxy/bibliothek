import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import SchuelerZusammenfuehrenDialog from './SchuelerZusammenfuehrenDialog.svelte';
import { apiClient, apiFetch } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() },
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => `Fehler ${res.status}`)
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

// Raster-Funde 02.09.2026 (Frontend-Prüfer, Funde 2 und 3) an der Kandidatensuche des
// Zusammenführen-Dialogs. Die Suche ist ein Schreibpfad in eine Liste, aus der ein
// UNUMKEHRBARER Schritt folgt — wer hier den falschen Kandidaten sieht, führt den
// falschen Datensatz zusammen. Deshalb gilt an der Liste, was an der Theke gilt:
// nur die jüngste Antwort schreibt, ein Fehler heißt „Fehler“ und nicht „nichts da“,
// und ein neu geöffneter Dialog zeigt nie die Liste des vorigen Schülers.

const PROFIL = { id: 'quelle', vorname: 'Lena', nachname: 'Alt', klasse: '07A', barcode_id: 'S-1' };
const KANDIDAT = (id, nachname) => ({
	id,
	vorname: 'Lena',
	nachname,
	klasse: '07A',
	barcode_id: `S-${id}`
});

/** Ein Versprechen, das der Test von außen einlöst — so bestimmt der Test die Antwort-Reihenfolge. */
function offen() {
	/** @type {(v: any) => void} */
	let einloesen = () => {};
	/** @type {(e: any) => void} */
	let verwerfen = () => {};
	const promise = new Promise((res, rej) => {
		einloesen = res;
		verwerfen = rej;
	});
	return { promise, einloesen, verwerfen };
}

const antwort = (liste) => ({ ok: true, status: 200, json: async () => liste });

/** Microtasks durchlaufen lassen (fetch → json → Zustand → DOM). */
const stillhalten = () => vi.advanceTimersByTimeAsync(0);

/** Tippt in das Suchfeld und lässt die Entprellung (250 ms) ablaufen. */
async function tippe(screen, text) {
	await fireEvent.input(screen.getByLabelText('Anderen Datensatz suchen'), {
		target: { value: text }
	});
	await vi.advanceTimersByTimeAsync(250);
}

function oeffne() {
	return render(SchuelerZusammenfuehrenDialog, {
		props: { open: true, leser: PROFIL, onMerged: vi.fn() }
	});
}

beforeEach(() => {
	vi.useFakeTimers();
	vi.mocked(apiFetch).mockReset();
});
afterEach(() => {
	vi.useRealTimers();
});

// Die Akte eines Abgängers lieferte ist_abgaenger nicht; am offenen Datensatz fehlte die Marke,
// die der Treffer der Suche trägt. Dass die Akte das Feld liefert, belegt
// internal/api/leser/leserakte_abgaenger_pg_test.go.
describe('SchuelerZusammenfuehrenDialog: der offene Datensatz', () => {
	it('nennt einen Abgänger', () => {
		const screen = render(SchuelerZusammenfuehrenDialog, {
			props: { open: true, leser: { ...PROFIL, ist_abgaenger: true }, onMerged: vi.fn() }
		});

		expect(screen.getByText('ehemalig')).toBeTruthy();
	});

	it('nennt niemanden Abgänger, der keiner ist', () => {
		const screen = oeffne();

		expect(screen.queryByText('ehemalig')).toBeNull();
	});
});

// Die Richtung ist der unumkehrbare Teil: Die Quelle wird gelöscht. Vertauscht, ginge der Datensatz
// verloren, den die Oberfläche als bleibend genannt hat.
describe('SchuelerZusammenfuehrenDialog: welcher Datensatz bleibt', () => {
	/** @param {string} [wahl] Beschriftung des Knopfs „Welcher Datensatz bleibt?", sonst die Vorgabe */
	async function fuehreZusammen(wahl) {
		const onMerged = vi.fn();
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ (antwort([KANDIDAT('k2', 'Neu')])));
		vi.mocked(apiClient.post).mockReset();
		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => ({
					vorname: 'Lena',
					nachname: 'Neu',
					klasse: '07A',
					ziel_id: 'neue-akte'
				})
			})
		);
		const screen = render(SchuelerZusammenfuehrenDialog, {
			props: { open: true, leser: PROFIL, onMerged }
		});
		await tippe(screen, 'Neu');
		await stillhalten();
		await fireEvent.click(screen.getByRole('button', { name: /Neu/ }));
		if (wahl) await fireEvent.click(screen.getByRole('radio', { name: wahl }));
		await fireEvent.click(screen.getByRole('button', { name: 'Zusammenführen' }));
		await stillhalten();
		return onMerged;
	}

	it('schickt den offenen Datensatz als Ziel, wenn er bleibt', async () => {
		const onMerged = await fuehreZusammen();
		expect(apiClient.post).toHaveBeenCalledWith('/api/schueler/quelle/zusammenfuehren', {
			quelle_id: 'k2'
		});
		expect(onMerged).toHaveBeenCalledWith('neue-akte', 'quelle');
	});

	it('schickt den anderen Datensatz als Ziel, wenn der bleibt', async () => {
		await fuehreZusammen('Lena Neu, Ausweis S-k2');
		expect(apiClient.post).toHaveBeenCalledWith('/api/schueler/k2/zusammenfuehren', {
			quelle_id: 'quelle'
		});
	});
});

describe('SchuelerZusammenfuehrenDialog: Kandidatensuche', () => {
	// Wer weitertippt, sucht einen anderen; „Zusammenführen“ nähme sonst weiter den ersten.
	it('nimmt die Wahl beim Weitertippen zurück und zeigt die neuen Treffer', async () => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(/** @type {any} */ (antwort([KANDIDAT('k2', 'Neu')])))
			.mockResolvedValueOnce(/** @type {any} */ (antwort([KANDIDAT('k3', 'Schulz')])));
		const screen = oeffne();
		await tippe(screen, 'Neu');
		await stillhalten();
		await fireEvent.click(screen.getByRole('button', { name: /Neu/ }));
		expect(screen.getByText('Welcher Datensatz bleibt?')).toBeTruthy();

		await tippe(screen, 'Schulz');
		await stillhalten();
		expect(screen.queryByText('Welcher Datensatz bleibt?')).toBeNull();
		expect(screen.getByRole('button', { name: /Schulz/ })).toBeTruthy();
	});

	it('lässt eine späte Antwort auf die ältere Eingabe die Liste nicht mehr überschreiben', async () => {
		const langsam = offen();
		const schnell = offen();
		vi.mocked(apiFetch)
			.mockReturnValueOnce(/** @type {any} */ (langsam.promise))
			.mockReturnValueOnce(/** @type {any} */ (schnell.promise));
		const screen = oeffne();

		await tippe(screen, 'Al');
		await tippe(screen, 'Alt123');
		expect(apiFetch).toHaveBeenCalledTimes(2);
		expect(vi.mocked(apiFetch).mock.calls[1][0]).toContain('q=Alt123');

		schnell.einloesen(antwort([KANDIDAT('k2', 'Richtig')]));
		await stillhalten();
		expect(screen.getByText(/Richtig/)).toBeTruthy();

		// Die Antwort auf „Al“ trudelt danach ein — sie gehört zu einer Eingabe, die es
		// nicht mehr gibt, und darf die Liste nicht auf den falschen Kandidaten drehen.
		langsam.einloesen(antwort([KANDIDAT('k1', 'Falsch')]));
		await stillhalten();
		expect(screen.getByText(/Richtig/)).toBeTruthy();
		expect(screen.queryByText(/Falsch/)).toBeNull();
	});

	it('sagt „Kein anderer Datensatz gefunden“ erst, wenn der Server geantwortet hat', async () => {
		const spaet = offen();
		vi.mocked(apiFetch).mockReturnValueOnce(/** @type {any} */ (spaet.promise));
		const screen = oeffne();

		await tippe(screen, 'Al');
		expect(screen.queryByText('Kein anderer Datensatz gefunden')).toBeNull();
		spaet.einloesen(antwort([]));
		await stillhalten();
		expect(screen.getByText('Kein anderer Datensatz gefunden')).toBeTruthy();
	});

	it('zeigt einen Serverfehler als Fehler — nicht als „Kein anderer Datensatz gefunden“', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 500 }));
		const screen = oeffne();

		await tippe(screen, 'Al');
		await stillhalten();

		expect(screen.getByText('Fehler 500')).toBeTruthy();
		expect(screen.queryByText('Kein anderer Datensatz gefunden')).toBeNull();
	});

	it('fängt einen Netzwerkfehler in der Suche ab und sagt es', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('Netz weg'));
		const screen = oeffne();

		await tippe(screen, 'Al');
		await stillhalten();

		expect(screen.getByText(/Netzwerkfehler/)).toBeTruthy();
		expect(screen.queryByText('Kein anderer Datensatz gefunden')).toBeNull();
	});

	it('lässt eine Antwort, die nach dem Schließen eintrifft, nicht im neu geöffneten Dialog landen', async () => {
		const spaet = offen();
		vi.mocked(apiFetch).mockReturnValueOnce(/** @type {any} */ (spaet.promise));
		const screen = oeffne();

		await tippe(screen, 'Al');
		expect(apiFetch).toHaveBeenCalledTimes(1);

		// Zu, wieder auf — an der Theke ist das der nächste Schüler.
		await screen.rerender({ open: false, leser: PROFIL, onMerged: vi.fn() });
		await screen.rerender({ open: true, leser: PROFIL, onMerged: vi.fn() });
		spaet.einloesen(antwort([KANDIDAT('k1', 'Vorig')]));
		await stillhalten();

		expect(screen.queryByText(/Vorig/)).toBeNull();
		expect(
			/** @type {HTMLInputElement} */ (screen.getByLabelText('Anderen Datensatz suchen')).value
		).toBe('');
	});

	it('lässt einen beim Schließen laufenden Entprell-Timer keine Suche mehr auslösen', async () => {
		const screen = oeffne();
		await fireEvent.input(screen.getByLabelText('Anderen Datensatz suchen'), {
			target: { value: 'Al' }
		});
		await screen.rerender({ open: false, leser: PROFIL, onMerged: vi.fn() });
		await vi.advanceTimersByTimeAsync(300);
		expect(apiFetch).not.toHaveBeenCalled();
	});
});
