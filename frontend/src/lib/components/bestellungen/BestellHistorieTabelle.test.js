import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import BestellHistorieTabelle from './BestellHistorieTabelle.svelte';
import { beginneBestellungenVorn } from '../../../inventur/lib/store.svelte.js';

// Listen liegen flach auf der Seite (docs/ARCHITEKTUR.md, Flächen und Form): Ein Rahmen machte die
// Bestellhistorie zur Karte, als einzige Tabelle des Programms.
describe('BestellHistorieTabelle', () => {
	it('liegt ohne Rahmen auf der Seite', () => {
		const screen = render(BestellHistorieTabelle, {
			bestellungen: [],
			euro: (/** @type {number} */ n) => `${n} €`,
			datum: (/** @type {string} */ d) => d,
			onOeffnen: vi.fn()
		});
		const tabelle = screen.getByRole('table', { name: 'Bestellhistorie' });
		/** @type {string[]} */
		const rahmen = [];
		for (let el = tabelle.parentElement; el && el !== screen.container; el = el.parentElement) {
			rahmen.push(...[...el.classList].filter((k) => k === 'border' || k.startsWith('rounded')));
		}
		expect(rahmen).toEqual([]);
	});
});

// Jeder Kopf ordnet; Vorgabe ist die Reihenfolge des Servers, die neueste Bestellung zuerst.
// „Stand“ zeigt zuerst, was zu tun ist: die gescheiterte Mail, dann die Zusage, die nachzutragen
// ist, dann das Warten auf den Händler.
describe('BestellHistorieTabelle: Sortieren', () => {
	afterEach(() => beginneBestellungenVorn());
	const BESTELLUNGEN = [
		{
			id: 'a',
			bestelldatum: '2026-12-03',
			lieferant_name: 'Zett',
			mittel: 'land',
			mit_bestaetigung: true,
			bestaetigt_am: '2026-12-04',
			anzahl_exemplare: 5,
			gesamtbetrag: 50
		},
		{
			id: 'b',
			bestelldatum: '2026-12-02',
			lieferant_name: 'Alpha',
			mittel: null,
			mail_gescheitert_am: '2026-12-02',
			anzahl_exemplare: 30,
			gesamtbetrag: 10
		},
		{
			id: 'c',
			bestelldatum: '2026-12-01',
			lieferant_name: 'Mitte',
			mittel: 'schultraeger',
			mit_bestaetigung: true,
			anzahl_exemplare: 1,
			gesamtbetrag: 99
		}
	];

	it('nach Stand steht die nachzutragende Zusage vor dem Warten', async () => {
		const stand = (/** @type {string} */ id, /** @type {object} */ felder) => ({
			...BESTELLUNGEN[2],
			id,
			lieferant_name: id,
			...felder
		});
		const screen = render(BestellHistorieTabelle, {
			bestellungen: [
				stand('Ohne', { mit_bestaetigung: false }),
				stand('Bestaetigt', { bestaetigt_am: '2026-12-04', link_nicht_erhalten: true }),
				stand('Wartet', {}),
				stand('Nachtragen', { link_nicht_erhalten: true }),
				stand('Mail', { mail_gescheitert_am: '2026-12-02', link_nicht_erhalten: true })
			],
			euro: (/** @type {number} */ n) => `${n} €`,
			datum: (/** @type {string} */ d) => d,
			onOeffnen: vi.fn()
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Nach Stand sortieren' }));
		expect(
			[...screen.container.querySelectorAll('tbody tr')].map((z) =>
				z.querySelector('td:nth-child(2) span')?.textContent?.trim()
			)
		).toEqual(['Mail', 'Nachtragen', 'Wartet', 'Bestaetigt', 'Ohne']);
	});

	it('ordnet nach der Spalte, auf die geklickt wird', async () => {
		const screen = render(BestellHistorieTabelle, {
			bestellungen: BESTELLUNGEN,
			euro: (/** @type {number} */ n) => `${n} €`,
			datum: (/** @type {string} */ d) => d,
			onOeffnen: vi.fn()
		});
		const folge = () =>
			[...screen.container.querySelectorAll('tbody tr')]
				.map((z) => z.querySelector('td:nth-child(2) span')?.textContent?.trim())
				.join(' ');
		/** @param {string} name */
		const klicke = (name) => fireEvent.click(screen.getByRole('button', { name }));

		expect(folge()).toBe('Zett Alpha Mitte');
		expect(screen.getByRole('columnheader', { name: /Datum/ }).getAttribute('aria-sort')).toBe(
			'descending'
		);
		await klicke('Nach Datum aufsteigend sortieren');
		expect(folge()).toBe('Mitte Alpha Zett');
		await klicke('Nach Lieferant sortieren');
		expect(folge()).toBe('Alpha Mitte Zett');
		await klicke('Nach Topf sortieren');
		expect(folge()).toBe('Zett Alpha Mitte');
		await klicke('Nach Stand sortieren');
		expect(folge()).toBe('Alpha Mitte Zett');
		await klicke('Nach Exemplare sortieren');
		expect(folge()).toBe('Mitte Zett Alpha');
		await klicke('Nach Betrag sortieren');
		expect(folge()).toBe('Alpha Zett Mitte');
		await klicke('Nach Betrag absteigend sortieren');
		expect(folge()).toBe('Mitte Zett Alpha');
	});
});
