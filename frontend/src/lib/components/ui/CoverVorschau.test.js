import { describe, it, expect, vi } from 'vitest';
import { createRawSnippet, tick } from 'svelte';
import { render, fireEvent } from '@testing-library/svelte';
import CoverVorschau from './CoverVorschau.svelte';
import { escapeIstBelegt } from './escapeSchliesst.js';

const children = createRawSnippet(() => ({ render: () => '<span>N</span>' }));
/** Die Großansicht am Cover und ihr Auslöser. */
function aufbau() {
	const s = render(CoverVorschau, { titel: 'Natura 7', coverUrl: '/uploads/n.webp', children });
	const knopf = s.getByRole('button', { name: 'Cover von Natura 7 anzeigen' });
	return { ...s, knopf, offen: () => s.queryByRole('tooltip') !== null };
}
/** Enter oder Leertaste: ein Klick ohne Zeiger. @param {HTMLElement} knopf */
const taste = (knopf) => fireEvent.click(knopf, { detail: 0 });
/** @param {HTMLElement} knopf */
const zeige = (knopf) => fireEvent.pointerEnter(knopf, { pointerType: 'mouse' });

// Der Router hört als Erster auf das Fenster und fragt den Stapel: Ist er leer, führt Escape an
// die Theke. Ein preventDefault im Bauteil käme danach und hielte ihn nicht auf.
describe('CoverVorschau: wem Escape gehört', () => {
	it('gehört dem Bild, das mit der Taste geöffnet ist, und schließt nur das Bild', async () => {
		const s = aufbau();
		await taste(s.knopf);
		expect(s.offen()).toBe(true);
		expect(escapeIstBelegt()).toBe(true);

		expect(await fireEvent.keyDown(s.knopf, { key: 'Escape' }), 'verbraucht').toBe(false);
		expect(s.offen()).toBe(false);
		expect(escapeIstBelegt(), 'das nächste Escape gehört wieder der Ansicht').toBe(false);
	});

	it('gehört auch dem Bild, das mit dem Finger geöffnet ist', async () => {
		const s = aufbau();
		await fireEvent.pointerDown(s.knopf, { pointerType: 'touch' });
		await fireEvent.click(s.knopf, { detail: 1 });
		expect(s.offen()).toBe(true);
		expect(escapeIstBelegt()).toBe(true);
		await fireEvent.click(s.knopf, { detail: 1 });
		expect(s.offen()).toBe(false);
		expect(escapeIstBelegt()).toBe(false);
	});

	// An der Theke ruht der Zeiger leicht auf einem Cover: Escape räumt dort weiter die Theke.
	it('bleibt beim bloßen Zeigen bei der Ansicht, das Bild geht trotzdem zu', async () => {
		const s = aufbau();
		await zeige(s.knopf);
		expect(s.offen()).toBe(true);
		expect(escapeIstBelegt()).toBe(false);

		await fireEvent.keyDown(s.knopf, { key: 'Escape' });
		expect(s.offen()).toBe(false);
	});

	it('eine andere Taste lässt das Bild stehen', async () => {
		const s = aufbau();
		await zeige(s.knopf);
		await fireEvent.keyDown(s.knopf, { key: 'a' });
		expect(s.offen()).toBe(true);
	});

	// Geöffnet, verlassen, später nur gezeigt: Das Zeigen erbt die Taste nicht.
	it('fängt nach dem Verlassen von vorn an', async () => {
		const s = aufbau();
		await taste(s.knopf);
		await fireEvent.blur(s.knopf);
		expect(s.offen()).toBe(false);
		expect(escapeIstBelegt()).toBe(false);
		await zeige(s.knopf);
		expect(s.offen()).toBe(true);
		expect(escapeIstBelegt()).toBe(false);
	});

	it('behält die Taste, wenn der Zeiger über das geöffnete Bild kommt', async () => {
		const s = aufbau();
		await taste(s.knopf);
		await zeige(s.knopf);
		expect(escapeIstBelegt()).toBe(true);
	});

	// Geht die Zeile unter dem offenen Bild weg (abgehakt, neu geladen), bliebe Escape sonst belegt.
	it('gibt die Taste frei, wenn das Bauteil verschwindet', async () => {
		const s = aufbau();
		await taste(s.knopf);
		expect(escapeIstBelegt()).toBe(true);
		s.unmount();
		await tick();
		expect(escapeIstBelegt()).toBe(false);
	});

	it('lässt einen Dialog darunter offen', async () => {
		const { escapeSchliesst } = await import('./escapeSchliesst.js');
		const zu = vi.fn();
		const dialog = escapeSchliesst(document.createElement('div'), zu);
		const s = aufbau();
		await taste(s.knopf);
		await fireEvent.keyDown(s.knopf, { key: 'Escape' });
		expect(s.offen()).toBe(false);
		expect(zu).not.toHaveBeenCalled();
		await fireEvent.keyDown(s.knopf, { key: 'Escape' });
		expect(zu).toHaveBeenCalledTimes(1);
		dialog.destroy();
	});
});
