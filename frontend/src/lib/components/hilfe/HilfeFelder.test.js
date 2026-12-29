import { describe, it, expect, afterEach } from 'vitest';
import { cleanup, fireEvent, render } from '@testing-library/svelte';
import HilfeFelder from './HilfeFelder.svelte';

const stelle = { x: 1, y: 1, b: 10, h: 10, ecke: 'rechts' };
const EINTRAEGE = [
	{ art: 'tun', name: 'Suche', text: 'Titel oder Autor' },
	{ art: 'tun', name: 'Mehr laden', text: 'Zeigt die nächsten Zeilen' },
	{ art: 'feld', name: 'Status', text: 'Verfügbar oder gesperrt' }
];

/** Breite des Bilds; „Mehr laden“ hat im Bild keine Stelle. @param {number} b */
function zeige(b) {
	const karte = {
		bild: { name: 'k-schule', b, h: 400 },
		stellen: { Suche: stelle, Status: stelle }
	};
	const { container } = render(HilfeFelder, { karte, eintraege: /** @type {any} */ (EINTRAEGE) });
	const zeilen = [...container.querySelectorAll('li')];
	const figur = /** @type {HTMLElement} */ (container.querySelector('figure'));
	return { zeilen, figur };
}

/** Die umrandete Zahl im Bild. @param {HTMLElement} figur */
const umrandet = (figur) => figur.querySelector('.border-primary')?.textContent?.trim();

afterEach(cleanup);

describe('Bild mit nummerierten Stellen', () => {
	it('zählt nur, was im Bild eine Stelle hat, in Liste und Bild gleich', () => {
		const { zeilen, figur } = zeige(1000);
		expect(
			zeilen.map((z) => z.querySelector('button span[aria-hidden]')?.textContent?.trim())
		).toEqual(['1', undefined, '2']);
		expect(zeilen[1].textContent).toContain('Mehr laden');
		expect([...figur.querySelectorAll('[aria-hidden]')].map((s) => s.textContent?.trim())).toEqual([
			'1',
			'2'
		]);
	});

	it('umrandet am Anfang die erste Stelle und danach die, auf die man zeigt', async () => {
		const { zeilen, figur } = zeige(1000);
		expect(umrandet(figur)).toBe('1');
		const status = /** @type {HTMLElement} */ (zeilen[2].querySelector('button'));
		await fireEvent.mouseEnter(status);
		expect(umrandet(figur)).toBe('2');
		const suche = /** @type {HTMLElement} */ (zeilen[0].querySelector('button'));
		await fireEvent.focus(suche);
		expect(umrandet(figur)).toBe('1');
	});

	it('zieht den Rahmen 4 px um die Stelle, höchstens bis zum Bildrand', () => {
		const rahmen = /** @type {HTMLElement} */ (zeige(1000).figur.querySelector('.border-primary'));
		// Links und oben 1 %, rechts und unten 89 % vom Rand; jsdom fasst die vier Seiten zusammen.
		const seiten = rahmen.getAttribute('style')?.match(/max\(0%, \d+% - 4px\)/g);
		expect(seiten).toEqual([1, 89, 89, 1].map((prozent) => `max(0%, ${prozent}% - 4px)`));
	});

	it('stellt die Zahl neben bloßen Text statt auf seine Ecke', () => {
		const karte = {
			bild: { name: 'k-schule', b: 1000, h: 400 },
			stellen: { Suche: { ...stelle, ecke: 'daneben' }, Status: stelle }
		};
		const { container } = render(HilfeFelder, { karte, eintraege: /** @type {any} */ (EINTRAEGE) });
		const zahlen = [...container.querySelectorAll('figure [aria-hidden]')];
		expect(zahlen.map((z) => z.parentElement?.className.includes('left-full'))).toEqual([
			true,
			false
		]);
	});

	it('stellt ein breites Bild über die Liste, ein schmales daneben', () => {
		expect(zeige(1000).figur.className).toContain('order-first');
		cleanup();
		expect(zeige(456).figur.className).not.toContain('order-first');
	});
});
