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
