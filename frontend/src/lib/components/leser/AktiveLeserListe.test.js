import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import AktiveLeserListe from './AktiveLeserListe.svelte';

// Markiert ist nur, was dasteht (docs/sweeps.md, „Unsichtbar markiert“): Ein Leser, der beim
// Nachladen wegfiel, macht das Kopfkästchen nicht halb voll.
describe('Kopfkästchen der Leserdatei', () => {
	const MIA = { id: 'l1', vorname: 'Mia', nachname: 'Muster', art: 'schueler', klasse: '7a' };
	/** @param {string[]} markiert */
	const kopf = (markiert) => {
		const screen = render(AktiveLeserListe, {
			leserListe: [MIA],
			laedt: false,
			onSelectStudent: vi.fn(),
			auswahl: new Set(markiert),
			onToggle: vi.fn(),
			onToggleAlle: vi.fn()
		});
		return /** @type {HTMLInputElement} */ (screen.container.querySelector('[data-auswahl-alle]'));
	};

	it('ist leer, wenn nur ein Leser markiert ist, der nicht mehr dasteht', () => {
		const k = kopf(['weg']);
		expect([k.checked, k.indeterminate]).toEqual([false, false]);
	});

	it('ist voll, wenn alle angezeigten markiert sind, auch neben einem, der wegfiel', () => {
		const k = kopf(['l1', 'weg']);
		expect([k.checked, k.indeterminate]).toEqual([true, false]);
	});
});
