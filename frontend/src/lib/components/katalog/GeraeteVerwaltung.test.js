import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import GeraeteVerwaltung from './GeraeteVerwaltung.svelte';
import { apiFetch, apiClient } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { nichtGespeichert } from '../../stores/bestaetigung.svelte.js';
import { richteDoppelklickSchutzEin } from '../../utils/doppelklick.js';
import { tippe } from '../../utils/scanTippen.js';
import { serverAntwort } from '../../serverAntwort.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	apiClient: { post: vi.fn(), put: vi.fn() },
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => JSON.parse(await res.text()).error)
}));

vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({
	nichtGespeichert: vi.fn(async () => false)
}));

// „Noch keine Geräte erfasst" heißt: Der Schrank ist leer, leg eins an. Bis zum
// 12.09.2026 stand derselbe Satz da, wenn der Abruf gescheitert war — mit der Einladung,
// Laptops ein zweites Mal anzulegen, die längst im Bestand stehen (Register,
// Bestands-Durchgang 10.09.2026).
// Jeder Test beginnt mit manage_devices, der Test ohne das Recht nimmt es sich selbst. Die CI mischt
// die Reihenfolge (--sequence.shuffle): Ein Recht aus dem Test davor gilt dort nicht.
beforeEach(() => {
	authStore.currentUser = { permissions: ['view_books', 'manage_devices'] };
});

describe('GeraeteVerwaltung', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('unterscheidet „Schrank leer" von „nicht geladen"', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: false,
				status: 500,
				text: async () => JSON.stringify({ error: 'Datenbank nicht erreichbar' })
			})
		);
		const { findByText, queryByText } = render(GeraeteVerwaltung);

		expect(await findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(queryByText('Noch keine Geräte erfasst')).toBeNull();
	});

	it('leer bleibt leer', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		const { findByText } = render(GeraeteVerwaltung);
		expect(await findByText('Noch keine Geräte erfasst')).toBeTruthy();
	});
});

const ANLEGEN = { name: 'Gerät anlegen' };
const liste = (/** @type {any[]} */ geraete) =>
	vi
		.mocked(apiFetch)
		.mockReset()
		.mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => geraete }));

// Ein Gerät wird im Fenster angelegt und geändert, wie ein Benutzer. Nach dem Speichern geht es zu;
// bliebe es stehen, sähe es aus, als sei nichts geschehen.
describe('GeraeteVerwaltung: Anlegen', () => {
	beforeEach(() => {
		liste([]);
		vi.mocked(apiClient.post).mockReset();
		vi.mocked(snackbars.addToast).mockClear();
	});

	/** @param {any} screen */
	async function oeffne(screen) {
		await fireEvent.click(await screen.findByRole('button', ANLEGEN));
		return within(screen.getByRole('dialog', ANLEGEN));
	}

	it('schickt alle Felder, schließt das Fenster und lädt die Liste neu', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(/** @type {any} */ ({ ok: true }));
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		await fireEvent.input(fenster.getByLabelText(/Modellname/), { target: { value: 'iPad 9' } });
		await fireEvent.input(fenster.getByLabelText(/Barcode/), { target: { value: 'G-0001' } });
		await fireEvent.input(fenster.getByLabelText(/Zubehör/), { target: { value: 'Hülle' } });
		await fireEvent.click(fenster.getByRole('button', { name: 'Anlegen' }));

		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(vi.mocked(apiClient.post).mock.calls).toEqual([
			[
				'/api/geraete',
				{
					modellname: 'iPad 9',
					barcode_id: 'G-0001',
					seriennummer: '',
					zubehoer: 'Hülle',
					zustand_notiz: ''
				}
			]
		]);
		expect(snackbars.addToast).toHaveBeenCalledWith('Gerät angelegt', 'success');
		expect(apiFetch).toHaveBeenCalledTimes(2);
	});

	it('nennt beim Klick jedes leere Pflichtfeld und schickt nichts', async () => {
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		const ohneModell = () => fenster.queryByText('Bitte einen Modellnamen eintragen');
		const ohneBarcode = () =>
			fenster.queryByText('Bitte den Barcode des Geräts eintragen oder scannen, er beginnt mit G-');
		const ungueltig = () =>
			[...document.querySelectorAll('[aria-invalid="true"]')].map((f) => f.getAttribute('id'));
		const feld = (/** @type {string} */ name) => fenster.getByLabelText(`${name}*`);
		const klicke = () => fireEvent.click(fenster.getByRole('button', { name: 'Anlegen' }));
		expect([ohneModell(), ohneBarcode(), ...ungueltig()], 'vor dem Klick').toEqual([null, null]);

		await klicke();
		expect(ohneModell()).toBeTruthy();
		expect(ohneBarcode()).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(feld('Modellname')));

		await fireEvent.input(feld('Modellname'), { target: { value: 'iPad 9' } });
		await klicke();
		expect(ohneModell()).toBeNull();
		expect(ungueltig()).toEqual([feld('Barcode').id]);
		await waitFor(() => expect(document.activeElement).toBe(feld('Barcode')));

		await fireEvent.input(feld('Barcode'), { target: { value: 'G-0001' } });
		await fireEvent.input(feld('Modellname'), { target: { value: '' } });
		expect(ohneBarcode()).toBeNull();
		expect(ungueltig()).toEqual([feld('Modellname').id]);
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	// Der Knopf ist bis zur Antwort gesperrt, und danach geht es mit denselben Eingaben weiter.
	it('legt bei einem zweiten Klick nichts doppelt an und fragt ohne Netz, ob es noch einmal versuchen soll', async () => {
		/** @type {(grund: Error) => void} */
		let scheitere = () => {};
		vi.mocked(apiClient.post)
			.mockReturnValueOnce(new Promise((_, nein) => (scheitere = nein)))
			.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
		/** @type {(nochmal: boolean) => void} */
		let antworte = () => {};
		vi.mocked(nichtGespeichert).mockReturnValueOnce(new Promise((ja) => (antworte = ja)));
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		await fireEvent.input(fenster.getByLabelText(/Modellname/), { target: { value: 'iPad 9' } });
		await fireEvent.input(fenster.getByLabelText(/Barcode/), { target: { value: 'G-0001' } });
		const formular = /** @type {HTMLFormElement} */ (document.querySelector('form'));
		await fireEvent.submit(formular);
		await fireEvent.submit(formular);
		expect(apiClient.post).toHaveBeenCalledTimes(1);
		expect(
			/** @type {HTMLButtonElement} */ (fenster.getByText('Wird gespeichert …')).disabled
		).toBe(true);

		scheitere(new Error('offline'));
		await waitFor(() =>
			expect(nichtGespeichert).toHaveBeenLastCalledWith(
				'Netzwerkfehler beim Speichern',
				'Nicht angelegt'
			)
		);
		antworte(true);
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
		expect(apiClient.post).toHaveBeenCalledTimes(2);
	});

	// Das Feld beginnt mit „G-“, und der Scan bringt sein eigenes mit.
	it('nimmt den Scan im Barcode an, ohne zu speichern und ohne doppeltes „G-“', async () => {
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		const barcode = /** @type {HTMLInputElement} */ (fenster.getByLabelText(/Barcode/));
		const modell = /** @type {HTMLInputElement} */ (fenster.getByLabelText(/Modellname/));

		expect(tippe(barcode, 'G-0001').defaultPrevented).toBe(true);
		await waitFor(() => expect(barcode.value).toBe('G-0001'));
		expect(tippe(modell, 'G-0001').defaultPrevented).toBe(true);
		expect(modell.value, 'ein Scan ins falsche Feld').toBe('');
		tippe(barcode, 'G-0002');
		await waitFor(() =>
			expect(barcode.value, 'das richtige Gerät nach dem falschen').toBe('G-0002')
		);
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	// Die Seriennummer steht oft als Strichcode auf dem Gerät.
	it('nimmt den Scan in der Seriennummer an, und in Zubehör und Notiz steht er im Text', async () => {
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		const feld = (/** @type {string} */ name) =>
			/** @type {HTMLInputElement} */ (fenster.getByLabelText(name));

		for (const nummer of ['DMPXK12345', 'F9FXK99999']) {
			expect(tippe(feld('Seriennummer'), nummer).defaultPrevented).toBe(true);
			expect(feld('Seriennummer').value).toBe(nummer);
		}
		for (const name of ['Zubehör', 'Zustandsnotiz']) {
			await fireEvent.input(feld(name), { target: { value: 'Ersatz für ' } });
			expect(tippe(feld(name), 'G-0042').defaultPrevented).toBe(true);
			expect(feld(name).value).toBe('Ersatz für G-0042');
		}
		expect(apiClient.post).not.toHaveBeenCalled();
	});

	// „Gibt es schon“ kann das Gerät meinen, das der erste Versuch angelegt hat: Seine Antwort ging
	// verloren, und in der Liste dahinter fehlt es noch.
	it('lässt das Fenster nach einer Ablehnung mit den Eingaben stehen und lädt beim Schließen neu', async () => {
		vi.mocked(apiClient.post).mockResolvedValue(
			serverAntwort(409, { error: 'Diesen Barcode gibt es schon' })
		);
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		await fireEvent.input(fenster.getByLabelText(/Modellname/), { target: { value: 'iPad 9' } });
		await fireEvent.input(fenster.getByLabelText(/Barcode/), { target: { value: 'G-0001' } });
		await fireEvent.click(fenster.getByRole('button', { name: 'Anlegen' }));

		await waitFor(() =>
			expect(nichtGespeichert).toHaveBeenCalledWith(
				'Diesen Barcode gibt es schon',
				'Nicht angelegt'
			)
		);
		expect(/** @type {HTMLInputElement} */ (fenster.getByLabelText(/Modellname/)).value).toBe(
			'iPad 9'
		);
		expect(apiFetch).toHaveBeenCalledTimes(1);

		await fireEvent.click(fenster.getByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(apiFetch).toHaveBeenCalledTimes(2);
	});

	it('lädt nichts neu, wenn jemand nur hineinsieht', async () => {
		const screen = render(GeraeteVerwaltung);
		const fenster = await oeffne(screen);
		await fireEvent.click(fenster.getByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('dialog')).toBeNull();
		expect(apiFetch).toHaveBeenCalledTimes(1);
	});
});

// Beim Bearbeiten bleibt nur der Barcode gesperrt, er klebt am Gerät. Die Seriennummer lässt sich
// nachtragen: Ein Gerät, das ohne sie angelegt wurde, bekäme sie sonst nie.
describe('GeraeteVerwaltung: Bearbeiten', () => {
	beforeEach(() => {
		liste([
			{ id: 'g1', modellname: 'iPad 9', barcode_id: 'G-0001', seriennummer: '' },
			{ id: 'g2', modellname: 'Laptop 3', barcode_id: 'G-0002', seriennummer: 'SN7' }
		]);
		vi.mocked(apiClient.put).mockReset();
	});

	it('nimmt eine Seriennummer an und schickt nur sie', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(/** @type {any} */ ({ ok: true }));
		const screen = render(GeraeteVerwaltung);

		await fireEvent.click(await screen.findByLabelText('iPad 9 bearbeiten'));
		const fenster = within(screen.getByRole('dialog', { name: 'Gerät bearbeiten' }));
		const barcode = /** @type {HTMLInputElement} */ (fenster.getByLabelText(/Barcode/));
		const serie = /** @type {HTMLInputElement} */ (fenster.getByLabelText('Seriennummer'));
		expect(barcode.disabled).toBe(true);
		expect(serie.disabled).toBe(false);

		await fireEvent.input(serie, { target: { value: 'DMPXK12345' } });
		await fireEvent.click(fenster.getByRole('button', { name: 'Speichern' }));

		await waitFor(() =>
			expect(apiClient.put).toHaveBeenCalledWith('/api/geraete/g1', { seriennummer: 'DMPXK12345' })
		);
	});

	// „Abbrechen“ ist beim Speichern nicht gesperrt. Kommt die Antwort danach, steht vielleicht schon
	// das nächste Gerät offen.
	it('lässt das Fenster des nächsten Geräts offen, wenn die Antwort zum vorigen kommt', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiClient.put).mockReturnValue(
			/** @type {any} */ (new Promise((fertig) => (antworte = fertig)))
		);
		const screen = render(GeraeteVerwaltung);
		await fireEvent.click(await screen.findByLabelText('iPad 9 bearbeiten'));
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		await fireEvent.click(screen.getByLabelText('Laptop 3 bearbeiten'));

		antworte({ ok: true });
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith('Gerät gespeichert', 'success')
		);
		expect(/** @type {HTMLInputElement} */ (screen.getByLabelText('Seriennummer')).value).toBe(
			'SN7'
		);
	});
});

// Anlegen, Ändern und „Defekt melden" verlangt der Server mit manage_devices, die Liste nur mit
// view_books. Ein Konto ohne manage_devices sah die Knöpfe und bekam erst nach dem Ausfüllen ein 403.
describe('GeraeteVerwaltung ohne manage_devices', () => {
	it('zeigt die Liste ohne Anlegen, Bearbeiten und Defekt melden', async () => {
		authStore.currentUser = { permissions: ['view_books', 'edit_books'] };
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{ id: 'g1', modellname: 'Tablet 9', barcode_id: 'G-1', ist_ausleihbar: true }
				]
			})
		);
		const { findByText, queryByRole } = render(GeraeteVerwaltung);

		expect(await findByText('Tablet 9')).toBeTruthy();
		expect(queryByRole('button', { name: /Gerät anlegen/ })).toBeNull();
		expect(queryByRole('button', { name: 'Tablet 9 bearbeiten' })).toBeNull();
		expect(queryByRole('button', { name: /Defekt melden/ })).toBeNull();
	});
});

// Ohne view_students verbirgt der Server den Namen und schickt ausgeliehen_an als leeren Text. Das
// Gerät ist trotzdem verliehen; „im Schrank" wäre an der Theke die falsche Auskunft.
describe('GeraeteVerwaltung ohne view_students', () => {
	it('zeigt ein verliehenes Gerät als verliehen, ohne Namen', async () => {
		authStore.currentUser = { permissions: ['view_books', 'edit_books'] };
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{
						id: 'g1',
						modellname: 'Tablet 1',
						barcode_id: 'G-1',
						ist_ausleihbar: true,
						ausgeliehen_an: ''
					},
					{ id: 'g2', modellname: 'Tablet 2', barcode_id: 'G-2', ist_ausleihbar: true }
				]
			})
		);
		const { findByText, getAllByText, getByText } = render(GeraeteVerwaltung);

		await findByText('Tablet 1');
		expect(getByText('verliehen')).toBeTruthy();
		expect(getAllByText('im Schrank')).toHaveLength(1);
	});
});

// Ein verlorenes Gerät verschwindet nicht: Es steht als „verloren“ da, ohne Bearbeiten und ohne
// „Defekt melden“; taucht es auf, holt „Wieder freigeben“ es zurück wie ein repariertes.
describe('GeraeteVerwaltung: verloren und defekt', () => {
	it('zeigt das verlorene und das defekte Gerät mit „Wieder freigeben“, nur das defekte mit Bearbeiten', async () => {
		vi.mocked(apiFetch).mockReset();
		const geraet = (id, modell, ausleihbar, ausgesondert) => ({
			id,
			modellname: modell,
			barcode_id: `G-${id}`,
			ist_ausleihbar: ausleihbar,
			ist_ausgesondert: ausgesondert,
			ausgeliehen_an: null
		});
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					geraet('1', 'iPad defekt', false, false),
					geraet('2', 'iPad weg', false, true)
				]
			})
		);
		const screen = render(GeraeteVerwaltung);

		expect(await screen.findByText('verloren')).toBeTruthy();
		expect(screen.getByText('defekt oder gesperrt')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'iPad weg bearbeiten' })).toBeNull();
		expect(screen.getByRole('button', { name: 'iPad defekt bearbeiten' })).toBeTruthy();
		expect(screen.getAllByRole('button', { name: /Wieder freigeben/ })).toHaveLength(2);
	});

	it('holt ein verlorenes Gerät zurück und nennt die stornierte Forderung', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{
						id: '2',
						modellname: 'iPad weg',
						barcode_id: 'G-2',
						ist_ausleihbar: false,
						ist_ausgesondert: true
					}
				]
			})
		);
		vi.mocked(apiClient.put).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					status: 'success',
					zurueckgeholt: true,
					stornierte_forderungen: 1,
					stornierter_betrag: 15
				})
			})
		);
		const screen = render(GeraeteVerwaltung);
		await fireEvent.click(await screen.findByRole('button', { name: /Wieder freigeben/ }));

		expect(apiClient.put).toHaveBeenCalledWith('/api/geraete/2', { ist_ausleihbar: true });
		await waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'Das Gerät ist wieder im Schrank, die Forderung über 15,00\u00a0€ ist storniert',
				'success'
			)
		);
	});
});

// War „Defekt melden“ schon gespeichert, traf der zweite Klick eines Doppelklicks „Wieder freigeben“.
describe('GeraeteVerwaltung: Doppelklick auf „Defekt melden“', () => {
	it('meldet das Gerät defekt und gibt es nicht gleich wieder frei', async () => {
		let ausleihbar = true;
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			async () =>
				/** @type {any} */ ({
					ok: true,
					json: async () => [
						{ id: 'g1', modellname: 'Tablet 1', barcode_id: 'G-1', ist_ausleihbar: ausleihbar }
					]
				})
		);
		vi.mocked(apiClient.put).mockReset();
		vi.mocked(apiClient.put).mockImplementation(async (_adresse, daten) => {
			ausleihbar = /** @type {any} */ (daten).ist_ausleihbar;
			return /** @type {any} */ ({ ok: true, json: async () => ({}) });
		});
		const schutzAus = richteDoppelklickSchutzEin(document);
		const screen = render(GeraeteVerwaltung);
		for (const [folge, name] of [/Defekt melden/, /Wieder freigeben/].entries()) {
			const knopf = await screen.findByRole('button', { name });
			await fireEvent.pointerDown(knopf);
			await fireEvent.click(knopf, { detail: folge + 1 });
		}
		schutzAus();

		expect(vi.mocked(apiClient.put).mock.calls).toEqual([
			['/api/geraete/g1', { ist_ausleihbar: false }]
		]);
	});
});

// Der Stand ist ein Status-Chip mit den Tönen des Exemplars in der Buchakte.
describe('GeraeteVerwaltung: Stand als Status-Chip', () => {
	it('zeigt im Schrank grün, verliehen wartend, defekt und verloren rot', async () => {
		vi.mocked(apiFetch).mockReset();
		const geraet = (id, ausleihbar, ausgesondert, an) => ({
			id,
			modellname: `Tablet ${id}`,
			barcode_id: `G-${id}`,
			ist_ausleihbar: ausleihbar,
			ist_ausgesondert: ausgesondert,
			ausgeliehen_an: an
		});
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					geraet('1', true, false, null),
					geraet('2', true, false, 'Finn Fichte'),
					geraet('3', false, false, null),
					geraet('4', false, true, null)
				]
			})
		);
		const screen = render(GeraeteVerwaltung);
		const chip = (/** @type {string} */ text) => screen.getByText(text).closest('[data-chip]');

		await screen.findByText('im Schrank');
		expect(chip('im Schrank')?.className).toContain('bg-success-container');
		expect(chip('verliehen an Finn Fichte')?.className).toContain('bg-warning-container');
		expect(chip('defekt oder gesperrt')?.className).toContain('bg-error-container');
		expect(chip('verloren')?.className).toContain('bg-error-container');
	});
});

// Die Liste bleibt beim Nachladen stehen, sonst begänne die Seite nach jedem „Defekt melden“ wieder
// oben. Wer gleich das nächste Gerät meldet, hat dann zwei Abrufe nebeneinander.
describe('GeraeteVerwaltung: zwei Abrufe zugleich', () => {
	it('zeigt den Stand des jüngeren, auch wenn der ältere zuletzt ankommt', async () => {
		const geraet = (/** @type {number} */ nr, frei = true) => ({
			id: `g${nr}`,
			modellname: `Laptop ${nr}`,
			barcode_id: `G-${nr}`,
			ist_ausleihbar: frei
		});
		/** @type {((liste: any[]) => void)[]} */
		const abrufe = [];
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			() =>
				new Promise((fertig) =>
					abrufe.push((liste) => fertig(/** @type {any} */ ({ ok: true, json: async () => liste })))
				)
		);
		vi.mocked(apiClient.put).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({}) })
		);
		const screen = render(GeraeteVerwaltung);
		abrufe[0]([geraet(1), geraet(2)]);

		const melde = await screen.findAllByRole('button', { name: 'Defekt melden' });
		await fireEvent.click(melde[0]);
		await waitFor(() => expect(abrufe).toHaveLength(2));
		expect(screen.getAllByRole('button', { name: 'Defekt melden' })).toEqual(melde);
		await fireEvent.click(melde[1]);
		await waitFor(() => expect(abrufe).toHaveLength(3));

		abrufe[2]([geraet(1, false), geraet(2, false)]);
		await waitFor(() =>
			expect(screen.getAllByRole('button', { name: 'Wieder freigeben' })).toHaveLength(2)
		);
		abrufe[1]([geraet(1, false), geraet(2)]);
		await new Promise((r) => setTimeout(r));
		expect(screen.queryByRole('button', { name: 'Defekt melden' })).toBeNull();
	});
});
