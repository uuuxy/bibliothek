import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import VorlagenGalerie from './VorlagenGalerie.svelte';
import { escapeIstBelegt } from '../components/ui/escapeSchliesst.js';

// Der Designer hat ungespeicherte Arbeit offen: Escape schließt nur die Galerie und führt nicht
// zugleich an die Theke (der Router fragt den Stapel, escapeSchliesst).
describe('VorlagenGalerie: Escape', () => {
	it('schließt die Galerie und gehört ihr, solange sie offen ist', async () => {
		const onVorlage = vi.fn();
		const s = render(VorlagenGalerie, { onVorlage });
		const knopf = s.getByRole('button', { name: /Vorlage wählen/ });
		expect(escapeIstBelegt()).toBe(false);

		await fireEvent.click(knopf);
		expect(s.getByRole('dialog', { name: 'Design-Vorlagen' })).toBeTruthy();
		expect(escapeIstBelegt()).toBe(true);

		expect(await fireEvent.keyDown(knopf, { key: 'Escape' }), 'verbraucht').toBe(false);
		expect(s.queryByRole('dialog')).toBeNull();
		expect(escapeIstBelegt()).toBe(false);
		expect(onVorlage).not.toHaveBeenCalled();
	});

	it('gibt die Taste nach der Wahl und nach einem Klick daneben frei', async () => {
		const onVorlage = vi.fn();
		const s = render(VorlagenGalerie, { onVorlage });
		const knopf = s.getByRole('button', { name: /Vorlage wählen/ });

		await fireEvent.click(knopf);
		await fireEvent.click(s.getByRole('dialog').querySelectorAll('button')[0]);
		expect(onVorlage).toHaveBeenCalledTimes(1);
		expect(escapeIstBelegt()).toBe(false);

		await fireEvent.click(knopf);
		await fireEvent.pointerDown(document.body);
		expect(s.queryByRole('dialog')).toBeNull();
		expect(escapeIstBelegt()).toBe(false);
	});
});

// Ohne Fokus im Fenster stünde er hinter ihm; beim Schließen geht er zurück an den Auslöser
// (fokusFalle.js, nimmFokus, wie ui/Seitenblatt).
describe('VorlagenGalerie: Fokus', () => {
	it('geht beim Öffnen auf die erste Vorlage und beim Schließen zurück', async () => {
		const s = render(VorlagenGalerie, { onVorlage: vi.fn() });
		const knopf = s.getByRole('button', { name: /Vorlage wählen/ });
		knopf.focus();
		await fireEvent.click(knopf);
		const fenster = s.getByRole('dialog', { name: 'Design-Vorlagen' });
		await vi.waitFor(() => expect(document.activeElement).toBe(fenster.querySelector('button')));

		await fireEvent.keyDown(/** @type {Element} */ (document.activeElement), { key: 'Escape' });
		expect(s.queryByRole('dialog')).toBeNull();
		expect(document.activeElement).toBe(knopf);
	});
});
