import { afterEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';
import JahresstatistikKnopf from './JahresstatistikKnopf.svelte';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';

afterEach(() => vi.restoreAllMocks());

/** @param {string} jahr */
async function waehle(jahr) {
	const screen = render(JahresstatistikKnopf);
	await fireEvent.click(screen.getByRole('button', { name: 'Jahresstatistik drucken' }));
	const jahre = screen.getAllByRole('menuitem').map((e) => e.textContent?.trim());
	await fireEvent.click(screen.getByRole('menuitem', { name: jahr }));
	return jahre;
}

describe('JahresstatistikKnopf', () => {
	const laufendes = new Date().getFullYear();

	it('bietet das laufende Jahr und die vier davor an und öffnet das gewählte im neuen Tab', async () => {
		const oeffne = vi.spyOn(window, 'open').mockReturnValue(/** @type {any} */ ({}));
		const jahre = await waehle(String(laufendes - 1));
		expect(jahre).toEqual([0, 1, 2, 3, 4].map((i) => String(laufendes - i)));
		expect(oeffne.mock.calls).toEqual([
			[`/api/print/jahresstatistik?jahr=${laufendes - 1}`, '_blank']
		]);
	});

	it('sagt, wenn der Browser den Tab blockiert', async () => {
		vi.spyOn(window, 'open').mockReturnValue(null);
		const melde = vi.spyOn(snackbars, 'addToast');
		await waehle(String(laufendes));
		expect(melde).toHaveBeenCalledWith(PDF_BLOCKIERT, 'warning');
	});
});
