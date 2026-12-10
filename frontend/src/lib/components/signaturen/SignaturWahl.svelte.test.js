import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { tick } from 'svelte';

vi.mock('../../apiFetch.js', async (original) => ({
	.../** @type {any} */ (await original()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn() }
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiFetch, apiClient } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import SignaturWahl from './SignaturWahl.svelte';

const apiPost = apiClient.post;
/** Die Antwort des Servers mit diesem Rumpf. @param {any} daten */
const ok = (daten) => /** @type {any} */ ({ ok: true, status: 200, json: async () => daten });

// Das Feld „Signatur“ am Buch und bei der Bestellung: Wer ein Wort tippt, das es als Signatur noch
// nicht gibt, legt sie hier an. Angeboten wird das nur mit edit_books und nur für ein neues Wort;
// sonst stünde dieselbe Signatur zweimal in der Liste.
const BESTAND = [
	{ signatur: 'Kri', name: 'Krimi', titel: 12, exemplare: 20 },
	{ signatur: 'LMF Deu 7', name: '', titel: 3, exemplare: 90 }
];

/** @type {any[]} */
let liste;
/** @param {string[]} rechte */
const melde = (rechte) =>
	(authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: rechte }));

/** Das Feld mit gebundenem Wert, wie Buchmaske und Bestellung es einbauen. */
async function oeffne() {
	const props = $state({ value: '', autor: 'Rahmstorf, Stefan', titel: 'Der Klimawandel' });
	render(SignaturWahl, {
		props: {
			get value() {
				return props.value;
			},
			set value(wert) {
				props.value = wert;
			},
			autor: props.autor,
			titel: props.titel,
			'aria-label': 'Signatur'
		}
	});
	await waitFor(() => expect(apiFetch).toHaveBeenCalled());
	await tick();
	const eingabe = /** @type {HTMLInputElement} */ (screen.getByRole('combobox'));
	return { props, eingabe };
}

/** @param {HTMLInputElement} eingabe @param {string} text */
const tippe = (eingabe, text) => fireEvent.input(eingabe, { target: { value: text } });
const zeilen = () =>
	screen.queryAllByRole('option').map((o) => o.textContent?.replace(/\s+/g, ' ').trim());
const anlegenZeile = () => screen.queryByRole('option', { name: /als neue Signatur anlegen/ });

describe('SignaturWahl', () => {
	const vorher = authStore.currentUser;
	beforeEach(() => {
		vi.clearAllMocks();
		liste = [...BESTAND];
		vi.mocked(apiFetch).mockImplementation(
			async () => /** @type {any} */ ({ ok: true, json: async () => liste })
		);
		melde(['edit_books']);
	});
	afterEach(() => (authStore.currentUser = vorher));

	it('findet eine Signatur über ihren Namen und setzt das Kürzel des Buchs dazu', async () => {
		const { props, eingabe } = await oeffne();
		await tippe(eingabe, 'krimi');
		expect(zeilen()[0]).toBe('Kri · Krimi 12 Titel');
		await fireEvent.click(screen.getByRole('option', { name: /Kri · Krimi/ }));
		expect(props.value).toBe('Kri / Rah');
	});

	it.each([['Kri'], ['kri'], [' Kri '], ['Kri / Abc'], ['LMF Deu 7'], ['']])(
		'bietet für „%s“ kein Anlegen an: Die Signatur gibt es',
		async (text) => {
			const { eingabe } = await oeffne();
			await tippe(eingabe, text);
			expect(anlegenZeile()).toBeNull();
		}
	);

	it('bietet ohne edit_books kein Anlegen an', async () => {
		melde(['create_orders']);
		const { eingabe } = await oeffne();
		await tippe(eingabe, 'Klima');
		expect(anlegenZeile()).toBeNull();
	});

	it('bietet kein Anlegen an, solange die Liste fehlt', async () => {
		liste = [];
		const { eingabe } = await oeffne();
		await tippe(eingabe, 'Klima');
		expect(anlegenZeile()).toBeNull();
	});

	it('legt eine neue Signatur an und trägt sie mit dem Kürzel des Buchs ein', async () => {
		vi.mocked(apiPost).mockImplementation(async (_, daten) => {
			liste = [...BESTAND, { ...daten, titel: 0, exemplare: 0 }];
			return ok(daten);
		});
		const { props, eingabe } = await oeffne();
		await tippe(eingabe, 'Klima');
		expect(zeilen()).toEqual(['„Klima“ als neue Signatur anlegen']);
		await fireEvent.click(/** @type {HTMLElement} */ (anlegenZeile()));

		const kuerzel = /** @type {HTMLInputElement} */ (await screen.findByLabelText(/^Kürzel/));
		expect(kuerzel.value).toBe('Klima');
		expect(screen.getByText('Auf dem Buchrücken steht dann „Klima / Rah“')).toBeTruthy();
		await fireEvent.input(screen.getByLabelText(/^Name/), {
			target: { value: ' Klima und Umwelt ' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Anlegen' }));

		await waitFor(() => expect(props.value).toBe('Klima / Rah'));
		expect(apiPost).toHaveBeenCalledWith('/api/signaturen', {
			signatur: 'Klima',
			name: 'Klima und Umwelt'
		});
		expect(screen.queryByRole('dialog')).toBeNull();
		// Die neue Signatur steht jetzt in den Vorschlägen und lässt sich nicht noch einmal anlegen.
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(2));
		await tippe(eingabe, 'klima');
		expect(zeilen()).toEqual(['Klima · Klima und Umwelt 0 Titel']);
	});

	it('nimmt aus einer ganzen Aufschrift nur die Regaladresse zum Anlegen', async () => {
		const { eingabe } = await oeffne();
		await tippe(eingabe, 'Klima / Rah');
		expect(zeilen()).toEqual(['„Klima“ als neue Signatur anlegen']);
	});

	it('lässt das Feld beim Abbrechen, wie es war', async () => {
		const { props, eingabe } = await oeffne();
		await tippe(eingabe, 'Klima');
		await fireEvent.click(/** @type {HTMLElement} */ (anlegenZeile()));
		await fireEvent.click(await screen.findByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(props.value).toBe('Klima');
		expect(apiPost).not.toHaveBeenCalled();
	});

	// Kommt die Antwort erst nach „Abbrechen“, gibt es die Signatur; ins Feld kommt sie nicht.
	it('lässt das Feld, wenn der Dialog vor der Antwort zuging, und bietet die Signatur an', async () => {
		/** @type {() => void} */
		let fertig = () => {};
		vi.mocked(apiPost).mockImplementation(
			(_, daten) =>
				new Promise((weiter) => {
					fertig = () => {
						liste = [...BESTAND, { ...daten, titel: 0, exemplare: 0 }];
						weiter(ok(daten));
					};
				})
		);
		const { props, eingabe } = await oeffne();
		await tippe(eingabe, 'Klima');
		await fireEvent.click(/** @type {HTMLElement} */ (anlegenZeile()));
		await fireEvent.input(await screen.findByLabelText(/^Name/), { target: { value: 'Klima' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Anlegen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		fertig();
		await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(2));
		expect(props.value).toBe('Klima');
		await tippe(eingabe, 'klima');
		expect(zeilen()).toEqual(['Klima · Klima 0 Titel']);
	});
});
