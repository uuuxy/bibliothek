import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import ExemplarStatusDialog from './ExemplarStatusDialog.svelte';
import { apiClient } from '../../apiFetch.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { nichtGespeichert } from '../../stores/bestaetigung.svelte.js';
import { tippe } from '../../utils/scanTippen.js';

vi.mock('../../apiFetch.js', () => ({
	apiClient: { put: vi.fn() },
	apiFetch: vi.fn()
}));

vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));
vi.mock('../../stores/bestaetigung.svelte.js', () => ({ nichtGespeichert: vi.fn() }));

// Der Status, mit dem das Fenster öffnet, kommt aus den zwei Merkmalen des Exemplars
// (ausleihbar, ausgesondert) und nicht aus dem Wortlaut der Notiz: Wer an einem gesperrten
// Exemplar nur die Notiz oder den Wertverlust ändert, sondert es sonst aus.

const ERFOLG = /** @type {any} */ ({ ok: true, json: async () => ({}) });

/** @param {any} ex */
async function oeffneUndSpeichere(ex) {
	const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });
	// ui/Select ist ein Knopf mit der Rolle combobox; er zeigt die gewählte Zeile als Text.
	const gewaehlt = (
		screen.getByRole('combobox', { name: 'Status des Exemplars' }).textContent || ''
	).trim();
	await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
	const [, koerper] = vi.mocked(apiClient.put).mock.calls[0];
	return { gewaehlt, koerper };
}

beforeEach(() => {
	vi.mocked(apiClient.put).mockReset().mockResolvedValue(ERFOLG);
});

// Ob das Exemplar nach dem Speichern zum Bestand zählt, steht in der Antwort des Servers.
// Die Karte benennt den Zustand danach und rechnet die Regel nicht selbst nach.
describe('Status-Fenster: nach dem Speichern', () => {
	const zurueckgeholt = () => ({
		id: 'ex-4',
		ist_ausleihbar: false,
		ist_ausgesondert: true,
		im_bestand: false,
		zustand_notiz: ''
	});

	it('übernimmt im_bestand aus der Antwort', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ im_bestand: true }) })
		);
		const ex = zurueckgeholt();
		await oeffneUndSpeichere(ex);

		await vi.waitFor(() => expect(ex.im_bestand).toBe(true));
	});

	// Ein verlorenes Buch, das zurückkommt, beendet seine Forderung am Server; die Meldung sagt
	// es, und den Hinweis auf einen schon übergebenen Bescheid zeigt sie als Warnung.
	it('nennt die stornierte Forderung und den Hinweis des Servers', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => ({
					stornierte_forderungen: 1,
					stornierter_betrag: 12.5,
					hinweis: 'Bescheid B-1 liegt bei der Aufsicht'
				})
			})
		);
		await oeffneUndSpeichere(zurueckgeholt());

		// Eine Meldung mit beiden Sätzen: Eine zweite ersetzte die erste, bevor jemand sie las.
		await vi.waitFor(() =>
			expect(vi.mocked(melde)).toHaveBeenCalledWith(
				expect.stringMatching(
					/^Status gespeichert, die Forderung über 12,50\s€ ist storniert\. Bescheid B-1 liegt bei der Aufsicht\.$/
				),
				'warning'
			)
		);
		expect(vi.mocked(melde)).toHaveBeenCalledTimes(1);
	});

	it('fragt ohne Antwort des Servers, ob es noch einmal versuchen soll', async () => {
		vi.mocked(apiClient.put).mockRejectedValueOnce(new Error('offline'));
		vi.mocked(nichtGespeichert).mockResolvedValueOnce(true);
		await oeffneUndSpeichere(zurueckgeholt());

		await vi.waitFor(() => expect(apiClient.put).toHaveBeenCalledTimes(2));
		expect(nichtGespeichert).toHaveBeenCalledExactlyOnceWith(
			'Netzwerkfehler beim Speichern',
			'Nicht gespeichert'
		);
	});

	it('lässt im_bestand stehen, wenn die Antwort das Feld nicht nennt', async () => {
		const ex = zurueckgeholt();
		await oeffneUndSpeichere(ex);

		await vi.waitFor(() => expect(vi.mocked(apiClient.put)).toHaveBeenCalled());
		expect(ex.im_bestand).toBe(false);
	});
});

describe('Status-Fenster: der Status beim Öffnen', () => {
	it('lässt ein gesperrtes Exemplar gesperrt, auch wenn die Notiz „verloren“ enthält', async () => {
		const { gewaehlt, koerper } = await oeffneUndSpeichere({
			id: 'ex-1',
			ist_ausleihbar: false,
			ist_ausgesondert: false,
			zustand_notiz: 'CD verloren, Buch vollständig'
		});

		expect(koerper).toMatchObject({
			ist_ausleihbar: false,
			ist_ausgesondert: false,
			zustand_notiz: 'CD verloren, Buch vollständig'
		});
		expect(gewaehlt).toBe('Gesperrt');
	});

	it('öffnet ein ausgesondertes Exemplar als „Verloren“ und lässt es ausgesondert', async () => {
		const { gewaehlt, koerper } = await oeffneUndSpeichere({
			id: 'ex-2',
			ist_ausleihbar: false,
			ist_ausgesondert: true,
			zustand_notiz: 'bei der Inventur nicht gefunden'
		});

		expect(gewaehlt).toBe('Verloren');
		expect(koerper).toMatchObject({ ist_ausleihbar: false, ist_ausgesondert: true });
	});

	it('öffnet ein ausleihbares Exemplar als „Verfügbar“', async () => {
		const { gewaehlt, koerper } = await oeffneUndSpeichere({
			id: 'ex-3',
			ist_ausleihbar: true,
			ist_ausgesondert: false,
			zustand_notiz: ''
		});

		expect(gewaehlt).toBe('Verfügbar');
		expect(koerper).toMatchObject({ ist_ausleihbar: true, ist_ausgesondert: false });
	});

	// Die Notiz eines verfügbaren Exemplars zeigt der Dialog nicht. Wer nur den Wertverlust einträgt,
	// löscht sie nicht; der Server hält dieselbe Regel.
	it('lässt die Notiz stehen, wenn ein verfügbares Exemplar verfügbar bleibt', async () => {
		const ex = {
			id: 'ex-6',
			ist_ausleihbar: true,
			ist_ausgesondert: false,
			zustand_notiz: 'Rücken lose'
		};
		const { koerper } = await oeffneUndSpeichere(ex);

		expect(koerper).toMatchObject({ ist_ausleihbar: true, zustand_notiz: 'Rücken lose' });
		expect(ex.zustand_notiz).toBe('Rücken lose');
	});

	it('leert die Notiz, wenn ein gesperrtes Exemplar freigegeben wird', async () => {
		const ex = {
			id: 'ex-7',
			ist_ausleihbar: false,
			ist_ausgesondert: false,
			zustand_notiz: 'in Reparatur'
		};
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });
		await fireEvent.click(screen.getByRole('combobox', { name: 'Status des Exemplars' }));
		await fireEvent.click(screen.getByRole('option', { name: 'Verfügbar' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		const [, koerper] = vi.mocked(apiClient.put).mock.calls[0];

		expect(koerper).toMatchObject({ ist_ausleihbar: true, zustand_notiz: '' });
		await vi.waitFor(() => expect(ex.zustand_notiz).toBe(''));
	});

	// Ohne den Stand beim Öffnen schriebe ein Dialog, der seit einer Schadensmeldung an einem
	// anderen Platz offen stand, „Verfügbar" über die Aussonderung.
	it('schickt den Status beim Öffnen mit, auch wenn ein anderer gewählt ist', async () => {
		const screen = render(ExemplarStatusDialog, {
			props: {
				ex: { id: 'ex-5', ist_ausleihbar: true, ist_ausgesondert: false, zustand_notiz: '' },
				onclose: () => {}
			}
		});
		await fireEvent.click(screen.getByRole('combobox', { name: 'Status des Exemplars' }));
		await fireEvent.click(screen.getByRole('option', { name: 'Verloren' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		const [, koerper] = vi.mocked(apiClient.put).mock.calls[0];

		expect(koerper).toMatchObject({
			ist_ausgesondert: true,
			bisher: { ist_ausleihbar: true, ist_ausgesondert: false }
		});
	});
});

// Den Hinweis zeigt die Theke, sobald das Exemplar gescannt wird. Er ist kein Zustand: „Verfügbar“ und
// „Verloren“ lassen ihn stehen.
describe('Status-Fenster: Hinweis beim Scannen', () => {
	const mitCD = () => ({
		id: 'ex-8',
		ist_ausleihbar: true,
		ist_ausgesondert: false,
		zustand_notiz: '',
		hinweis: '1 CD'
	});

	/** @param {any} ex @param {string} text */
	async function trageEin(ex, text) {
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Hinweis beim Scannen'));
		expect(feld.value).toBe(ex.hinweis ?? '');
		await fireEvent.input(feld, { target: { value: text } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await vi.waitFor(() => expect(apiClient.put).toHaveBeenCalledTimes(1));
		return vi.mocked(apiClient.put).mock.calls[0][1];
	}

	it('schickt den neuen Hinweis und zeigt ihn an der Karte', async () => {
		const ex = mitCD();
		expect(await trageEin(ex, ' CD fehlt ')).toMatchObject({ hinweis: 'CD fehlt' });
		await vi.waitFor(() => expect(ex.hinweis).toBe('CD fehlt'));
	});

	it('schickt einen geleerten als leeren Text', async () => {
		const ex = mitCD();
		expect(await trageEin(ex, '')).toMatchObject({ hinweis: '' });
		await vi.waitFor(() => expect(ex.hinweis).toBe(''));
	});

	// Die Titelmaske kann ihn inzwischen für alle Exemplare gesetzt haben.
	it('schickt einen unberührten nicht mit', async () => {
		const ex = mitCD();
		const screen = render(ExemplarStatusDialog, { props: { ex, onclose: () => {} } });
		ex.hinweis = '2 CDs';
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		expect(vi.mocked(apiClient.put).mock.calls[0][1]).not.toHaveProperty('hinweis');
		expect(ex.hinweis).toBe('2 CDs');
	});

	// `hinweis` der Antwort ist der Satz des Servers zum Bescheid, nicht der Hinweis am Buch.
	it('verwechselt ihn nicht mit dem Satz der Antwort', async () => {
		vi.mocked(apiClient.put).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ hinweis: 'Bitte anrufen' }) })
		);
		const ex = mitCD();
		await trageEin(ex, 'CD fehlt');
		await vi.waitFor(() => expect(ex.hinweis).toBe('CD fehlt'));
	});
});

// Enter speichert in jedem Feld, das eines Scans nicht. „Ersatz für B-40001“: In freiem Text ist die Nummer
// gewollt. Im Wertverlust machte sie das Feld ungültig, und gespeichert würde 0.
describe('Status-Fenster: Scan', () => {
	const gesperrt = () => ({
		id: 'ex-9',
		ist_ausleihbar: false,
		ist_ausgesondert: false,
		zustand_notiz: 'Rücken lose',
		hinweis: '1 CD',
		zustand_abwertung_prozent: 20
	});

	it.each([
		['Notiz zum Status', 'Rücken lose9783060130764'],
		['Hinweis beim Scannen', '1 CD9783060130764'],
		['Wertverlust', '20']
	])('nach einem Scan in „%s“ steht dort „%s“, und gespeichert ist nichts', (etikett, wert) => {
		const screen = render(ExemplarStatusDialog, {
			props: { ex: gesperrt(), onclose: () => {} }
		});
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText(etikett));
		expect(tippe(feld, '9783060130764').defaultPrevented).toBe(true);
		expect(feld.value).toBe(wert);
		expect(apiClient.put).not.toHaveBeenCalled();
	});

	it('wer tippt, speichert mit Enter', async () => {
		const screen = render(ExemplarStatusDialog, {
			props: { ex: gesperrt(), onclose: () => {} }
		});
		const feld = /** @type {HTMLInputElement} */ (screen.getByLabelText('Notiz zum Status'));
		tippe(feld, ', geklebt', 120);
		await vi.waitFor(() => expect(apiClient.put).toHaveBeenCalledTimes(1));
		const [, koerper] = vi.mocked(apiClient.put).mock.calls[0];
		expect(koerper.zustand_notiz).toBe('Rücken lose, geklebt');
	});

	it('beginnt beim Status, nicht bei der Notiz darunter', async () => {
		const screen = render(ExemplarStatusDialog, {
			props: { ex: gesperrt(), onclose: () => {} }
		});
		expect(screen.getByRole('dialog', { name: 'Status ändern' })).toBeTruthy();
		const status = screen.getByRole('combobox', { name: 'Status des Exemplars' });
		await vi.waitFor(() => expect(document.activeElement).toBe(status));
	});

	// Die Pfeile am Feld gehen in Fünferschritten; eingetragen werden darf jede ganze Zahl.
	it('nimmt auch einen Wertverlust zwischen den Fünferschritten', async () => {
		const screen = render(ExemplarStatusDialog, {
			props: { ex: gesperrt(), onclose: () => {} }
		});
		await fireEvent.input(screen.getByLabelText('Wertverlust'), { target: { value: '37' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
		await vi.waitFor(() => expect(apiClient.put).toHaveBeenCalledTimes(1));
		const [, koerper] = vi.mocked(apiClient.put).mock.calls[0];
		expect(koerper.zustand_abwertung_prozent).toBe(37);
	});
});
