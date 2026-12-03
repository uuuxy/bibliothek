import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import LmfPlanVorrat from './LmfPlanVorrat.svelte';

// „Noch nicht im Plan" (06.09.2026): Offen steht nur, was ohne Regel fehlt — die neue
// Klasse nach dem LUSD-Import. Was Regel oder gespeicherter Plan bewusst auslassen (die
// Oberstufe), liegt eingeklappt hinter „11 Klassen bleiben draußen". Sonst böte die Seite
// jedes Jahr elf Chips an, die niemand will, und die eine echte Lücke ginge unter.
const KEIN_MARKER = { ohneSchueler: () => false };

describe('LmfPlanVorrat', () => {
	it('zeigt Klassen ohne Regel offen und die bewusst ausgelassenen eingeklappt', async () => {
		const hinein = vi.fn();
		const r = render(LmfPlanVorrat, {
			klassen: ['06F4', '12T1', '12T2', '13T1'],
			draussen: (k) => /^1[23]/.test(k),
			marker: KEIN_MARKER,
			onhinein: hinein,
			oberstufe: false,
			onoberstufe: vi.fn()
		});
		expect(r.getByRole('button', { name: '06F4 einplanen' })).toBeTruthy();
		expect(r.queryByRole('button', { name: '12T1 einplanen' })).toBeNull();

		const knopf = r.getByRole('button', { name: '3 Klassen bleiben draußen' });
		expect(knopf.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(knopf);
		await fireEvent.click(r.getByRole('button', { name: '12T1 einplanen' }));
		expect(hinein).toHaveBeenCalledWith('12T1');
	});

	// Der Knopf nennt den Bereich, den er aufklappt, über dessen Kennung. Beide stehen an zwei
	// Stellen der Datei; der Test hält sie als Paar, damit keine der beiden allein umbenannt wird.
	it('nennt am Knopf die Kennung des Bereichs, den er aufklappt', async () => {
		const r = render(LmfPlanVorrat, {
			klassen: ['12T1'],
			draussen: () => true,
			marker: KEIN_MARKER,
			onhinein: vi.fn(),
			oberstufe: false,
			onoberstufe: vi.fn()
		});
		const knopf = r.getByRole('button', { name: 'Eine Klasse bleibt draußen' });
		await fireEvent.click(knopf);
		expect(knopf.getAttribute('aria-expanded')).toBe('true');
		const bereich = r.getByTestId('lmf-vorrat-draussen');
		expect(bereich.id).not.toBe('');
		expect(knopf.getAttribute('aria-controls')).toBe(bereich.id);
	});

	it('nimmt eine getippte Klasse über das Dialogfenster auf — Enter bestätigt', async () => {
		const hinein = vi.fn();
		const r = render(LmfPlanVorrat, {
			klassen: [],
			draussen: () => false,
			marker: KEIN_MARKER,
			onhinein: hinein,
			oberstufe: false,
			onoberstufe: vi.fn()
		});
		// Ohne fehlende Klasse: kein „Noch nicht im Plan", nur der Eintragen-Chip.
		expect(r.queryByText('Noch nicht im Plan:')).toBeNull();
		await fireEvent.click(r.getByRole('button', { name: 'Andere Klasse eintragen' }));
		const feld = r.getByLabelText('Klasse*');
		// Leer abgeschickt nennt das Feld den Grund, eingetragen wird nichts.
		await fireEvent.submit(/** @type {HTMLElement} */ (feld.closest('form')));
		expect(r.getByText('Bitte die Klasse eintragen')).toBeTruthy();
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		expect(hinein).not.toHaveBeenCalled();
		await fireEvent.input(feld, { target: { value: ' 07G1 ' } });
		await fireEvent.submit(/** @type {HTMLElement} */ (feld.closest('form')));
		expect(hinein).toHaveBeenCalledWith('07G1');
		expect(r.queryByRole('dialog')).toBeNull();
	});

	// Beim Büchertausch bleibt die Oberstufe nach der Regel draußen. An manchen Schulen gehört sie
	// dazu; dann holt ein Klick alle ihre Klassen, statt einen je Klasse.
	it('holt mit „Oberstufe einplanen“ die Oberstufe in den Plan', async () => {
		const oberstufe = vi.fn();
		const r = render(LmfPlanVorrat, {
			klassen: ['12T1', '13T1'],
			draussen: () => true,
			marker: KEIN_MARKER,
			onhinein: vi.fn(),
			oberstufe: true,
			onoberstufe: oberstufe
		});
		await fireEvent.click(r.getByRole('button', { name: 'Oberstufe einplanen' }));
		expect(oberstufe).toHaveBeenCalledOnce();
	});

	it('bietet „Oberstufe einplanen“ nur an, wenn Klassen der Oberstufe draußen stehen', () => {
		const r = render(LmfPlanVorrat, {
			klassen: ['12T1'],
			draussen: () => true,
			marker: KEIN_MARKER,
			onhinein: vi.fn(),
			oberstufe: false,
			onoberstufe: vi.fn()
		});
		expect(r.getByRole('button', { name: 'Eine Klasse bleibt draußen' })).toBeTruthy();
		expect(r.queryByRole('button', { name: 'Oberstufe einplanen' })).toBeNull();
	});
});
