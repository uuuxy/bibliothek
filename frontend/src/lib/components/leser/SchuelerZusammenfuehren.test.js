import { describe, it, expect, afterEach } from 'vitest';
import { render, screen } from '@testing-library/svelte';

import SchuelerZusammenfuehren from './SchuelerZusammenfuehren.svelte';
import { authStore } from '../../stores/authStore.svelte.js';

// Hat eine der beiden Personen einen Zugang zu „Mein Portal“, verlangt der Server zum
// Zusammenführen zusätzlich manage_users (internal/api/leser/leser_zusammenfuehren.go). Die Akte
// sperrt den Knopf vorher und sagt warum, wie beim Löschen und beim Markieren als ehemalig.
const knopf = () =>
	/** @type {HTMLButtonElement} */ (
		screen.getByRole('button', { name: 'Mit anderem Datensatz zusammenführen' })
	);
const GRUND = /zusammenführen kann sie nur, wer „Benutzer & Rechte verwalten“ darf/;

/** @param {boolean} hatZugang @param {string[]} rechte */
function zeige(hatZugang, rechte) {
	authStore.currentUser = { rolle: 'leitung', permissions: rechte };
	const leser = {
		id: 'k1',
		vorname: 'Kora',
		nachname: 'Kern',
		art: 'lehrkraft',
		hat_zugang: hatZugang
	};
	render(SchuelerZusammenfuehren, { props: { leser, onMerged: () => {} } });
}

describe('SchuelerZusammenfuehren', () => {
	afterEach(() => {
		authStore.currentUser = null;
	});

	it('sperrt bei einem Zugang ohne manage_users und nennt den Grund', () => {
		zeige(true, ['merge_students']);
		expect(knopf().disabled).toBe(true);
		expect(screen.getByText(GRUND)).toBeTruthy();
	});

	it('lässt mit manage_users zusammenführen', () => {
		zeige(true, ['merge_students', 'manage_users']);
		expect(knopf().disabled).toBe(false);
		expect(screen.queryByText(GRUND)).toBeNull();
	});

	it('lässt ohne Zugang zusammenführen', () => {
		zeige(false, ['merge_students']);
		expect(knopf().disabled).toBe(false);
	});
});
