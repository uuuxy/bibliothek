import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import Seitenblatt from './Seitenblatt.svelte';

const inhalt = createRawSnippet(() => ({ render: () => '<p>Spanisch · Jahrgang 7</p>' }));

// Das Blatt trägt die Angaben zu dem, was man angetippt hat: Überschrift und Kreuz oben, darunter
// der Inhalt des Aufrufers. Es heißt wie seine Überschrift, damit Hilfstechnik es findet.
describe('Seitenblatt', () => {
	it('zeigt Überschrift und Inhalt und heißt wie die Überschrift', () => {
		const { getByRole, getByText } = render(Seitenblatt, {
			titel: 'Encuentros 1',
			onschliessen: () => {},
			children: inhalt
		});
		expect(getByRole('complementary', { name: 'Encuentros 1' })).toBeTruthy();
		expect(getByRole('heading', { name: 'Encuentros 1' })).toBeTruthy();
		expect(getByText('Spanisch · Jahrgang 7')).toBeTruthy();
	});

	it('Escape schließt, wie bei den Dialogen', () => {
		const onschliessen = vi.fn();
		render(Seitenblatt, { titel: 'Encuentros 1', onschliessen, children: inhalt });
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		expect(onschliessen).toHaveBeenCalledTimes(1);
	});

	// M3, Side sheets, Accessibility: „Actions within a side sheet can be focused by tab order using a
	// keyboard or switch control.“ Schmal deckt das Blatt alles ab; ohne den Fokus darin stünde er
	// unsichtbar auf der Kachel dahinter.
	it('nimmt beim Öffnen den Fokus aufs Kreuz und gibt ihn beim Schließen der Kachel zurück', async () => {
		const kachel = document.createElement('button');
		kachel.textContent = 'Encuentros 1';
		document.body.append(kachel);
		kachel.focus();
		const { getByRole, unmount } = render(Seitenblatt, {
			titel: 'Encuentros 1',
			onschliessen: () => {},
			children: inhalt
		});
		await Promise.resolve();
		expect(document.activeElement).toBe(getByRole('button', { name: 'Schließen' }));

		unmount();
		expect(document.activeElement).toBe(kachel);
		kachel.remove();
	});

	it('das Kreuz schließt', async () => {
		const onschliessen = vi.fn();
		const { getByRole } = render(Seitenblatt, {
			titel: 'Encuentros 1',
			onschliessen,
			children: inhalt
		});
		await fireEvent.click(getByRole('button', { name: 'Schließen' }));
		expect(onschliessen).toHaveBeenCalledTimes(1);
	});
});

// Maße nach M3, Side sheets, Specs: „Start/end padding 24dp", „Max-width 400dp"; Überschrift in
// title large und on-surface-variant, Fläche surface (Standard side sheet).
describe('Seitenblatt: Form nach M3', () => {
	it('ist höchstens 400 dp breit, hat 24 dp Rand und die Überschrift in title large', () => {
		const { getByRole } = render(Seitenblatt, {
			titel: 'Encuentros 1',
			onschliessen: () => {},
			children: inhalt
		});
		const blatt = getByRole('complementary').className.split(/\s+/);
		expect(blatt).toEqual(expect.arrayContaining(['bg-surface', 'lg:w-90']));
		const kopf = getByRole('heading', { name: 'Encuentros 1' });
		expect(kopf.className.split(/\s+/)).toEqual(
			expect.arrayContaining(['text-lg', 'text-on-surface-variant'])
		);
		expect(/** @type {HTMLElement} */ (kopf.parentElement).className).toContain('pl-6');
	});
});
