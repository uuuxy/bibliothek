import 'fake-indexeddb/auto';
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

const netz = vi.hoisted(() => ({ offline: false, beiRueckkehr: vi.fn() }));
vi.mock('./netzLage.svelte.js', () => ({ netzLage: netz }));
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../utils/audio.js', () => ({
	spieleErfolgston: vi.fn(),
	spieleFehlerton: vi.fn()
}));

import { apiClient } from '../apiFetch.js';
import { melde } from '../../inventur/lib/store.svelte.js';
import {
	dequeueOfflineAction,
	enqueueOfflineAction,
	ladeWarteschlange
} from './offlineWarteschlange.js';
import { offlineSync } from './offlineSync.svelte.js';
import { serverAntwort } from '../serverAntwort.js';

// Alles zurückgegeben; das erste Buch jeder Portion gehört ins Abholfach, das sagt die Theke an.
/** @param {any} payload */
const allesZurueck = (payload) =>
	serverAntwort(200, {
		ergebnisse: payload.eintraege.map((/** @type {any} */ e, /** @type {number} */ i) => ({
			schluessel: e.schluessel,
			ergebnis: 'zurueckgegeben',
			...(i === 0 && { abholfach_fuer: 'Mia Muster' })
		}))
	});

// 30 Rückgaben warten, die erste Portion (25) ist unterwegs; dann ruhen die Abrufe der Anmeldung.
/** @param {() => void} waehrendDerPortion */
async function rundeMitPause(waehrendDerPortion) {
	for (const e of await ladeWarteschlange()) await dequeueOfflineAction(e.id);
	for (let i = 0; i < 30; i++) {
		await enqueueOfflineAction({
			id: crypto.randomUUID(),
			art: 'rueckgabe',
			barcode: `B-${i}`,
			leser_id: null,
			gescannt_am: i + 1
		});
	}
	/** @type {() => void} */
	let antworte = () => {};
	vi.mocked(melde).mockReset();
	vi.mocked(apiClient.post)
		.mockReset()
		.mockImplementationOnce(
			(_url, payload) => new Promise((fertig) => (antworte = () => fertig(allesZurueck(payload))))
		)
		.mockImplementation(async (_url, payload) => allesZurueck(payload));
	const ruhe = offlineSync.init();
	const runde = offlineSync.starteAbgleich();
	await vi.waitFor(() => expect(apiClient.post).toHaveBeenCalledOnce());
	ruhe();
	waehrendDerPortion();
	antworte();
	await runde;
}

describe('offlineSync: Abmelden mitten in einer Runde', () => {
	beforeEach(() => vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] }));
	afterEach(() => vi.useRealTimers());

	// Wer mitten im Nachbuchen abmeldet, beendet die Runde mit der Portion, die schon unterwegs ist
	// (leereBeimAbmelden). Die nächste ginge ohne Sitzung hinaus, und das Band nennte am
	// Anmeldebildschirm eine Ablehnung.
	it('schickt nach dem Abmelden keine weitere Portion', async () => {
		await rundeMitPause(() => offlineSync.beendeRunde());

		expect(apiClient.post, 'nach dem Abmelden ging eine Portion hinaus').toHaveBeenCalledOnce();
		expect(offlineSync.abgelehnt).toBeNull();
		expect(offlineSync.wartendeAnzahl, 'der Rest wartet auf die nächste Anmeldung').toBe(5);
		// Die Ansage nennte am Anmeldebildschirm, für wen das Buch ins Abholfach gehört.
		expect(melde, 'die Ansage kam nach dem Abmelden').not.toHaveBeenCalled();
	});

	// Die Sperre nach Inaktivität lässt die Abrufe ruhen, bevor sie die Runde abwartet
	// (leerlaufSperre): Endete die Runde damit, blieben Vorgänge hinter der Sperre liegen.
	it('die Sperre nach Inaktivität lässt die Runde zu Ende laufen', async () => {
		await rundeMitPause(() => {});

		expect(apiClient.post).toHaveBeenCalledTimes(2);
		expect(offlineSync.wartendeAnzahl, 'Vorgänge blieben hinter der Sperre liegen').toBe(0);
		expect(melde, 'je Portion eine Ansage').toHaveBeenCalledTimes(2);
	});
});
