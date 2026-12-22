import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, within } from '@testing-library/svelte';

vi.mock('../../stores/bestellStore.svelte.js', () => ({
	bestellStore: { preiseErfassen: true }
}));

import BestellHistorieKopf from './BestellHistorieKopf.svelte';

// Der Kopf der Bestellhistorie zeigt, woraus die Gesamtzahl besteht (#596): Für das
// Schulamt zählt der Landes-Anteil, für den Schulträger seiner. Und er trägt den Filter,
// mit dem sich die Liste auf einen Topf einengen lässt — auch auf die Alt-Bestellungen
// ohne Zuordnung, die einzige Stelle, an der man sie zum Nachtragen findet.

const euro = (/** @type {number} */ n) => `${n.toFixed(2).replace('.', ',')} €`;
const topfName = (/** @type {string} */ w) =>
	({ land: 'Lernmittelfreiheit', schultraeger: 'Schülerbücherei' })[w] ?? 'ohne Zuordnung';

const basis = {
	mailsGescheitert: 0,
	offeneBestaetigungen: 0,
	standBekannt: true,
	jahr: 2026,
	betragImJahr: 255.5,
	exemplareImJahr: 57,
	zeigeKennzahlen: true,
	mittel: '',
	mittelFilter: [
		{ value: '', label: 'Alle Töpfe' },
		{ value: 'land', label: 'Lernmittelfreiheit · Land' },
		{ value: 'schultraeger', label: 'Schülerbücherei · Schulträger' }
	],
	euro,
	topfName,
	onFilterWechsel: () => {}
};

describe('BestellHistorieKopf', () => {
	// Die Zahl sinkt ohne Zutun, wenn der Händler bestätigt. Ein Bildschirmleser liest nur vor, was
	// in einer Region dazukommt, die schon dastand; ein bloßes Verschwinden der Zeile bliebe stumm.
	it('liest vor, wenn die Zahl der wartenden Bestellungen sinkt, auch auf null', async () => {
		const screen = render(BestellHistorieKopf, {
			...basis,
			offeneBestaetigungen: 2,
			aufteilung: []
		});
		const region = screen.container.querySelector('[aria-live="polite"]');
		expect(region?.textContent).toContain('2 Bestellungen warten noch');

		await screen.rerender({ offeneBestaetigungen: 1 });
		expect(screen.container.querySelector('[aria-live="polite"]')).toBe(region);
		expect(region?.textContent).toContain('1 Bestellung wartet noch');

		await screen.rerender({ offeneBestaetigungen: 0 });
		expect(screen.container.querySelector('[aria-live="polite"]')).toBe(region);
		expect(region?.textContent?.trim()).toBe(
			'Keine Bestellung wartet auf die Bestätigung des Händlers'
		);
		expect(region?.querySelector('.sr-only')).toBeTruthy();
	});

	// Auf den Händler wartet niemand, der ihn nicht erreicht hat: Beide Sätze stehen für sich.
	it('nennt die nicht rausgegangene Mail neben den wartenden Bestellungen', async () => {
		const screen = render(BestellHistorieKopf, {
			...basis,
			mailsGescheitert: 1,
			offeneBestaetigungen: 1,
			aufteilung: []
		});
		const region = screen.container.querySelector('[aria-live="polite"]');
		expect(
			[...(region?.querySelectorAll('p') ?? [])].map((p) => p.lastChild?.textContent?.trim())
		).toEqual([
			'1 Bestellmail ist nicht rausgegangen',
			'1 Bestellung wartet noch auf die Bestätigung des Händlers'
		]);

		await screen.rerender({ mailsGescheitert: 2, offeneBestaetigungen: 0 });
		expect(region?.textContent).toContain('2 Bestellmails sind nicht rausgegangen');
	});

	// Scheitert der Abruf oder läuft er noch, wartet vielleicht eine Bestellung.
	it('sagt nichts über wartende Bestellungen, solange der Stand nicht bekannt ist', async () => {
		const screen = render(BestellHistorieKopf, { ...basis, standBekannt: false, aufteilung: [] });
		const region = screen.container.querySelector('[aria-live="polite"]');
		expect(region?.textContent?.trim()).toBe('');

		await screen.rerender({ standBekannt: true });
		expect(screen.container.querySelector('[aria-live="polite"]')).toBe(region);
		expect(region?.textContent).toContain('Keine Bestellung wartet');
	});

	it('zeigt die Aufteilung auf die Töpfe unter der Gesamtsumme', () => {
		const screen = render(BestellHistorieKopf, {
			...basis,
			aufteilung: [
				{
					mittel: 'land',
					gesamt: 2,
					anzahl_im_jahr: 2,
					betrag_im_jahr: 200,
					exemplare_im_jahr: 50
				},
				{ mittel: '', gesamt: 1, anzahl_im_jahr: 1, betrag_im_jahr: 10, exemplare_im_jahr: 2 }
			]
		});

		expect(screen.getByText('255,50 €')).toBeTruthy();
		expect(screen.getByText(/Lernmittelfreiheit:/)).toBeTruthy();
		expect(screen.getByText('200,00 €')).toBeTruthy();
		expect(screen.getByText(/ohne Zuordnung:/)).toBeTruthy();
	});

	// Bei nur einem Topf sagt die Aufteilung nichts, was die Zeile darüber nicht schon
	// sagt — dann bleibt sie weg.
	it('schweigt, wenn alles aus einem Topf kommt', () => {
		const screen = render(BestellHistorieKopf, {
			...basis,
			aufteilung: [
				{
					mittel: 'land',
					gesamt: 3,
					anzahl_im_jahr: 3,
					betrag_im_jahr: 255.5,
					exemplare_im_jahr: 57
				}
			]
		});

		expect(screen.queryByText(/Lernmittelfreiheit:/)).toBeNull();
	});

	// Das Geld der Töpfe gilt je Haushaltsjahr, und das ist das Kalenderjahr: Die Zahl nennt ihr
	// Jahr, damit niemand sie für die Summe aller Jahre hält.
	it('nennt das Jahr, für das die Zahl gilt', () => {
		const screen = render(BestellHistorieKopf, { ...basis, aufteilung: [] });

		expect(screen.getByText('Ausgaben 2026')).toBeTruthy();
		expect(screen.getByText('255,50 €')).toBeTruthy();
	});

	// Filter-Chips wie im Bestandsbuch: je Topf ein Chip, die Töpfe aus dem Filter, den die Seite
	// übergibt. Alle aus heißt kein Filter, deshalb gibt es keinen Chip „Alle Töpfe".
	it('bietet je Topf einen Chip an', () => {
		const screen = render(BestellHistorieKopf, { ...basis, aufteilung: [] });
		const chips = within(screen.getByRole('group', { name: 'Nach Topf filtern' }));

		expect(chips.getAllByRole('button').map((b) => b.textContent?.trim())).toEqual([
			'Lernmittelfreiheit · Land',
			'Schülerbücherei · Schulträger'
		]);
	});

	// Jede Wahl lädt die Liste neu, weil am Server gefiltert wird; ein zweiter Klick hebt sie auf.
	it('filtert mit einem Chip und hebt den Filter mit einem zweiten Klick auf', async () => {
		const onFilterWechsel = vi.fn();
		const screen = render(BestellHistorieKopf, { ...basis, aufteilung: [], onFilterWechsel });
		const land = screen.getByRole('button', { name: 'Lernmittelfreiheit · Land' });

		await fireEvent.click(land);
		expect(land.getAttribute('aria-pressed')).toBe('true');
		expect(onFilterWechsel).toHaveBeenCalledTimes(1);

		await fireEvent.click(land);
		expect(land.getAttribute('aria-pressed')).toBe('false');
		expect(onFilterWechsel).toHaveBeenCalledTimes(2);
	});
});
