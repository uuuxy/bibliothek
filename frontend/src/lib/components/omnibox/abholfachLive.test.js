import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, cleanup } from '@testing-library/svelte';

vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));
const leitung = vi.hoisted(() => ({
	/** @type {() => string | undefined} */ offeneId: () => undefined,
	/** @type {() => unknown} */ ladeNeu: () => true
}));
vi.mock('../leserakte/leserakteLive.js', () => ({
	ladeAkteBeiAenderung: (
		/** @type {() => string | undefined} */ offeneId,
		/** @type {() => unknown} */ ladeNeu
	) => {
		Object.assign(leitung, { offeneId, ladeNeu });
		return () => {};
	}
}));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import OmniboxThekeHinweise from './OmniboxThekeHinweise.svelte';

// Löscht ein anderer Platz die Vormerkung, meldet der Server die Änderung an Idas Akte über die
// Live-Leitung (leserakteLive.js). Der Hinweis an der Theke fragt dann die Warteliste und nennt
// nur noch, was laut ihr bereitliegt.
const IDA = { id: 'l-1', vorname: 'Ida', nachname: 'Berg', art: 'schueler' };

// Der Hinweis steht nur mit einem Leser an der Theke da; erst abbauen, dann den Leser nehmen.
afterEach(() => {
	cleanup();
	omniboxStore.stoppeZeitgeber();
	omniboxStore.aktiverLeser = null;
	authStore.currentUser = null;
});

/** Ida an der Theke, für sie liegen „Momo“ und „Krabat“ im Abholfach. @param {string[]} rechte */
async function idaAnDerTheke(rechte) {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte });
	const fach = [{ titel: 'Momo' }, { titel: 'Krabat' }];
	vi.mocked(apiClient.post).mockResolvedValue(
		serverAntwort(200, { type: 'student', student: IDA, abholbereit: fach })
	);
	omniboxStore.eingabe = 'A-1';
	await omniboxStore.fuehreAktionAus(null, vi.fn());
	render(OmniboxThekeHinweise);
}

describe('Abholfach-Hinweis: Änderungen von anderen Plätzen', () => {
	it('nimmt heraus, was laut Warteliste nicht mehr bereitliegt', async () => {
		await idaAnDerTheke(['manage_vormerkungen']);
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(200, [{ titel: 'Krabat', status: 'abholbereit' }])
		);

		expect(leitung.offeneId()).toBe(IDA.id);
		expect(await leitung.ladeNeu()).toBe(true);

		expect(apiFetch).toHaveBeenCalledWith('/api/vormerkungen?schueler_id=l-1');
		expect(omniboxStore.abholbereit).toEqual([{ titel: 'Krabat' }]);
	});

	it('lässt den Hinweis stehen, wenn die Warteliste nicht kam, und holt sie nach', async () => {
		await idaAnDerTheke(['manage_vormerkungen']);
		vi.mocked(apiFetch).mockResolvedValue(serverAntwort(500, { error: 'kaputt' }));

		expect(await leitung.ladeNeu()).toBe(false);
		expect(omniboxStore.abholbereit.map((v) => v.titel)).toEqual(['Momo', 'Krabat']);
	});

	it('fragt ohne das Recht auf die Warteliste nicht', async () => {
		await idaAnDerTheke(['view_students']);
		vi.mocked(apiFetch).mockClear();

		expect(await leitung.ladeNeu()).toBe(true);
		expect(apiFetch).not.toHaveBeenCalled();
		expect(omniboxStore.abholbereit).toHaveLength(2);
	});
});
