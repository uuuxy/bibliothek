import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', () => ({ apiGet: vi.fn(async () => []) }));

import { tippe } from '../../utils/scanTippen.js';
import EtikettFachBereich from './EtikettFachBereich.svelte';

// Nach einem Bereich steht der Fokus in „Letzte Nummer“. Wer dort für den nächsten weiterscannt, hatte
// „B-98002B-98003“ im Feld, und der Server lehnte sie ab.
describe('Nummernbereich: Scan', () => {
	it.each(['Erste Nummer', 'Letzte Nummer'])('%s: der nächste Scan ersetzt den vorigen', (name) => {
		const feld = /** @type {HTMLInputElement} */ (render(EtikettFachBereich).getByLabelText(name));
		tippe(feld, 'B-98002');
		tippe(feld, 'B-98003');
		expect(feld.value).toBe('B-98003');
	});
});
