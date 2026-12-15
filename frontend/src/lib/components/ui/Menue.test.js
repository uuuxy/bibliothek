import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import Menue from './Menue.svelte';

// Das eine Menü des Hauses: öffnet am Knopf, meldet die Wahl, schließt mit Escape und
// gibt den Fokus zurück, Pfeiltasten wandern, gesperrte Einträge wählen nichts.
const EINTRAEGE = [
	{ id: 'a', text: 'Erster Eintrag' },
	{ id: 'b', text: 'Zweiter Eintrag', disabled: true },
	{ id: 'c', text: 'Dritter Eintrag', trennerDavor: true }
];

describe('Menue', () => {
	it('öffnet, wählt und schließt — Escape gibt den Fokus an den Knopf zurück', async () => {
		const wahl = vi.fn();
		const { getByRole, queryByRole, getAllByRole } = render(Menue, {
			etikett: 'Aktionen',
			eintraege: EINTRAEGE,
			onwahl: wahl
		});
		const knopf = getByRole('button', { name: 'Aktionen' });
		expect(queryByRole('menu')).toBeNull();

		await fireEvent.click(knopf);
		expect(getByRole('menu', { name: 'Aktionen' })).toBeTruthy();
		expect(getAllByRole('menuitem')).toHaveLength(3);
		expect(getByRole('separator')).toBeTruthy();

		await fireEvent.click(getByRole('menuitem', { name: 'Zweiter Eintrag' }));
		expect(wahl).not.toHaveBeenCalled(); // gesperrt

		await fireEvent.click(getByRole('menuitem', { name: 'Dritter Eintrag' }));
		expect(wahl).toHaveBeenCalledWith('c');
		expect(queryByRole('menu')).toBeNull();

		await fireEvent.click(knopf);
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(queryByRole('menu')).toBeNull();
		expect(document.activeElement).toBe(knopf);
	});

	it('schließt beim Druck daneben, nicht beim Druck auf einen Eintrag oder den Knopf', async () => {
		const { getByRole, queryByRole } = render(Menue, {
			etikett: 'Aktionen',
			eintraege: EINTRAEGE,
			onwahl: vi.fn()
		});
		const knopf = getByRole('button', { name: 'Aktionen' });
		await fireEvent.click(knopf);

		await fireEvent.pointerDown(getByRole('menuitem', { name: 'Erster Eintrag' }));
		expect(queryByRole('menu')).toBeTruthy();
		await fireEvent.pointerDown(knopf);
		expect(queryByRole('menu')).toBeTruthy();

		await fireEvent.pointerDown(document.body);
		expect(queryByRole('menu')).toBeNull();
	});

	it('lässt die Pfeiltasten über die Einträge wandern', async () => {
		const { getByRole, getAllByRole } = render(Menue, {
			etikett: 'Aktionen',
			eintraege: EINTRAEGE,
			onwahl: vi.fn()
		});
		await fireEvent.click(getByRole('button', { name: 'Aktionen' }));
		const menu = getByRole('menu');
		const items = getAllByRole('menuitem');
		await fireEvent.keyDown(menu, { key: 'ArrowDown' });
		expect(document.activeElement).toBe(items[1]);
		await fireEvent.keyDown(menu, { key: 'End' });
		expect(document.activeElement).toBe(items[2]);
		await fireEvent.keyDown(menu, { key: 'ArrowDown' });
		expect(document.activeElement).toBe(items[0]);
	});

	// Seit 07.09.2026: eigener Auslöser (Split-Button) und ein Kopf mit Bedienelement —
	// die zwei Fähigkeiten, die das Mahnwesen-Menü und der Ausweis-Knopf brauchen.
	it('öffnet über einen eigenen Auslöser und gibt den Fokus an dessen Chevron zurück', async () => {
		const ausloeser = createRawSnippet(
			(/** @type {() => { offen: boolean, umschalten: () => void }} */ args) => ({
				render: () =>
					`<span><button type="button">Hauptaktion</button><button type="button" aria-haspopup="menu" aria-label="Mehr wählen">▾</button></span>`,
				setup: (el) => {
					const chevron = /** @type {HTMLButtonElement} */ (el.querySelector('[aria-haspopup]'));
					chevron.onclick = () => args().umschalten();
				}
			})
		);
		const { getByRole, queryByRole } = render(Menue, {
			etikett: 'Mehr',
			eintraege: EINTRAEGE,
			onwahl: vi.fn(),
			ausloeser
		});
		expect(queryByRole('button', { name: 'Mehr' })).toBeNull(); // kein ⋮-Knopf mehr
		const chevron = getByRole('button', { name: 'Mehr wählen' });
		await fireEvent.click(chevron);
		expect(getByRole('menu')).toBeTruthy();
		await fireEvent.keyDown(window, { key: 'Escape' });
		expect(queryByRole('menu')).toBeNull();
		expect(document.activeElement, 'Fokus gehört dem Chevron, nicht der Hauptaktion').toBe(chevron);
	});

	it('schließt, wenn der Fokus das Menü verlässt, nicht beim Wechsel zwischen Einträgen', async () => {
		const { getByRole, getAllByRole, queryByRole } = render(Menue, {
			etikett: 'Aktionen',
			eintraege: [
				{ id: 'a', text: 'Erster Eintrag' },
				{ id: 'b', text: 'Zweiter Eintrag' }
			],
			onwahl: vi.fn()
		});
		await fireEvent.click(getByRole('button', { name: 'Aktionen' }));
		const menu = getByRole('menu');
		const [, zweiter] = getAllByRole('menuitem');
		await fireEvent.focusOut(menu, { relatedTarget: zweiter });
		expect(queryByRole('menu'), 'ein Wechsel zwischen Einträgen schließt nicht').toBeTruthy();

		const draussen = document.createElement('button');
		document.body.appendChild(draussen);
		await fireEvent.focusOut(menu, { relatedTarget: draussen });
		expect(queryByRole('menu')).toBeNull();
		draussen.remove();
	});
});

// Ein Menü zur Wahl einer Farbe: Farbfelder im Platz des Symbols, die gewählte mit Haken, als
// Einfachauswahl für den Screenreader (menuitemradio, aria-checked). Die Pfeiltasten wandern auch
// über diese Einträge.
describe('Menue: Einfachauswahl mit Farbfeldern', () => {
	it('zeigt Farbfelder, markiert die gewählte und wandert mit den Pfeiltasten', async () => {
		const wahl = vi.fn();
		const { getByRole, getAllByRole } = render(Menue, {
			etikett: 'Farbe',
			eintraege: [
				{ id: '', text: 'Keine Farbe', icon: 'block', gewaehlt: false },
				{ id: '#fb4c2f', text: 'Rot', farbe: '#fb4c2f', gewaehlt: true },
				{ id: '#4a86e8', text: 'Blau', farbe: '#4a86e8', gewaehlt: false }
			],
			onwahl: wahl
		});
		await fireEvent.click(getByRole('button', { name: 'Farbe' }));
		const eintraege = getAllByRole('menuitemradio');
		expect(eintraege.map((e) => e.getAttribute('aria-checked'))).toEqual([
			'false',
			'true',
			'false'
		]);
		expect(eintraege[1].className.split(/\s+/)).toContain('bg-secondary-container');
		expect(eintraege[1].querySelector('[data-icon="check"]')).not.toBeNull();
		expect(eintraege[2].querySelector('[data-icon="check"]')).toBeNull();
		const feld = /** @type {HTMLElement} */ (eintraege[2].querySelector('span.rounded-full'));
		expect(feld.style.backgroundColor).toBe('rgb(74, 134, 232)');

		expect(document.activeElement).toBe(eintraege[0]);
		await fireEvent.keyDown(eintraege[0], { key: 'ArrowDown' });
		expect(document.activeElement).toBe(eintraege[1]);
		await fireEvent.click(eintraege[2]);
		expect(wahl).toHaveBeenCalledWith('#4a86e8');
	});
});

// Maße nach M3, Menus (baseline), Specs: „Container width 112dp min, 280dp max", „Corner radius
// 4dp", „List item height 48dp", „Left/right padding 12dp", „Padding between elements within a
// list item 12dp"; Fläche surface-container und Erhebung level2 (md.comp.menu). Schrift der
// Einträge body large wie in material-web (menu-item: label-text-size body-large, 1rem).
describe('Menue: Form nach M3', () => {
	it('hat Breite, Ecke, Fläche, Erhebung und Einträge des Baseline-Menüs', async () => {
		const { getByRole, getAllByRole } = render(Menue, {
			etikett: 'Aktionen',
			eintraege: EINTRAEGE,
			onwahl: () => {}
		});
		await fireEvent.click(getByRole('button', { name: 'Aktionen' }));
		const menue = getByRole('menu', { name: 'Aktionen' }).className.split(/\s+/);
		expect(menue).toEqual(
			expect.arrayContaining([
				'min-w-28',
				'max-w-70',
				'rounded-sm',
				'bg-surface-container',
				'shadow-level2'
			])
		);
		for (const eintrag of getAllByRole('menuitem'))
			expect(eintrag.className.split(/\s+/)).toEqual(
				expect.arrayContaining(['min-h-12', 'px-3', 'gap-3', 'text-base'])
			);
	});
});
