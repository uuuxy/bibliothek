import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../apiFetch.js', () => ({ apiFetch: vi.fn() }));

import { apiFetch } from '../apiFetch.js';
import { darfStillNeuLaden, leseSperrzustand } from './sperreAmServer.js';

const antwort = (/** @type {number} */ status, /** @type {any} */ rumpf) =>
	/** @type {any} */ ({ ok: status < 300, status, json: async () => rumpf });

// Der Sperrbildschirm nennt den Grund, den der Server für die Sperre angibt (internal/auth/anmelden.go,
// AngemeldetesKonto): Wer zehn Stunden nach der Passworteingabe gerade gearbeitet hat, liest
// nicht „wegen Inaktivität".
describe('leseSperrzustand', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('nennt die Höchstdauer, wenn der Server sie als Grund angibt', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(
			antwort(423, { error: 'Seit …', email: 'a@schule.example', grund: 'hoechstdauer' })
		);
		expect(await leseSperrzustand()).toEqual({ zustand: 'gesperrt', grund: 'hoechstdauer' });
	});

	it('nennt die Inaktivität, wenn der Server sie angibt', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(423, { grund: 'inaktivitaet' }));
		expect(await leseSperrzustand()).toEqual({ zustand: 'gesperrt', grund: 'inaktivitaet' });
	});

	it('nimmt ohne lesbaren Grund die Inaktivität an und bleibt gesperrt', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(
			/** @type {any} */ ({
				ok: false,
				status: 423,
				json: async () => {
					throw new SyntaxError('kein JSON');
				}
			})
		);
		expect(await leseSperrzustand()).toEqual({ zustand: 'gesperrt', grund: 'inaktivitaet' });
	});
});

// Nach einem Update lädt ein Fenster die neue Fassung von selbst nur dort, wo niemand arbeitet
// (programmstand.versucheStill). Hinter einer Sperre, die nur das Fenster kennt, stünde es danach offen da.
describe('darfStillNeuLaden', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('ohne Anmeldung ja, ohne den Server zu fragen', async () => {
		expect(
			await darfStillNeuLaden(
				() => false,
				() => false
			)
		).toBe(true);
		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('angemeldet und offen nein: Dort kann jemand arbeiten', async () => {
		expect(
			await darfStillNeuLaden(
				() => false,
				() => true
			)
		).toBe(false);
		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('hinter der Sperre ja, wenn auch der Server sie führt oder die Anmeldung beendet hat', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(423, { grund: 'inaktivitaet' }));
		expect(
			await darfStillNeuLaden(
				() => true,
				() => true
			)
		).toBe(true);
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(401, {}));
		expect(
			await darfStillNeuLaden(
				() => true,
				() => true
			)
		).toBe(true);
	});

	it('hinter einer Sperre, die der Server nicht kennt, nein: Neu geladen stünde das Fenster offen da', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(200, { email: 'a@schule.example' }));
		expect(
			await darfStillNeuLaden(
				() => true,
				() => true
			)
		).toBe(false);
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		expect(
			await darfStillNeuLaden(
				() => true,
				() => true
			)
		).toBe(false);
	});

	it('nein, wenn während der Frage aufgeschlossen wurde', async () => {
		let gesperrt = true;
		vi.mocked(apiFetch).mockImplementationOnce(async () => {
			gesperrt = false;
			return antwort(423, { grund: 'inaktivitaet' });
		});
		expect(
			await darfStillNeuLaden(
				() => gesperrt,
				() => true
			)
		).toBe(false);
	});
});
