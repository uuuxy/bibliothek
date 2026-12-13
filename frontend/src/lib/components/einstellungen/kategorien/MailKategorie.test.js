import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import MailKategorie from './MailKategorie.svelte';
import { authStore } from '../../../stores/authStore.svelte.js';

/** Was beim Öffnen vom Server geholt wird. @type {string[]} */
const geholt = [];
vi.mock('../../../apiFetch.js', async (importOriginal) => {
	const hole = async (/** @type {string} */ pfad) => {
		geholt.push(pfad);
		return /** @type {any} */ ({
			ok: true,
			json: async () => (pfad === '/api/mail-templates' ? [] : {})
		});
	};
	return {
		.../** @type {any} */ (await importOriginal()),
		apiFetch: hole,
		apiGet: async (/** @type {string} */ pfad) => (await hole(pfad)).json(),
		apiClient: { get: hole }
	};
});

const vorher = authStore.currentUser;
afterEach(() => {
	authStore.currentUser = vorher;
	geholt.length = 0;
});

// Postausgang und Webmail verlangt der Server mit manage_settings, die Vorlagen mit
// edit_mail_templates. Ein Teil ohne sein Recht holte beim Öffnen eine Ablehnung.
describe('MailKategorie nach Rechten', () => {
	it.each([
		['manage_settings', ['Postausgang (SMTP)'], false],
		['edit_mail_templates', ['Mail-Vorlagen'], true]
	])('zeigt mit %s nur: %j', async (recht, erwartet, vorlagen) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: [recht] });
		const screen = render(MailKategorie);

		const teile = ['Postausgang (SMTP)', 'Mail-Vorlagen'];
		await vi.waitFor(() =>
			expect(teile.filter((name) => screen.queryByRole('heading', { name }))).toEqual(erwartet)
		);
		expect(geholt).not.toEqual([]);
		expect(geholt.every((pfad) => pfad.startsWith('/api/mail-templates') === vorlagen)).toBe(true);
	});
});
