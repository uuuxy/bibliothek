import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import PortalTrefferkarte from './PortalTrefferkarte.svelte';

// Die Abzeichen am Treffer sagen, ob ein Klassensatz reichen kann. Die Obergrenze der
// Reservierung zählt bestellte Exemplare mit; steht nur der Bestand im Haus da, nennt der
// Treffer weniger, als sich reservieren lässt.

const zu = { open: false, worum: '', klasse: '', text: '', sending: false };

/**
 * @param {Record<string, any>} book
 * @param {string} [success]
 * @param {Record<string, any>} [props]
 */
const aufbau = (book, success = '', props = {}) =>
	render(PortalTrefferkarte, {
		treffer: { id: 't1', titel: 'Natura 2', ...book },
		formular: { open: false, success, anzahl: 1 },
		meldung: zu,
		warteschlange: [],
		ontoggle: vi.fn(),
		onsenden: vi.fn(),
		onmelden: vi.fn(),
		onmeldungsenden: vi.fn(),
		onmeldungabbrechen: vi.fn(),
		...props
	});

describe('PortalTrefferkarte', () => {
	// Wann der eigene Satz an der Reihe ist, stand nur in der Sprechblase über „✓ Gesendet“: am
	// Tablet ohne Maus nie zu sehen (M3 Tooltips: „Don't hide critical information within tooltips“).
	it('zeigt nach dem Senden den ganzen Satz, auch den Platz in der Schlange', () => {
		const s = aufbau(
			{ gesamt: 30, verfuegbar: 30 },
			'Reservierungsanfrage gesendet, dein Satz ist nach 8a an der Reihe'
		);
		expect(
			s.getByText('✓ Reservierungsanfrage gesendet, dein Satz ist nach 8a an der Reihe')
		).toBeTruthy();
	});
	// Nach dem Absenden geht das Formular zu, und der Fokus stünde sonst auf der leeren Seite.
	it.each([
		{ gesendet: true, danach: /^Problem melden/ },
		{ gesendet: false, danach: 'Absenden' }
	])('lässt den Fokus nach dem Melden richtig stehen: $gesendet', async ({ gesendet, danach }) => {
		const onmeldungsenden = vi.fn(async () => gesendet);
		const meldung = { ...zu, open: true, text: 'Seiten fehlen' };
		const s = aufbau({ gesamt: 30, verfuegbar: 30 }, '', { meldung, onmeldungsenden });
		const absenden = s.getByRole('button', { name: 'Absenden' });
		absenden.focus();
		await fireEvent.click(absenden);
		await new Promise((fertig) => setTimeout(fertig, 0));
		expect(onmeldungsenden).toHaveBeenCalledTimes(1);
		expect(document.activeElement).toBe(s.getByRole('button', { name: danach }));
	});
	it('nennt neben dem Bestand im Haus, was bestellt ist', () => {
		const s = aufbau({ gesamt: 10, verfuegbar: 10, im_zulauf: 20 });

		expect(s.getByText('10 von 10 verfügbar')).toBeTruthy();
		expect(s.getByText('20 bestellt')).toBeTruthy();
	});

	it('nennt den Zulauf auch, wenn im Haus gerade nichts frei ist', () => {
		const s = aufbau({ gesamt: 10, verfuegbar: 0, im_zulauf: 20 });

		expect(s.getByText('nicht verfügbar, 10 im Bestand')).toBeTruthy();
		expect(s.getByText('20 bestellt')).toBeTruthy();
	});

	it('schreibt ohne Zulauf nichts von einer Bestellung', () => {
		const s = aufbau({ gesamt: 10, verfuegbar: 10, im_zulauf: 0 });

		expect(s.getByText('10 von 10 verfügbar')).toBeTruthy();
		expect(s.queryByText(/bestellt/)).toBeNull();
	});

	it('nennt einen nur bestellten Titel einmal', () => {
		const s = aufbau({ gesamt: 0, verfuegbar: 0, im_zulauf: 2 });

		expect(s.getAllByText('2 bestellt')).toHaveLength(1);
		expect(s.queryByText(/verfügbar/)).toBeNull();
	});
});
