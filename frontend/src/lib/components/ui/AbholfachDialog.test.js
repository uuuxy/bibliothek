import { describe, it, expect, beforeEach, afterEach } from 'vitest';
import { render, cleanup, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';
import AbholfachDialog from './AbholfachDialog.svelte';
import BestaetigungsDialog from './BestaetigungsDialog.svelte';
import { abholfachStore, erzeugeAbholfachHinweis } from '../../stores/abholfach.svelte.js';
import { bestaetigen } from '../../stores/bestaetigung.svelte.js';
import { omniboxStore } from '../../stores/omnibox.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { tippe } from '../../utils/scanTippen.js';

// Der Dialog steht, bis jemand gelesen hat, welche Exemplare ins Abholfach gehören; was bis dahin
// dazukommt, steht mit darin. Woher die Hinweise kommen, prüfen Wareneingang.test.js,
// BuchakteExemplare.abholfach.test.js und Inventur.abholfach.test.js.

const anna = { barcode_id: 'B-7', titel: 'Sternenfahrt', abholfach: 'Anna Warte, 07B' };
const ben = { barcode_id: 'B-8', titel: 'Wolkenfahrt', abholfach: 'Ben Warte, 07C' };
const FENSTER = { name: 'Ins Abholfach legen' };

beforeEach(() => abholfachStore.verwirf());
afterEach(() => {
	cleanup();
	omniboxStore.stoppeZeitgeber();
	omniboxStore.sperrHinweis = null;
	uiStore.activeTab = 'kiosk';
});

describe('AbholfachDialog', () => {
	it('nennt auch, was vor dem Lesen dazukommt, und entlässt dann alle', async () => {
		const screen = render(AbholfachDialog);
		const nenne = erzeugeAbholfachHinweis();
		/** @type {string[]} */
		const gelesen = [];
		void nenne([anna]).then(() => gelesen.push('Anna'));
		void nenne([ben]).then(() => gelesen.push('Ben'));
		await tick();

		const fenster = screen.getByRole('dialog', FENSTER);
		expect(fenster.textContent).toContain('B-7 · für Anna Warte, 07B');
		expect(fenster.textContent).toContain('B-8 · für Ben Warte, 07C');
		expect(gelesen).toEqual([]);

		await fireEvent.click(screen.getByRole('button', { name: 'Verstanden' }));
		expect(gelesen).toEqual(['Anna', 'Ben']);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	// In jeder Ansicht, nicht nur an der Theke (AbholfachDialog.theke.test.js).
	it('hält das Enter eines Scans an, das eines Menschen nicht', async () => {
		const screen = render(AbholfachDialog);
		void erzeugeAbholfachHinweis()([anna]);
		await tick();
		const knopf = screen.getByRole('button', { name: 'Verstanden' });

		expect(tippe(knopf, 'B-4711').defaultPrevented).toBe(true);
		expect(tippe(knopf, '').defaultPrevented).toBe(false);
	});

	// Antwortet ein Scan erst, wenn jemand die Ausleihe verlassen hat, zeigt sie ihre Rückfrage beim
	// Zurückkommen. Wartete der Hinweis darauf, stünde das Buch bis dahin ohne ihn da.
	it('wartet nicht auf eine Rückfrage der Theke, die niemand sieht', async () => {
		uiStore.activeTab = 'orders';
		omniboxStore.sperrHinweis = { message: 'Zu viele überfällig', query: 'B-1', art: 'leser' };
		const screen = render(AbholfachDialog);
		void erzeugeAbholfachHinweis()([anna]);
		await tick();
		expect(screen.queryByRole('dialog', FENSTER)).not.toBeNull();

		uiStore.activeTab = 'kiosk';
		await tick();
		expect(screen.queryByRole('dialog', FENSTER), 'an der Theke steht ihre Rückfrage').toBeNull();
	});

	// Beide lägen auf derselben Ebene: Zu sehen wäre die Rückfrage, Escape schlösse den Hinweis darunter.
	it('wartet, solange eine Rückfrage steht', async () => {
		render(AbholfachDialog);
		const screen = render(BestaetigungsDialog);
		const antwort = bestaetigen({ titel: 'Titel löschen?' });
		void erzeugeAbholfachHinweis()([anna]);
		await tick();

		expect(screen.getAllByRole('dialog')).toEqual([
			screen.getByRole('dialog', { name: 'Titel löschen?' })
		]);
		await fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' });

		expect(await antwort).toBe(false);
		expect(screen.getByRole('dialog', FENSTER).textContent).toContain('B-7 · für Anna Warte, 07B');
	});
});
