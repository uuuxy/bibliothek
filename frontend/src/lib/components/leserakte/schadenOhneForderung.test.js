import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import SchadenMeldenDialog from './SchadenMeldenDialog.svelte';

// Ein Kollege bekommt keine Forderung (entschieden am 16.09.2026). Entschieden wird das am
// Server (internal/repository/schaden_melden.go); der Dialog darf dann aber auch nicht nach einem
// Betrag fragen, den niemand fordern wird — sonst tippt die Bibliothekskraft eine Zahl ein,
// die spurlos verschwindet, und wartet danach auf einen Bescheid, der nie kommt.
describe('Verlust oder Schaden melden', () => {
	const buch = { id: 'e1', ausleihe_id: 'a1', titel: 'Momo', barcode_id: 'B-1' };

	it('fragt bei einem Kollegen nicht nach einem Ersatzbetrag', () => {
		const screen = render(SchadenMeldenDialog, {
			ausleihe: { ...buch, ohneForderung: true },
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');

		expect(screen.queryByLabelText(/Ersatzbetrag/)).toBeNull();
		expect(text).toContain('Eine Forderung entsteht nicht');
		expect(text, 'der Bestand wird trotzdem geführt').toContain('ausgesondert');
	});

	it('schickt bei einem Kollegen den Betrag 0', async () => {
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, {
			ausleihe: { ...buch, ohneForderung: true },
			onCancel: vi.fn(),
			onSubmit
		});
		await fireEvent.click(screen.getByText('Melden'));

		expect(onSubmit).toHaveBeenCalledWith('Verloren', 0, 'nicht_zurueckgegeben');
	});

	it('fragt bei einem Schüler weiter nach dem Ersatzbetrag', () => {
		const screen = render(SchadenMeldenDialog, {
			ausleihe: buch,
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});

		expect(screen.getByLabelText(/Ersatzbetrag/)).not.toBeNull();
		expect(screen.container.textContent ?? '').toContain('Forderung angelegt');
	});
});

// Ein Gerät bleibt in der Geräteverwaltung, verloren als verloren, beschädigt als defekt; die
// Forderung entsteht wie beim Buch. Ein Ersatzwert-Vorschlag kommt nicht, weil keine Regel einen
// für Geräte nennt.
describe('Verlust oder Schaden melden: Gerät', () => {
	const geraet = {
		id: 'g1',
		ausleihe_id: 'a2',
		titel: 'iPad 9',
		barcode_id: 'G-1',
		ist_geraet: true
	};

	it('nennt das Gerät und seinen Zustand danach und fragt keinen Vorschlag ab', async () => {
		const onSubmit = vi.fn();
		const screen = render(SchadenMeldenDialog, { ausleihe: geraet, onCancel: vi.fn(), onSubmit });
		const text = () => (screen.container.textContent ?? '').replace(/\s+/g, ' ');

		expect(text()).toContain('Gerät G-1');
		expect(text()).toContain('steht danach als verloren in der Geräteverwaltung');
		// Ohne Vorschlag steht 0 € im Feld, und 0 € heißt keine Forderung; mit Betrag entsteht eine.
		expect(text()).toContain('Mit 0 € entsteht keine Forderung');
		await fireEvent.input(screen.getByLabelText(/Ersatzbetrag/), { target: { value: '3' } });
		expect(text()).toContain('Die Forderung steht danach unter');
		await fireEvent.input(screen.getByLabelText(/Ersatzbetrag/), { target: { value: '0' } });
		expect(screen.getByText('Für Geräte gibt es keinen Vorschlag')).toBeTruthy();
		await fireEvent.click(screen.getByLabelText('Beschädigt zurückgegeben'));
		expect(text()).toContain('steht danach als defekt in der Geräteverwaltung');
		await fireEvent.click(screen.getByText('Melden'));
		expect(onSubmit).toHaveBeenCalledWith('Verloren', 0, 'beschaedigt');
	});

	it('legt beim Kollegen auch für ein Gerät keine Forderung an', () => {
		const screen = render(SchadenMeldenDialog, {
			ausleihe: { ...geraet, ohneForderung: true },
			onCancel: vi.fn(),
			onSubmit: vi.fn()
		});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Eine Forderung entsteht nicht');
		expect(screen.queryByLabelText(/Ersatzbetrag/)).toBeNull();
	});
});
