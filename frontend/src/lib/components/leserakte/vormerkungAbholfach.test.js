import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';

vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	loeschenBestaetigen: vi.fn(async () => true)
}));
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../utils/audio.js', () => ({ spieleErfolgston: vi.fn(), spieleFehlerton: vi.fn() }));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import LeserVormerkungenKarte from './LeserVormerkungenKarte.svelte';

// Über der Leserakte steht an der Theke „liegt im Abholfach bereit, bitte direkt mitgeben“.
// Löscht man die Vormerkung in der Akte, hat der Server das Exemplar freigegeben oder dem
// Nächsten ins Fach gelegt; der Hinweis darf das Buch dann nicht mehr nennen.
const IDA = { id: 'l-1', vorname: 'Ida', nachname: 'Berg', art: 'schueler' };

afterEach(() => {
	omniboxStore.stoppeZeitgeber();
	omniboxStore.aktiverLeser = null;
});

// Ida wird gescannt; für sie liegt „Momo“ im Abholfach.
async function idaAnDerTheke() {
	const antwort = { type: 'student', student: IDA, abholbereit: [{ titel: 'Momo' }] };
	vi.mocked(apiClient.post).mockResolvedValue(serverAntwort(200, antwort));
	omniboxStore.eingabe = 'A-1';
	await omniboxStore.fuehreAktionAus(null, vi.fn());
	expect(omniboxStore.abholbereit).toEqual([{ titel: 'Momo' }]);
}

/** @param {string} schuelerId wem die abholbereite Vormerkung gehört */
async function loescheAbholbereite(schuelerId) {
	vi.mocked(apiFetch).mockResolvedValue(serverAntwort(200, {}));
	render(LeserVormerkungenKarte, {
		vormerkungen: [
			{
				id: 'v1',
				titel: 'Momo',
				status: 'abholbereit',
				schueler_id: schuelerId,
				erstellt_am: '2026-10-01'
			}
		]
	});
	await fireEvent.click(screen.getByRole('button', { name: 'Vormerkung löschen' }));
	await waitFor(() =>
		expect(screen.queryByRole('button', { name: 'Vormerkung löschen' })).toBeNull()
	);
}

describe('Vormerkung löschen: der Hinweis zum Abholfach an der Theke', () => {
	it('nennt das Buch nicht mehr, wenn die Vormerkung dem Leser an der Theke gehört', async () => {
		await idaAnDerTheke();
		await loescheAbholbereite(IDA.id);
		expect(omniboxStore.abholbereit).toEqual([]);
	});

	it('bleibt stehen, wenn die Vormerkung einem anderen Leser gehört', async () => {
		await idaAnDerTheke();
		await loescheAbholbereite('l-2');
		expect(omniboxStore.abholbereit).toEqual([{ titel: 'Momo' }]);
	});
});
