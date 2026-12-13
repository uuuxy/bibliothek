import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import NameZurAkte from './NameZurAkte.svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';

const props = {
	id: 's1',
	name: 'Mira Muster',
	etikett: 'Akte von Mira Muster öffnen',
	rolle: 'text-body-large-emphasized',
	reiter: /** @type {'gebuehren'} */ ('gebuehren')
};

afterEach(() => {
	authStore.currentUser = null;
	vi.restoreAllMocks();
});

describe('NameZurAkte', () => {
	it('öffnet die Akte am genannten Reiter, wenn der Benutzer Leser ansehen darf', async () => {
		authStore.currentUser = {
			rolle: 'mitarbeiter',
			permissions: ['view_dunning', 'view_students']
		};
		const oeffne = vi.spyOn(uiStore, 'oeffneAkte').mockImplementation(() => {});
		const screen = render(NameZurAkte, props);

		await fireEvent.click(screen.getByRole('button', { name: 'Akte von Mira Muster öffnen' }));
		expect(oeffne).toHaveBeenCalledWith('s1', 'gebuehren');
	});

	// Der Link führte sonst auf die Leserdatei, und der Router schickte zurück auf die Startseite.
	it('zeigt den Namen als Text, wenn nur die Mahnliste offen ist', () => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['view_dunning'] };
		const screen = render(NameZurAkte, props);

		expect(screen.getByText('Mira Muster')).toBeTruthy();
		expect(screen.queryByRole('button')).toBeNull();
	});
});
