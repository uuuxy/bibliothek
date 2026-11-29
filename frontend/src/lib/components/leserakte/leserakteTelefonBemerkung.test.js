import { describe, it, expect, vi } from 'vitest';
import { render } from '@testing-library/svelte';
import LeserakteStammdaten from './LeserakteStammdaten.svelte';

// Was die Maske annimmt, zeigt die Akte auch: Ein Feld, das man füllen, aber nicht lesen kann, ist
// schlechter als eines, das leer dasteht.
describe('Telefon und Bemerkung in der Akte', () => {
	/** @param {Record<string, unknown>} angaben */
	function text(angaben) {
		const { container } = render(LeserakteStammdaten, {
			leser: {
				id: 'l1',
				vorname: 'Katrin',
				nachname: 'Wendlandt',
				art: 'schueler',
				barcode_id: 'S-0007',
				klasse: '07A',
				geburtsdatum: null,
				lusd_id: null,
				strasse: '',
				eltern_email: '',
				...angaben
			},
			onEdit: vi.fn()
		});
		return (container.textContent ?? '').replace(/\s+/g, ' ');
	}

	it('zeigt beide, wenn sie gefüllt sind', () => {
		const akte = text({ telefon: '06000 1234; 0170 999', bemerkung: 'Laptop ausgeliehen' });
		expect(akte).toContain('Telefon 06000 1234; 0170 999');
		expect(akte).toContain('Bemerkung Laptop ausgeliehen');
	});

	it('sagt, wenn nichts hinterlegt ist', () => {
		const akte = text({ telefon: '', bemerkung: '' });
		expect(akte).toContain('Kein Telefon hinterlegt');
		expect(akte).toContain('Keine Bemerkung hinterlegt');
	});
});
