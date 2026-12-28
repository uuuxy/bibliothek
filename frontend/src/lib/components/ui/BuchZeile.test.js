import { describe, it, expect } from 'vitest';
import { createRawSnippet } from 'svelte';
import { render } from '@testing-library/svelte';
import BuchZeile from './BuchZeile.svelte';

/** @param {Record<string, any>} props */
const zeile = (props) => {
	const s = render(BuchZeile, { titel: 'Natura 7', ...props });
	return { ...s, text: () => s.container.textContent?.replace(/\s+/g, ' ').trim() };
};

describe('BuchZeile: das Bild vorn', () => {
	it('zeigt das gespeicherte Cover und öffnet es groß unter dem Namen des Buchs', () => {
		const s = zeile({ coverUrl: '/uploads/covers/natura.webp' });
		const knopf = s.getByRole('button', { name: 'Cover von Natura 7 anzeigen' });
		expect(knopf.querySelector('img')?.getAttribute('src')).toBe('/uploads/covers/natura.webp');
		// Der Titel steht daneben als Text; ein Screenreader hörte ihn sonst zweimal.
		expect(knopf.querySelector('img')?.getAttribute('alt')).toBe('');
	});

	// Ein Cover von außerhalb liefert nur der eigene Server aus, und nur mit der ISBN.
	it('holt ein Cover von außerhalb mit der ISBN über den eigenen Server', () => {
		const s = zeile({ coverUrl: 'https://covers.invalid/n.jpg', isbn: '9783120000001' });
		expect(s.container.querySelector('img')?.getAttribute('src')).toBe(
			'/api/images/cover?isbn=9783120000001&url=https%3A%2F%2Fcovers.invalid%2Fn.jpg'
		);
	});

	it('fragt ohne gespeichertes Cover keine fremde Quelle, sondern zeigt den Platzhalter', () => {
		const s = zeile({ isbn: '9783120000001' });
		expect(s.container.querySelector('img')).toBeNull();
		expect(s.getByRole('button', { name: /^Cover von/ }).textContent?.trim()).toBe('N');
	});

	it('zeigt ohne Buch ein Symbol in der Fläche des Covers und keinen Knopf', () => {
		const s = zeile({ ohneBuch: true, coverUrl: '/uploads/covers/natura.webp' });
		expect(s.queryByRole('button')).toBeNull();
		expect(s.container.querySelector('img')).toBeNull();
		const platz = s.container.querySelector('[data-icon="menu_book"]')?.parentElement;
		expect(platz?.className).toMatch(/(^| )h-14( |$)/);
		expect(platz?.className).toMatch(/(^| )aspect-2\/3( |$)/);
	});

	it('zeigt für ein Gerät das genannte Symbol statt des Covers', () => {
		const s = zeile({ symbol: 'devices' });
		expect(s.container.querySelector('[data-icon="devices"]')).toBeTruthy();
		expect(s.queryByRole('button')).toBeNull();
	});

	// „Meldung: " gehört zur Zeile, nicht zum Buch: Das Cover heißt nach dem Buch, und der
	// Platzhalter zeigt dessen Anfangsbuchstaben.
	it('nimmt den Vorsatz in die Headline, nicht in den Namen des Covers', () => {
		const s = zeile({ vorsatz: 'Meldung: ' });
		expect(s.getByText('Meldung: Natura 7')).toBeTruthy();
		expect(s.getByRole('button', { name: 'Cover von Natura 7 anzeigen' }).textContent?.trim()).toBe(
			'N'
		);
	});
});

describe('BuchZeile: der Text', () => {
	it('nennt die Klasse zuerst und betont, danach den Nebentext und das Zitat', () => {
		const s = zeile({ klasse: '8G3', neben: 'A. Beispiel · 01.12.2026', notiz: 'bitte bald' });
		expect(s.text()).toContain('Klasse 8G3 · A. Beispiel · 01.12.2026 · „bitte bald“');
		expect(s.getByText('Klasse 8G3').className).toContain('text-body-medium-emphasized');
	});

	it.each([
		['ohne Klasse', { neben: 'A. Beispiel' }, 'A. Beispiel'],
		['nur mit Klasse', { klasse: '8G3' }, 'Klasse 8G3'],
		['nur mit Zitat', { klasse: '8G3', notiz: 'bitte bald' }, 'Klasse 8G3 · „bitte bald“']
	])('setzt %s keinen Trennpunkt ohne Nachbarn', (_, props, text) => {
		const s = zeile(props);
		const zweite = s.container.querySelector('p + p')?.textContent;
		expect(zweite?.replace(/\s+/g, ' ').trim()).toBe(text);
	});

	// Eine Meldung hat bis zu 1000 Zeichen und steht nur in dieser Liste: Gekürzt wäre sie nirgends
	// ganz zu lesen. Der Titel darf sich kürzen, er steht am Buch.
	it('kürzt die zweite Zeile nicht', () => {
		const s = zeile({ klasse: '8G3', notiz: 'lang '.repeat(200) });
		const zweite = s.container.querySelector('p + p');
		const klassen = [zweite, ...(zweite?.querySelectorAll('*') ?? [])].map(
			(el) => el?.getAttribute('class') ?? ''
		);
		expect(klassen.filter((k) => /truncate|line-clamp|overflow-hidden|nowrap/.test(k))).toEqual([]);
		expect(s.getByText('Natura 7').className).toBe('truncate');
	});

	it('zeigt die Art an der Headline und den Stand hinter dem Nebentext', () => {
		const s = zeile({
			neben: 'A. Beispiel',
			art: { text: 'Meldung', ton: 'fehler' },
			chip: { text: 'nur 3 verfügbar', ton: 'fehler', tip: 'Regal-Blick' }
		});
		const [erste, zweite] = s.container.querySelectorAll('p');
		expect(erste.textContent).toContain('Meldung');
		expect(zweite.querySelector('[data-chip]')?.getAttribute('data-tip')).toBe('Regal-Blick');
		expect(s.getByText('Meldung').closest('[data-chip]')?.className).toContain(
			'bg-error-container'
		);
	});

	// Eine Meldung ohne Klasse und ohne Antwort trägt nur ihren Stand; ein leerer Text davor rückte
	// ihn um den Abstand ein.
	it('beginnt ohne Klasse und Text mit dem Stand', () => {
		const zweite = zeile({ chip: { text: 'Offen' } }).container.querySelector('p + p');
		expect(zweite?.children).toHaveLength(1);
		expect(zweite?.firstElementChild?.hasAttribute('data-chip')).toBe(true);
	});

	it('zeigt ohne Art und Stand keinen Chip', () => {
		expect(zeile({ klasse: '8G3' }).container.querySelector('[data-chip]')).toBeNull();
	});
});

describe('BuchZeile: rechts', () => {
	it.each([
		[25, '25 Exemplare'],
		[1, '1 Exemplar'],
		[0, '0 Exemplare']
	])('zeigt die Anzahl %i groß und mit ihrem Wort', (anzahl, text) => {
		const s = zeile({ anzahl });
		const spalte = s.getByText(String(anzahl)).parentElement;
		expect(spalte?.textContent?.replace(/\s+/g, ' ').trim()).toBe(text);
	});

	it('hält ohne Anzahl und ohne Aktion keinen Platz frei', () => {
		expect(zeile({}).container.querySelector('li')?.children).toHaveLength(1);
	});

	const aktion = createRawSnippet(() => ({ render: () => '<button>Abhaken</button>' }));

	it.each([
		['neben der Anzahl', { anzahl: 3 }],
		['ohne Anzahl', {}]
	])('zeigt die Aktion der Liste %s', (_, props) => {
		const s = zeile({ aktion, ...props });
		expect(s.getByRole('button', { name: 'Abhaken' })).toBeTruthy();
		expect(s.text()?.includes('Exemplar')).toBe('anzahl' in props);
	});

	/** Die Klassen der Teile: Zeile, Bild mit Text, Text, rechts. */
	const teile = () => {
		const li = zeile({ anzahl: 3, aktion }).container.querySelector('li');
		const [links, rechts] = [...(li?.children ?? [])];
		return [li, links, links?.children[1], rechts].map((el) => el?.className.split(' ') ?? []);
	};

	// M3 Lists: ab 88 dp Höhe oben, darunter mittig. Jeder Teil ist so hoch wie das Cover und
	// darin mittig; die Zeile selbst beginnt oben.
	it('stellt niedrige Zeilen mittig und hohe oben', () => {
		const [li, links, text, rechts] = teile();
		expect(li).toContain('items-start');
		expect(links).toContain('items-start');
		expect(text).toEqual(expect.arrayContaining(['min-h-14', 'justify-center']));
		expect(rechts).toEqual(expect.arrayContaining(['min-h-14', 'items-center']));
	});

	// Schmal bliebe neben Anzahl und Knopf kein Platz für den Text. Wie es aussieht, misst
	// e2e/buch-zeile.spec.js; hier stehen die Schalter. Kein Container: Darin stünde die
	// Großansicht des Covers in älteren Browsern an der falschen Stelle.
	it('lässt Anzahl und Aktion unter den Text rutschen, wenn die Breite nicht reicht', () => {
		const [li, links, , rechts] = teile();
		expect(li).toContain('flex-wrap');
		expect(links).toEqual(expect.arrayContaining(['min-w-0', 'grow', 'basis-80']));
		expect(rechts).toContain('ml-auto');
		expect([...li, ...links, ...rechts].filter((k) => k.startsWith('@'))).toEqual([]);
	});
});

describe('BuchZeile: ein Symbolknopf als Aktion', () => {
	const aktion = createRawSnippet(() => ({ render: () => '<button>Löschen</button>' }));
	/** @param {ReturnType<typeof zeile>} s */
	const text = (s) => s.container.querySelector('li')?.firstElementChild;

	// Mit 320 px für Bild und Text rutschte er am Handy allein in eine eigene Zeile.
	it('verlangt weniger Platz für den Text, damit der Knopf daneben bleibt', () => {
		expect(text(zeile({ aktion, symbolAktion: true }))?.classList).toContain('basis-48');
		expect(text(zeile({ aktion }))?.classList).toContain('basis-80');
	});
});
