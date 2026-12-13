import { describe, it, expect, afterEach } from 'vitest';
import { render, cleanup, screen } from '@testing-library/svelte';
import ScanRueckmeldung from './ScanRueckmeldung.svelte';

afterEach(cleanup);

// Der Fokus bleibt im Scanfeld: Ohne Rolle erführe ein Bildschirmleser vom Ergebnis nichts. Das Gate
// frontend-hygiene-fehlerzeile-rolle sieht die Farbe hier nicht, sie kommt aus einer Konstanten.
describe('ScanRueckmeldung wird vorgelesen', () => {
	it('ein abgelehnter Scan sofort', () => {
		render(ScanRueckmeldung, {
			scan: { success: false, warnings: [], title: 'Barcode unbekannt', barcode: 'B-40025' }
		});
		expect(screen.getByRole('alert').textContent).toContain('Barcode unbekannt');
	});

	it('ein gebuchter Scan, auch mit Hinweis, sobald Ruhe ist', () => {
		render(ScanRueckmeldung, {
			scan: {
				success: true,
				warnings: ['Steht in einer anderen Signatur'],
				title: 'Sternenfahrt',
				barcode: 'B-40025'
			}
		});
		expect(screen.getByRole('status').textContent).toContain('Steht in einer anderen Signatur');
	});
});
