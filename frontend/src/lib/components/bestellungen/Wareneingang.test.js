import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';

const leitung = vi.hoisted(() => ({
	/** @type {Map<string, Set<() => void>>} */
	hoerer: new Map(),
	/** @param {string} name */
	sende(name) {
		for (const holeNeu of this.hoerer.get(name) ?? []) holeNeu();
	}
}));
vi.mock('../../liveEvents.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	abonniereNeuladen: (/** @type {string} */ name, /** @type {() => void} */ holeNeu) => {
		if (!leitung.hoerer.has(name)) leitung.hoerer.set(name, new Set());
		leitung.hoerer.get(name)?.add(holeNeu);
		return () => leitung.hoerer.get(name)?.delete(holeNeu);
	}
}));
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiGet: vi.fn(async () => []),
	apiPost: vi.fn()
}));

import { apiGet, apiPost } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { abholfachStore } from '../../stores/abholfach.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { bestellStore } from '../../stores/bestellStore.svelte.js';
import AbholfachDialog from '../ui/AbholfachDialog.svelte';
import Wareneingang from './Wareneingang.svelte';

const holen = vi.mocked(apiGet);
const offen = { incomingShipments: [], onReceived: vi.fn() };
/** @param {string[]} exemplare @param {object} [stand] */
const gruppe = (exemplare, stand = {}) => ({
	id: 'b1',
	supplierName: 'Händler',
	date: '30.09.2026',
	mit_bestaetigung: true,
	items: [
		{
			titel_id: 't1',
			titel: 'Titel A',
			isbn: '',
			cover_url: '',
			menge: exemplare.length,
			exemplar_ids: exemplare
		}
	],
	...stand
});

// Die Knöpfe stehen nur mit dem Recht receive_deliveries da (wie die Tür es verlangt).
beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
});

describe('Wareneingang: der Zulauf bleibt aktuell', () => {
	beforeEach(() => {
		holen.mockReset();
		holen.mockResolvedValue([]);
		leitung.hoerer.clear();
		bestellStore.incomingShipments = [];
	});

	// Der Stand im Kopf einer Bestellung ändert sich außerhalb dieses Reiters. Das Laden des
	// Bestellwesens gilt 60 Sekunden als frisch; ohne eigenes Laden stünde hier noch „Wartet auf
	// Händler", wenn die Historie die Zusage eben nachgetragen hat.
	it('holt den Zulauf beim Öffnen frisch', async () => {
		const liste = [gruppe([])];
		holen.mockResolvedValue(liste);

		render(Wareneingang, offen);

		expect(holen).toHaveBeenCalledWith('/api/bestellungen/zulauf');
		await vi.waitFor(() => expect(bestellStore.incomingShipments).toEqual(liste));
	});

	// Bestätigt der Händler, während der Reiter offen ist, wechselt der Chip. Die Markierung gehört
	// der laufenden Arbeit und überlebt das Nachladen.
	it('holt den Zulauf neu, wenn bestätigt wird, und die Markierung bleibt', async () => {
		holen.mockResolvedValue([gruppe(['e1', 'e2'])]);
		const screen = render(Wareneingang, { ...offen, incomingShipments: [gruppe(['e1', 'e2'])] });
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Titel A auswählen' }));
		expect(screen.getByText('2 Exemplare ausgewählt')).toBeTruthy();
		const anfragen = holen.mock.calls.length;

		const bestaetigt = [gruppe(['e1', 'e2'], { bestaetigt_am: '2026-10-12T10:00:00Z' })];
		holen.mockResolvedValue(bestaetigt);
		leitung.sende('bestellstand');
		await vi.waitFor(() => expect(bestellStore.incomingShipments).toEqual(bestaetigt));
		await screen.rerender({ incomingShipments: bestellStore.incomingShipments });

		expect(holen.mock.calls).toHaveLength(anfragen + 1);
		expect(screen.getByText('Bestätigt · 12.10.')).toBeTruthy();
		expect(screen.getByText('2 Exemplare ausgewählt')).toBeTruthy();
		expect(screen.getByRole('checkbox', { name: 'Titel A auswählen' })).toHaveProperty(
			'checked',
			true
		);
	});

	// Hat ein anderer Arbeitsplatz eingebucht, fällt das Exemplar beim Nachladen aus der Liste. Die
	// Leiste nennte sonst eine Zahl, die man nirgends sieht, und „Alle auswählen" zählte falsch.
	it('was aus der Liste fällt, bleibt nicht markiert', async () => {
		const screen = render(Wareneingang, { ...offen, incomingShipments: [gruppe(['e1', 'e2'])] });
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Titel A auswählen' }));

		await screen.rerender({ incomingShipments: [gruppe(['e1'])] });
		expect(screen.getByText('1 Exemplar ausgewählt')).toBeTruthy();

		await screen.rerender({ incomingShipments: [] });
		expect(screen.queryByText(/ausgewählt/)).toBeNull();
	});

	// Bucht ein anderer Platz die Zeile ein, auf der der Fokus steht, fällt er auf den Anfang des Inhalts
	// und nicht vor die Navigation. Auf die Zeile darunter darf er nicht: Die Leertaste markierte sie.
	it('fällt die Zeile mit dem Fokus aus der Liste, rückt er auf den Anfang des Inhalts', async () => {
		const anfang = document.createElement('main');
		anfang.id = 'hauptinhalt';
		anfang.tabIndex = -1;
		document.body.append(anfang);
		try {
			const screen = render(Wareneingang, { ...offen, incomingShipments: [gruppe(['e1', 'e2'])] });
			screen.getByRole('checkbox', { name: 'Titel A auswählen' }).focus();

			await screen.rerender({ incomingShipments: [] });

			expect(document.activeElement).toBe(anfang);
		} finally {
			anfang.remove();
		}
	});

	// Danach holt die Leitung nach (liveEvents.js); die Ansicht sagt ihr, ob die Antwort kam.
	it('meldet der Leitung, ob die Antwort kam', async () => {
		render(Wareneingang, offen);
		const holeNeu = () => [...(leitung.hoerer.get('bestellstand') ?? [])][0]();

		expect(await holeNeu()).toBe(true);

		holen.mockRejectedValue(new Error('Server nicht erreichbar'));
		expect(await holeNeu()).toBe(false);
	});

	it('hört nach dem Schließen des Reiters nicht mehr zu', () => {
		const screen = render(Wareneingang, offen);
		expect(leitung.hoerer.get('bestellstand')?.size).toBe(1);

		screen.unmount();

		expect(leitung.hoerer.get('bestellstand')?.size).toBe(0);
	});
});

// Wartet jemand auf den Titel, bedient der Server die Vormerkung beim Einbuchen. Welche Exemplare ins
// Abholfach gehören, steht da, bis es jemand gelesen hat; erst dann wechselt die Ansicht, deren Meldung
// jede Meldung von hier ersetzte.
describe('Wareneingang: vorgemerkte Exemplare', () => {
	beforeEach(() => abholfachStore.verwirf());

	const frei = { barcode_id: 'B-9', titel: 'Titel A' };
	const vorgemerkt = [
		{ barcode_id: 'B-7', titel: 'Titel A', abholfach: 'Anna Warte, 07B' },
		{ barcode_id: 'B-8', titel: 'Titel A', abholfach: 'Ben Warte, 07C' }
	];
	// Was danach ein Etikett braucht, nennt der Server; früher Eingebuchtes steht mit darin.
	const etikettenOffen = [{ barcode_id: 'B-1', titel: 'Titel davor' }, frei];

	/** @param {any[] | Promise<any[]>} eingebucht */
	async function bucheEin(eingebucht) {
		const onReceived = vi.fn(() => snackbars.addToast('Eingebucht.', 'success'));
		holen.mockResolvedValue([gruppe(['e1'])]);
		vi.mocked(apiPost).mockImplementation(async () => ({
			received_items: await eingebucht,
			etiketten_offen: etikettenOffen
		}));
		// Der Dialog hängt in App.svelte, neben der Ansicht.
		render(AbholfachDialog);
		const screen = render(Wareneingang, { onReceived, incomingShipments: [gruppe(['e1'])] });
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Titel A auswählen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Einbuchen' }));
		return { screen, onReceived };
	}

	it('nennt jedes Exemplar, das ins Abholfach gehört, bis es jemand gelesen hat', async () => {
		const items = [vorgemerkt[0], frei, vorgemerkt[1]];
		const { screen, onReceived } = await bucheEin(items);
		const dialog = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		expect(dialog.textContent?.replace(/\s+/g, ' ')).toContain(
			'2 Exemplare sind vorgemerkt und gehören nicht ins Regal'
		);
		expect(screen.getAllByText('Titel A', { selector: 'li p' })).toHaveLength(2);
		expect(dialog.textContent).toContain('B-7 · für Anna Warte, 07B');
		expect(dialog.textContent).toContain('B-8 · für Ben Warte, 07C');
		expect(dialog.textContent).not.toContain('B-9');
		expect(onReceived).not.toHaveBeenCalled();
		// Eingebucht ist eingebucht: Ausgewählt ist danach nichts mehr.
		expect(screen.queryByRole('button', { name: 'Einbuchen' })).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Verstanden' }));
		expect(onReceived).toHaveBeenCalledOnce();
		expect(onReceived).toHaveBeenCalledWith(etikettenOffen);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('geht auch mit Escape zu', async () => {
		const { screen, onReceived } = await bucheEin([vorgemerkt[0]]);
		await fireEvent.keyDown(await screen.findByRole('dialog'), { key: 'Escape' });
		expect(onReceived).toHaveBeenCalledWith(etikettenOffen);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('nennt ein einzelnes in der Einzahl', async () => {
		const { screen } = await bucheEin([vorgemerkt[0]]);
		const dialog = await screen.findByRole('dialog');
		expect(dialog.textContent?.replace(/\s+/g, ' ')).toContain(
			'1 Exemplar ist vorgemerkt und gehört nicht ins Regal'
		);
	});

	it('nennt sie auch, wenn der Reiter inzwischen zu ist', async () => {
		/** @type {(antwort: any) => void} */
		let gib = () => {};
		const { screen } = await bucheEin(new Promise((ja) => (gib = ja)));
		screen.unmount();

		gib([vorgemerkt[0]]);

		const dialog = await screen.findByRole('dialog', { name: 'Ins Abholfach legen' });
		expect(dialog.textContent).toContain('B-7 · für Anna Warte, 07B');
	});

	it('fragt nichts, wenn niemand wartet', async () => {
		const { screen, onReceived } = await bucheEin([frei]);
		await vi.waitFor(() => expect(onReceived).toHaveBeenCalledWith(etikettenOffen));
		expect(screen.queryByRole('dialog')).toBeNull();
	});
});

// Ohne das Recht receive_deliveries lehnt die Tür das Einbuchen mit 403 ab; der Knopf steht nicht
// da. Das Recht zu bestellen reicht dafür nicht.
describe('Wareneingang: ohne Recht einzubuchen', () => {
	for (const permissions of [['view_orders'], ['view_orders', 'create_orders']]) {
		it(`lässt mit ${permissions.join(' und ')} markieren, zeigt aber kein „Einbuchen“`, async () => {
			authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
			holen.mockResolvedValue([gruppe(['e1'])]);
			const screen = render(Wareneingang, { ...offen, incomingShipments: [gruppe(['e1'])] });
			await fireEvent.click(screen.getByRole('checkbox', { name: 'Titel A auswählen' }));
			expect(screen.getByText('1 Exemplar ausgewählt')).toBeTruthy();
			expect(screen.queryByRole('button', { name: 'Einbuchen' })).toBeNull();
		});
	}

	it('zeigt „Einbuchen“ mit receive_deliveries ohne create_orders', async () => {
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['view_orders', 'receive_deliveries']
		});
		holen.mockResolvedValue([gruppe(['e1'])]);
		const screen = render(Wareneingang, { ...offen, incomingShipments: [gruppe(['e1'])] });
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Titel A auswählen' }));
		expect(screen.getByRole('button', { name: 'Einbuchen' })).toBeTruthy();
	});
});
