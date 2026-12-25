import { describe, it, expect, vi, afterEach } from 'vitest';
import { render } from '@testing-library/svelte';
import Monitor from './Monitor.svelte';
import { NACHLADEN_MS } from './monitorTakt.svelte.js';
import { schule } from '../stores/schule.svelte.js';

describe('Monitor: Name der Schule', () => {
	afterEach(() => {
		vi.useRealTimers();
		vi.unstubAllGlobals();
		schule.name = '';
	});

	// Der Bildschirm im Flur läuft wochenlang, ohne dass jemand ihn neu lädt.
	it('steht unten und kommt mit jedem Nachladen neu', async () => {
		vi.useFakeTimers();
		let name = 'Testschule';
		const folien = { buch_des_monats: null, neu_eingetroffen: [], beliebt: [] };
		vi.stubGlobal('fetch', async (/** @type {string} */ url) => ({
			ok: true,
			headers: new Headers(),
			json: async () =>
				url === '/api/public/schule' ? { name, strasse: '', plz: '', ort: '' } : folien
		}));
		const { container } = render(Monitor);
		await vi.advanceTimersByTimeAsync(0);
		expect(container.textContent).toContain('Testschule');

		name = 'Neue Schule';
		await vi.advanceTimersByTimeAsync(NACHLADEN_MS);
		expect(container.textContent).toContain('Neue Schule');
	});
});
