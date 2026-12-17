import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, within } from '@testing-library/svelte';
import { tick } from 'svelte';
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	loeschenBestaetigen: vi.fn(async () => true)
}));

import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import Lieferanten from './Lieferanten.svelte';

// Lehnt der Server einen neuen Lieferanten ab, bleibt die Eingabe zum Berichtigen stehen; eine
// abgelehnte Änderung lässt die Zeile mit den Änderungen offen. Die Meldung zeigt apiFetch,
// der Store gibt den Fehler weiter (bestellStore.test.js).

const LIEFERANT = {
	id: 's1',
	name: 'Buchhandlung Alt',
	email: 'alt@example.org',
	customerNumber: 'K-1',
	kundennummer_schultraeger: '',
	ist_hauptlieferant: false,
	nachlass_land: 12,
	nachlass_schultraeger: 10
};

/** @param {Partial<Record<string, any>>} [props] */
function baue(props = {}) {
	const ansicht = render(Lieferanten, {
		suppliers: [],
		onAddSupplier: vi.fn(),
		onEditSupplier: vi.fn(),
		onRemoveSupplier: vi.fn(),
		...props
	});
	const feld = (/** @type {string} */ etikett) =>
		/** @type {HTMLInputElement} */ (ansicht.getByLabelText(etikett));
	return { ...ansicht, feld };
}

/** @param {ReturnType<typeof baue>} ansicht */
async function fuelleNeuenLieferanten(ansicht) {
	await fireEvent.input(ansicht.feld('Name*'), { target: { value: 'Buchhandlung Neu' } });
	await fireEvent.input(ansicht.feld('E-Mail*'), { target: { value: 'neu@example.org' } });
	await fireEvent.input(ansicht.feld('Kundennummer*'), { target: { value: 'K-9' } });
}

describe('Lieferanten', () => {
	it('behält die Eingabe, wenn das Anlegen scheitert, und leert sie nach dem Anlegen', async () => {
		const onAddSupplier = vi
			.fn()
			.mockRejectedValueOnce(new Error('abgelehnt'))
			.mockResolvedValueOnce(undefined);
		const ansicht = baue({ onAddSupplier });
		await fuelleNeuenLieferanten(ansicht);
		const speichern = ansicht.getByRole('button', { name: 'Lieferanten speichern' });

		await fireEvent.click(speichern);
		await tick();
		expect(onAddSupplier).toHaveBeenCalledTimes(1);
		expect(ansicht.feld('Name*').value, 'abgelehnt: die Eingabe bleibt').toBe('Buchhandlung Neu');

		await fireEvent.click(speichern);
		await tick();
		expect(onAddSupplier).toHaveBeenCalledTimes(2);
		expect(ansicht.feld('Name*').value, 'angelegt: das Formular ist leer').toBe('');
	});

	// Die Sätze stehen auf den üblichen Vorgaben; ein geänderter Satz geht so an den Server, und
	// nach dem Anlegen steht für den nächsten Lieferanten wieder die Vorgabe im Feld.
	it('schickt einen geänderten Nachlass mit und stellt danach die Vorgabe wieder her', async () => {
		const onAddSupplier = vi.fn(async () => {});
		const ansicht = baue({ onAddSupplier });
		await fuelleNeuenLieferanten(ansicht);
		const land = ansicht.feld('Nachlass Lernmittel*');
		expect(land.value).toBe('12');
		expect(ansicht.feld('Nachlass Schülerbücherei*').value).toBe('10');

		await fireEvent.input(land, { target: { value: '15' } });
		await fireEvent.click(ansicht.getByRole('button', { name: 'Lieferanten speichern' }));
		await vi.waitFor(() => expect(land.value).toBe('12'));
		expect(onAddSupplier).toHaveBeenCalledWith(
			expect.objectContaining({ nachlass_land: 15, nachlass_schultraeger: 10 })
		);
	});

	it('schickt einen zweiten Klick nicht, solange das Anlegen läuft', async () => {
		/** @type {(wert?: unknown) => void} */
		let fertig = () => {};
		const onAddSupplier = vi.fn(() => new Promise((aufloesen) => (fertig = aufloesen)));
		const ansicht = baue({ onAddSupplier });
		await fuelleNeuenLieferanten(ansicht);

		await fireEvent.click(ansicht.getByRole('button', { name: 'Lieferanten speichern' }));
		const laeuft = ansicht.getByRole('button', { name: 'Wird gespeichert …' });
		expect(laeuft.hasAttribute('disabled')).toBe(true);
		await fireEvent.submit(/** @type {HTMLFormElement} */ (laeuft.closest('form')));
		expect(onAddSupplier).toHaveBeenCalledTimes(1);

		fertig();
		await tick();
		await tick();
		expect(ansicht.getByRole('button', { name: 'Lieferanten speichern' })).toBeTruthy();
	});

	it('lässt die Zeile offen, wenn die Änderung abgelehnt wird', async () => {
		const onEditSupplier = vi.fn().mockRejectedValueOnce(new Error('abgelehnt'));
		const ansicht = baue({ suppliers: [LIEFERANT], onEditSupplier });

		await fireEvent.click(ansicht.getByRole('button', { name: /bearbeiten/i }));
		const name = /** @type {HTMLInputElement} */ (ansicht.getByDisplayValue('Buchhandlung Alt'));
		await fireEvent.input(name, { target: { value: 'Buchhandlung Umbenannt' } });
		await fireEvent.click(
			ansicht.getByRole('button', { name: 'Änderungen für Lieferant Buchhandlung Alt speichern' })
		);
		await tick();

		expect(onEditSupplier).toHaveBeenCalledWith('s1', { name: 'Buchhandlung Umbenannt' });
		expect(
			ansicht.getByDisplayValue('Buchhandlung Umbenannt'),
			'die Zeile ist noch in Bearbeitung'
		).toBeTruthy();
	});

	it('schickt einen leeren oder krummen Nachlass nicht und sagt am Feld, was fehlt', async () => {
		const onEditSupplier = vi.fn(async () => {});
		const ansicht = baue({ suppliers: [LIEFERANT], onEditSupplier });
		await fireEvent.click(ansicht.getByRole('button', { name: /bearbeiten/i }));
		const zeile = within(
			/** @type {HTMLElement} */ (ansicht.container.querySelector('tr[aria-selected="true"]'))
		);
		const land = /** @type {HTMLInputElement} */ (zeile.getByLabelText('Nachlass Lernmittel*'));
		const speichern = zeile.getByRole('button', { name: /speichern/ });

		for (const wert of ['', '12.5', '101']) {
			await fireEvent.input(land, { target: { value: wert } });
			await fireEvent.click(speichern);
			expect(onEditSupplier, `Eingabe „${wert}“`).not.toHaveBeenCalled();
			expect(zeile.getByText('Bitte eine ganze Zahl von 0 bis 100 eintragen')).toBeTruthy();
			expect(document.activeElement).toBe(land);
		}

		await fireEvent.input(land, { target: { value: '0' } });
		await fireEvent.click(speichern);
		expect(onEditSupplier).toHaveBeenCalledWith('s1', { nachlass_land: 0 });
	});

	// „Abbrechen“ geht auch, solange das Speichern läuft; danach steht womöglich eine andere Zeile offen.
	it('eine späte Antwort schließt nur die Zeile, aus der sie kam', async () => {
		/** @type {(wert?: unknown) => void} */
		let fertig = () => {};
		const onEditSupplier = vi.fn(() => new Promise((aufloesen) => (fertig = aufloesen)));
		const zwei = { ...LIEFERANT, id: 's2', name: 'Verlag Zwei' };
		const ansicht = baue({ suppliers: [LIEFERANT, zwei], onEditSupplier });
		const klicke = (/** @type {string} */ name) =>
			fireEvent.click(ansicht.getByRole('button', { name }));

		await klicke('Lieferant Buchhandlung Alt bearbeiten');
		await klicke('Änderungen für Lieferant Buchhandlung Alt speichern');
		await klicke('Änderungen für Lieferant Buchhandlung Alt abbrechen');
		await klicke('Lieferant Verlag Zwei bearbeiten');
		await fireEvent.input(ansicht.getByDisplayValue('Verlag Zwei'), {
			target: { value: 'Verlag Zwei GmbH' }
		});
		fertig();
		await tick();
		await tick();

		expect(ansicht.queryByDisplayValue('Verlag Zwei GmbH'), 'die zweite Zeile').not.toBeNull();
	});
});

// Ein zweiter Klick auf „Löschen" vor der Antwort schickte ein zweites DELETE, und nach dem
// Löschen stand „Lieferant nicht gefunden", in Chromium, Firefox und WebKit.
describe('Lieferanten: Löschen', () => {
	it('schickt einen zweiten Klick nicht, solange das Löschen läuft', async () => {
		/** @type {(wert?: unknown) => void} */
		let fertig = () => {};
		const onRemoveSupplier = vi.fn(() => new Promise((aufloesen) => (fertig = aufloesen)));
		const ansicht = baue({ suppliers: [LIEFERANT], onRemoveSupplier });
		const knopf = ansicht.getByRole('button', { name: 'Lieferant Buchhandlung Alt löschen' });

		await fireEvent.click(knopf);
		expect(knopf.hasAttribute('disabled'), 'gesperrt, solange das Löschen läuft').toBe(true);
		await fireEvent.click(knopf);
		expect(onRemoveSupplier, 'ein zweites DELETE vor der Antwort').toHaveBeenCalledTimes(1);

		fertig();
		await tick();
		await tick();
		expect(knopf.hasAttribute('disabled')).toBe(false);
	});

	// „Löschen" steht neben „Bearbeiten", und nichts nimmt es zurück: Erst die Rückfrage mit dem
	// Namen, und „Abbrechen" lässt den Lieferanten stehen.
	it('fragt vorher und löscht nach „Abbrechen" nicht', async () => {
		const onRemoveSupplier = vi.fn(async () => {});
		const ansicht = baue({ suppliers: [LIEFERANT], onRemoveSupplier });
		const knopf = ansicht.getByRole('button', { name: 'Lieferant Buchhandlung Alt löschen' });

		vi.mocked(loeschenBestaetigen).mockResolvedValueOnce(false);
		await fireEvent.click(knopf);
		await tick();
		expect(loeschenBestaetigen).toHaveBeenCalledWith(
			'Lieferant „Buchhandlung Alt“ löschen?',
			expect.stringContaining('Frühere Bestellungen behalten ihre Angaben')
		);
		expect(onRemoveSupplier).not.toHaveBeenCalled();

		await fireEvent.click(knopf);
		await vi.waitFor(() => expect(onRemoveSupplier).toHaveBeenCalledWith('s1'));
	});
});

// Ein Handscanner tippt in das Feld mit dem Fokus und endet mit Enter: Sind die Pflichtfelder
// gefüllt, legte das den Lieferanten mit der Nummer des Buchs als Kundennummer an.
describe('Lieferanten: Scan', () => {
	it('ein Scan in die zweite Kundennummer legt nichts an und lässt das Feld, wie es war', async () => {
		const onAddSupplier = vi.fn();
		const ansicht = baue({ onAddSupplier });
		await fuelleNeuenLieferanten(ansicht);
		const feld = ansicht.feld('Kundennummer Schülerbücherei');
		expect(tippe(feld, 'B-00123').defaultPrevented).toBe(true);
		await tick();
		expect(feld.value).toBe('');
		expect(onAddSupplier).not.toHaveBeenCalled();

		tippe(feld, 'K-9000', 120);
		await tick();
		expect(onAddSupplier.mock.calls[0][0]).toEqual({
			name: 'Buchhandlung Neu',
			email: 'neu@example.org',
			customerNumber: 'K-9',
			ist_hauptlieferant: false,
			kundennummer_schultraeger: 'K-9000',
			nachlass_land: 12,
			nachlass_schultraeger: 10
		});
	});
});

// Vorgabe ist die Folge des Servers, der Hauptlieferant zuerst; „Lieferant“ ordnet nach dem
// Namen. Die Liste selbst bleibt, wie sie ist: Das Bestellformular wählt ihren ersten vor.
describe('Lieferanten: Sortieren', () => {
	it('ordnet nach dem Namen, ohne die Liste des Stores umzustellen', async () => {
		const suppliers = [
			{ ...LIEFERANT, id: 's1', name: 'Zebra Buch', ist_hauptlieferant: true },
			{ ...LIEFERANT, id: 's2', name: 'Alpha Buch' }
		];
		const ansicht = baue({ suppliers });
		const folge = () =>
			ansicht
				.getAllByRole('row')
				.slice(1)
				.map((z) => (z.textContent?.includes('Zebra') ? 'Zebra' : 'Alpha'))
				.join(' ');

		expect(folge()).toBe('Zebra Alpha');
		await fireEvent.click(ansicht.getByRole('button', { name: 'Nach Lieferant sortieren' }));
		expect(folge()).toBe('Alpha Zebra');
		await fireEvent.click(
			ansicht.getByRole('button', { name: 'Nach Lieferant absteigend sortieren' })
		);
		expect(folge()).toBe('Zebra Alpha');
		expect(suppliers.map((s) => s.id)).toEqual(['s1', 's2']);
		expect(ansicht.queryByRole('button', { name: /Nach Kontakt/ })).toBeNull();
	});
});
