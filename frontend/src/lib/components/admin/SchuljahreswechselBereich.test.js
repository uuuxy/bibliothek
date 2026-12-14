import { describe, it, expect, afterEach } from 'vitest';
import { render, cleanup } from '@testing-library/svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import SchuljahreswechselBereich from './SchuljahreswechselBereich.svelte';

const WERKZEUGE = ['LUSD-Import', 'Klassen von Hand hochzählen', 'Sommerferien'];

afterEach(() => {
	cleanup();
	authStore.currentUser = null;
});

describe('LUSD & Versetzung: Jedes Werkzeug folgt dem Recht seiner Route', () => {
	it.each([
		['import_students', ['LUSD-Import']],
		['promote_students', ['Klassen von Hand hochzählen']],
		['manage_school_settings', ['Sommerferien']],
		// Die Sommerferien gehören zu Schule und Ausleihregeln, nicht zur Technik.
		['manage_settings', []],
		// Endgültiges Löschen und Versetzen sind zwei Rechte; das eine öffnet das andere nicht.
		['manage_students_admin', []]
	])('%s', (recht, sichtbar) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'probe', permissions: [recht] });
		const screen = render(SchuljahreswechselBereich, { props: { daten: {} } });
		for (const titel of WERKZEUGE) {
			const ueberschrift = screen.queryByRole('heading', { name: titel });
			expect(ueberschrift !== null, titel).toBe(sichtbar.includes(titel));
		}
	});
});
