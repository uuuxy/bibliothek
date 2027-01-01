import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	loeschenBestaetigen: vi.fn(async () => true),
	nichtGespeichert: vi.fn(async () => false)
}));

// Der Verlassen-Schutz der Seite fragt, was das Fenster hier meldet.
const gemeldet = vi.hoisted(() => {
	/** @type {Array<() => boolean>} */
	const liste = [];
	return { liste };
});
vi.mock('../../stores/verlassenSchutz.svelte.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	meldeFormular: (/** @type {() => boolean} */ f) => gemeldet.liste.push(f)
}));
const ungespeichert = () => gemeldet.liste.at(-1)?.();

import { loeschenBestaetigen, nichtGespeichert } from '../../stores/bestaetigung.svelte.js';
import { tippe } from '../../utils/scanTippen.js';
import Lieferanten from './Lieferanten.svelte';

// Ein Lieferant wird im Fenster angelegt und geändert, wie ein Benutzer. Scheitert es, bleibt das
// Fenster mit den Eingaben stehen; den Grund wirft der Store (bestellStore.test.js).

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
	return render(Lieferanten, {
		suppliers: [],
		onAddSupplier: vi.fn(async () => {}),
		onEditSupplier: vi.fn(async () => {}),
		onRemoveSupplier: vi.fn(),
		...props
	});
}

/** Das offene Fenster mit seinen Feldern. @param {ReturnType<typeof baue>} ansicht @param {string} name */
function fenster(ansicht, name) {
	const innen = within(ansicht.getByRole('dialog', { name }));
	const feld = (/** @type {string} */ etikett) =>
		/** @type {HTMLInputElement} */ (innen.getByLabelText(etikett));
	return {
		...innen,
		feld,
		fuelle: (/** @type {string} */ etikett, /** @type {string} */ value) =>
			fireEvent.input(feld(etikett), { target: { value } }),
		klicke: (/** @type {string} */ knopf) =>
			fireEvent.click(innen.getByRole('button', { name: knopf }))
	};
}

/** @param {ReturnType<typeof baue>} ansicht */
async function oeffneAnlegen(ansicht) {
	await fireEvent.click(ansicht.getByRole('button', { name: 'Lieferant anlegen' }));
	return fenster(ansicht, 'Lieferant anlegen');
}

/** @param {ReturnType<typeof baue>} ansicht @param {string} [name] */
async function oeffneBearbeiten(ansicht, name = LIEFERANT.name) {
	await fireEvent.click(ansicht.getByRole('button', { name: `Lieferant ${name} bearbeiten` }));
	return fenster(ansicht, 'Lieferant bearbeiten');
}

/** @param {ReturnType<typeof fenster>} f */
async function fuelleNeuenLieferanten(f) {
	await f.fuelle('Name*', 'Buchhandlung Neu');
	await f.fuelle('E-Mail*', 'neu@example.org');
	await f.fuelle('Kundennummer*', 'K-9');
}

/** Eine Antwort, die erst kommt, wenn der Test sie gibt. */
function spaeteAntwort() {
	/** @type {(wert?: unknown) => void} */
	let fertig = () => {};
	const ruf = vi.fn(() => new Promise((aufloesen) => (fertig = aufloesen)));
	return { ruf, antworte: () => fertig() };
}

beforeEach(() => {
	vi.mocked(nichtGespeichert).mockClear();
});

describe('Lieferanten: Anlegen', () => {
	it('behält die Eingabe, wenn das Anlegen scheitert, und schließt nach dem Anlegen', async () => {
		const onAddSupplier = vi
			.fn()
			.mockRejectedValueOnce(new Error('abgelehnt'))
			.mockResolvedValueOnce(undefined);
		const ansicht = baue({ onAddSupplier });
		const f = await oeffneAnlegen(ansicht);
		await fuelleNeuenLieferanten(f);

		await f.klicke('Anlegen');
		await waitFor(() =>
			expect(nichtGespeichert).toHaveBeenCalledWith('abgelehnt', 'Nicht angelegt')
		);
		expect(f.feld('Name*').value, 'abgelehnt: die Eingabe bleibt').toBe('Buchhandlung Neu');

		await f.klicke('Anlegen');
		await waitFor(() => expect(ansicht.queryByRole('dialog')).toBeNull());
		expect(onAddSupplier).toHaveBeenCalledTimes(2);
		expect((await oeffneAnlegen(ansicht)).feld('Name*').value, 'neu geöffnet: leer').toBe('');
	});

	// Die Sätze stehen auf den üblichen Vorgaben; ein geänderter Satz geht so an den Server.
	it('schickt alle Angaben, auch einen geänderten Nachlass', async () => {
		const onAddSupplier = vi.fn(async () => {});
		const ansicht = baue({ onAddSupplier });
		const f = await oeffneAnlegen(ansicht);
		await fuelleNeuenLieferanten(f);
		expect(f.feld('Nachlass Lernmittel*').value).toBe('12');
		expect(f.feld('Nachlass Schülerbücherei*').value).toBe('10');

		await f.fuelle('Nachlass Lernmittel*', '15');
		// Auch der Text neben dem Schalter schaltet ihn.
		await fireEvent.click(f.getByText('Hauptlieferant der Schule'));
		await f.klicke('Anlegen');
		expect(onAddSupplier.mock.calls).toEqual([
			[
				{
					name: 'Buchhandlung Neu',
					email: 'neu@example.org',
					customerNumber: 'K-9',
					ist_hauptlieferant: true,
					kundennummer_schultraeger: '',
					nachlass_land: 15,
					nachlass_schultraeger: 10
				}
			]
		]);
	});

	it('nennt beim Klick alles auf einmal, was fehlt, und schickt nichts', async () => {
		const onAddSupplier = vi.fn();
		const ansicht = baue({ onAddSupplier });
		const f = await oeffneAnlegen(ansicht);
		const rot = () => f.queryAllByLabelText(/./, { selector: '[aria-invalid="true"]' });
		await f.fuelle('Nachlass Lernmittel*', '12,5');
		await f.fuelle('Nachlass Schülerbücherei*', '');
		expect([...f.queryAllByText(/^Bitte /), ...rot()], 'vor dem Klick mahnt kein Feld').toEqual([]);
		await f.klicke('Anlegen');

		for (const satz of [
			'Bitte einen Namen eintragen',
			'Bitte die E-Mail-Adresse eintragen',
			'Bitte die Kundennummer eintragen'
		]) {
			expect(f.getByText(satz)).toBeTruthy();
		}
		expect(f.getAllByText('Bitte eine ganze Zahl von 0 bis 100 eintragen')).toHaveLength(2);
		expect(rot()).toHaveLength(5);
		await waitFor(() => expect(document.activeElement).toBe(f.feld('Name*')));

		await fuelleNeuenLieferanten(f);
		await f.fuelle('Nachlass Lernmittel*', '12');
		await f.fuelle('Nachlass Schülerbücherei*', '10');
		await f.fuelle('E-Mail*', 'buchhandlung.example');
		await f.klicke('Anlegen');
		expect(f.getByText('Das ist keine E-Mail-Adresse')).toBeTruthy();
		expect(rot()).toEqual([f.feld('E-Mail*')]);
		await waitFor(() => expect(document.activeElement).toBe(f.feld('E-Mail*')));
		expect(onAddSupplier).not.toHaveBeenCalled();
	});

	it('schickt einen zweiten Klick nicht, solange das Anlegen läuft', async () => {
		const { ruf, antworte } = spaeteAntwort();
		const ansicht = baue({ onAddSupplier: ruf });
		const f = await oeffneAnlegen(ansicht);
		await fuelleNeuenLieferanten(f);

		await f.klicke('Anlegen');
		const laeuft = f.getByRole('button', { name: 'Wird gespeichert …' });
		expect(laeuft.hasAttribute('disabled')).toBe(true);
		await fireEvent.submit(/** @type {HTMLFormElement} */ (laeuft.closest('form')));
		expect(ruf).toHaveBeenCalledTimes(1);

		antworte();
		await waitFor(() => expect(ansicht.queryByRole('dialog')).toBeNull());
	});

	// Ohne die Liste ist nicht zu sehen, ob es den Händler schon gibt.
	it('bietet das Anlegen nicht an, wenn die Liste nicht kam', () => {
		const ansicht = baue({ ladefehler: 'Die Datenbank antwortet nicht' });
		expect(ansicht.queryByRole('button', { name: 'Lieferant anlegen' })).toBeNull();
	});
});

describe('Lieferanten: Laden', () => {
	// Bis die erste Antwort da ist, weiß niemand, ob es Lieferanten gibt.
	it('behauptet vor der ersten Antwort nicht, es gebe keine, und bietet das Anlegen noch nicht an', async () => {
		const ansicht = baue({ laedt: true });
		expect(ansicht.getByRole('progressbar', { name: 'Lieferanten laden' })).toBeTruthy();
		expect(ansicht.queryByText('Keine Lieferanten angelegt')).toBeNull();
		expect(ansicht.queryByRole('button', { name: 'Lieferant anlegen' })).toBeNull();

		await ansicht.rerender({ laedt: false });
		expect(ansicht.getByText('Keine Lieferanten angelegt')).toBeTruthy();
		expect(ansicht.getByRole('button', { name: 'Lieferant anlegen' })).toBeTruthy();
	});

	it('lässt eine Liste von vorhin stehen, solange sie neu geladen wird', () => {
		const ansicht = baue({ laedt: true, suppliers: [LIEFERANT] });
		expect(ansicht.getByText(LIEFERANT.name)).toBeTruthy();
		expect(ansicht.queryByRole('progressbar', { name: 'Lieferanten laden' })).toBeNull();
	});
});

describe('Lieferanten: Bearbeiten', () => {
	it('schickt nur das Geänderte und lässt das Fenster offen, wenn es scheitert', async () => {
		const onEditSupplier = vi.fn().mockRejectedValueOnce(new Error('abgelehnt'));
		const ansicht = baue({ suppliers: [LIEFERANT], onEditSupplier });
		const f = await oeffneBearbeiten(ansicht);
		await f.fuelle('Name*', 'Buchhandlung Umbenannt');
		await f.klicke('Speichern');

		await waitFor(() =>
			expect(nichtGespeichert).toHaveBeenCalledWith('abgelehnt', 'Nicht gespeichert')
		);
		expect(onEditSupplier).toHaveBeenCalledWith('s1', { name: 'Buchhandlung Umbenannt' });
		expect(f.feld('Name*').value).toBe('Buchhandlung Umbenannt');
	});

	it('schickt einen leeren oder krummen Nachlass nicht und sagt am Feld, was fehlt', async () => {
		const onEditSupplier = vi.fn(async () => {});
		const ansicht = baue({ suppliers: [LIEFERANT], onEditSupplier });
		const f = await oeffneBearbeiten(ansicht);

		for (const wert of ['', '12.5', '101']) {
			await f.fuelle('Nachlass Lernmittel*', wert);
			await f.klicke('Speichern');
			expect(onEditSupplier, `Eingabe „${wert}“`).not.toHaveBeenCalled();
			expect(f.getByText('Bitte eine ganze Zahl von 0 bis 100 eintragen')).toBeTruthy();
			await waitFor(() => expect(document.activeElement).toBe(f.feld('Nachlass Lernmittel*')));
		}

		await f.fuelle('Nachlass Lernmittel*', '0');
		await f.klicke('Speichern');
		expect(onEditSupplier).toHaveBeenCalledWith('s1', { nachlass_land: 0 });
	});

	// Eine alte Adresse, die heute niemand mehr so eintragen könnte, hält die übrigen Angaben nicht auf.
	it('meldet dem Schutz beim Verlassen der Seite nur, was geändert ist', async () => {
		const f = await oeffneBearbeiten(baue({ suppliers: [LIEFERANT] }));
		expect(ungespeichert()).toBe(false);
		await f.fuelle('Name*', 'Buchhandlung Umbenannt');
		expect(ungespeichert()).toBe(true);
		await f.fuelle('Name*', LIEFERANT.name);
		expect(ungespeichert()).toBe(false);
	});

	it('prüft eine ungeänderte Adresse nicht', async () => {
		const onEditSupplier = vi.fn(async () => {});
		const alt = { ...LIEFERANT, email: 'bestellung' };
		const ansicht = baue({ suppliers: [alt], onEditSupplier });
		const f = await oeffneBearbeiten(ansicht);
		await f.fuelle('Kundennummer*', 'K-2');
		await f.klicke('Speichern');
		expect(onEditSupplier).toHaveBeenCalledWith('s1', { customerNumber: 'K-2' });
	});

	// „Abbrechen“ geht auch, solange das Speichern läuft; danach steht womöglich ein anderer offen.
	it('eine späte Antwort schließt nur das Fenster, aus dem sie kam', async () => {
		const { ruf, antworte } = spaeteAntwort();
		const zwei = { ...LIEFERANT, id: 's2', name: 'Verlag Zwei' };
		const ansicht = baue({ suppliers: [LIEFERANT, zwei], onEditSupplier: ruf });

		const erstes = await oeffneBearbeiten(ansicht);
		await erstes.klicke('Speichern');
		await erstes.klicke('Abbrechen');
		const zweites = await oeffneBearbeiten(ansicht, 'Verlag Zwei');
		await zweites.fuelle('Name*', 'Verlag Zwei GmbH');
		antworte();
		await tick();
		await tick();

		expect(ansicht.queryByDisplayValue('Verlag Zwei GmbH'), 'das zweite Fenster').not.toBeNull();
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
		const onAddSupplier = vi.fn(async () => {});
		const ansicht = baue({ onAddSupplier });
		const f = await oeffneAnlegen(ansicht);
		await fuelleNeuenLieferanten(f);
		const feld = f.feld('Kundennummer Schülerbücherei');
		expect(tippe(feld, 'B-00123').defaultPrevented).toBe(true);
		await tick();
		expect(feld.value).toBe('');
		expect(onAddSupplier).not.toHaveBeenCalled();

		tippe(feld, 'K-9000', 120);
		await tick();
		expect(onAddSupplier).toHaveBeenCalledWith(
			expect.objectContaining({ customerNumber: 'K-9', kundennummer_schultraeger: 'K-9000' })
		);
	});
});

// Vorgabe ist die Folge des Servers, der Hauptlieferant zuerst; „Lieferant“ ordnet nach dem
// Namen. Die Liste selbst bleibt, wie sie ist: Das Bestellformular wählt ihren ersten vor.
describe('Lieferanten: Zeile', () => {
	it('nennt die Kundennummer und einen Strich, wenn sie fehlt', () => {
		const { getByText } = baue({
			suppliers: [LIEFERANT, { ...LIEFERANT, id: 's2', name: 'Ohne', customerNumber: '' }]
		});
		expect(getByText('Kd.-Nr. K-1')).toBeTruthy();
		expect(getByText('Kd.-Nr. –')).toBeTruthy();
	});
});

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
