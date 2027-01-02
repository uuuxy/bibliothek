import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import Dialog from './Dialog.svelte';

/** @param {string} html */
const schnipsel = (html) => createRawSnippet(() => ({ render: () => html }));

// Vier Dialoge übergaben ihren Titel nur als header („Leser anlegen", zweimal „Endgültig
// löschen?", der Versand der Mahnungen) und hatten keinen Namen: Ein Bildschirmleser sagte nur
// „Dialog", und axe meldet „aria-dialog-name".
describe('Dialog: Name', () => {
	it('benennt sich nach dem header, wenn kein Name übergeben wird', () => {
		const screen = render(Dialog, {
			open: true,
			onclose: vi.fn(),
			header: schnipsel('<h3 class="dialog-titel">Endgültig löschen?</h3>'),
			children: schnipsel('<p>Inhalt</p>')
		});
		expect(screen.getByRole('dialog', { name: 'Endgültig löschen?' })).toBeTruthy();
	});

	it('nimmt beschriftung und beschriftetDurch vor dem header (Gegenprobe)', () => {
		const a = render(Dialog, {
			open: true,
			beschriftung: 'Eigener Name',
			header: schnipsel('<h3>Kopf</h3>'),
			children: schnipsel('<p>Inhalt</p>')
		});
		expect(a.getByRole('dialog', { name: 'Eigener Name' })).toBeTruthy();
		a.unmount();

		const b = render(Dialog, {
			open: true,
			beschriftetDurch: 'fremder-titel',
			children: schnipsel('<h2 id="fremder-titel">Fremder Titel</h2>')
		});
		expect(b.getByRole('dialog', { name: 'Fremder Titel' })).toBeTruthy();
	});
});

// Den Schließweg gibt der Aufrufer herein, und er kann ihn austauschen, während über dem Dialog
// eine Rückfrage steht. Hinge das den Dialog neu ein, läge er im Stapel über der Rückfrage, und
// Escape schlösse ihn mit der halb ausgefüllten Eingabe.
describe('Dialog: Escape nach einem ausgetauschten Schließweg', () => {
	it('gehört weiter der Rückfrage darüber, danach dem Dialog mit dem neuen Weg', async () => {
		const [alt, neu, rueckfrageZu] = [vi.fn(), vi.fn(), vi.fn()];
		const inhalt = schnipsel('<p>Inhalt</p>');
		const dialog = render(Dialog, { open: true, onclose: alt, children: inhalt });
		const rueckfrage = render(Dialog, { open: true, onclose: rueckfrageZu, children: inhalt });

		await dialog.rerender({ onclose: neu });
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(neu, 'Escape traf den Dialog unter der Rückfrage').not.toHaveBeenCalled();
		expect(rueckfrageZu).toHaveBeenCalledTimes(1);

		await rueckfrage.rerender({ open: false });
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(neu).toHaveBeenCalledTimes(1);
		expect(alt).not.toHaveBeenCalled();
	});
});

// Öffnet der erste Klick eines Doppelklicks einen Dialog („Bestellung auslösen“), trifft der zweite
// schon den Schleier. Er schloss den Dialog, bevor jemand ihn lesen konnte; wer doppelt klickt, kam
// so nie zur Rückfrage.
describe('Dialog: Klick auf den Schleier', () => {
	it('schließt beim einfachen Klick, nicht beim zweiten Klick eines Doppelklicks', async () => {
		const onclose = vi.fn();
		const screen = render(Dialog, { open: true, onclose, children: schnipsel('<p>Inhalt</p>') });
		const schleier = /** @type {HTMLElement} */ (
			screen.container.querySelector('[role="presentation"]')
		);

		await fireEvent.click(schleier, { detail: 2 });
		expect(onclose).not.toHaveBeenCalled();

		await fireEvent.click(schleier, { detail: 1 });
		expect(onclose).toHaveBeenCalledTimes(1);
	});

	// Der zweite Klick schließt nicht mehr; nähme sein Druck dem Dialog den Fokus, stünde er auf der
	// Seite dahinter, und Tab liefe an der Fokusfalle vorbei (M3: „Dialogs retain focus until dismissed“).
	it('nimmt dem Dialog beim Druck auf den Schleier den Fokus nicht', async () => {
		const screen = render(Dialog, {
			open: true,
			onclose: vi.fn(),
			children: schnipsel('<p>x</p>')
		});
		const schleier = /** @type {HTMLElement} */ (
			screen.container.querySelector('[role="presentation"]')
		);
		expect(await fireEvent.mouseDown(schleier), 'Standard des Drucks verhindert').toBe(false);
		const inhalt = /** @type {HTMLElement} */ (screen.getByText('x'));
		expect(await fireEvent.mouseDown(inhalt), 'im Dialog bleibt der Druck, wie er ist').toBe(true);
	});
});

// Googles einfacher Dialog hat kein Kreuz: Er schließt mit „Abbrechen“. Nur ein Fenster ohne
// Textknopf (Kamera, Meldungsliste) bekommt es.
describe('Dialog: Kreuz', () => {
	/** @param {boolean} [kreuz] */
	const dialog = (kreuz) => {
		const onclose = vi.fn();
		const screen = render(Dialog, {
			open: true,
			onclose,
			kreuz,
			header: schnipsel('<h3 class="dialog-titel">Titel</h3>'),
			children: schnipsel('<p>Inhalt</p>')
		});
		return { screen, onclose };
	};

	it('steht nicht von selbst da', () => {
		expect(dialog().screen.queryByRole('button', { name: 'Schließen' })).toBeNull();
	});

	it('schließt das Fenster, das es verlangt', async () => {
		const { screen, onclose } = dialog(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Schließen' }));
		expect(onclose).toHaveBeenCalledTimes(1);
	});
});

// In „Endgültig löschen?“ drückte das Enter eines Scans den Knopf mit dem Fokus: „Abbrechen“, und die Frage
// war ungelesen weg, oder „Löschen“.
describe('Dialog: Scan', () => {
	/** @param {(nummer: string) => void} [onscan] */
	function oeffne(onscan) {
		snackbars.toasts = [];
		const children = schnipsel('<p><button>Löschen</button></p>');
		return render(Dialog, { open: true, onscan, children }).getByRole('button');
	}

	it('drückt keinen Knopf, und eine Meldung sagt, dass er nicht zählt', () => {
		const knopf = oeffne();
		expect(tippe(knopf, 'B-40001').defaultPrevented).toBe(true);
		expect(snackbars.toasts.map((t) => [t.message, t.type])).toEqual([
			['Der Scan zählt nicht: Erst das Fenster schließen, dann scannen', 'error']
		]);
		expect(tippe(knopf, '').defaultPrevented, 'Enter von Hand').toBe(false);
	});

	it('ist er die Eingabe, bekommt onscan die Nummer', () => {
		const onscan = vi.fn();
		expect(tippe(oeffne(onscan), 'B-40001').defaultPrevented).toBe(true);
		expect(onscan).toHaveBeenCalledWith('B-40001');
		expect(snackbars.toasts).toEqual([]);
	});
});
