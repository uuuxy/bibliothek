import { describe, it, expect, vi, afterEach, beforeEach } from 'vitest';
import { fireEvent, render, waitFor } from '@testing-library/svelte';
import Betriebsbereitschaft from './Betriebsbereitschaft.svelte';
import { apiFetch } from '../../apiFetch.js';
import { serverAntwort } from '../../serverAntwort.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { backupStatus } from '../../stores/backupStatus.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { richteDoppelklickSchutzEin } from '../../utils/doppelklick.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
});

// Laden und Ladefehler wie auf den anderen Seiten (docs/sweeps.md: ui/Ladekreis, ui/LadeFehler).
// Der Fehler bringt keinen zweiten Knopf mit: „Neu prüfen“ darüber lädt noch einmal.
describe('Betriebsbereitschaft: Laden und Ladefehler', () => {
	it('zeigt beim Laden den Ladekreis', () => {
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));
		const screen = render(Betriebsbereitschaft);
		expect(screen.getByRole('progressbar')).toBeTruthy();
	});

	it('zeigt einen Ladefehler mit dem Grund und nur „Neu prüfen“ als Weg zurück', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(500, { error: 'Datenbank nicht erreichbar' })
		);
		const screen = render(Betriebsbereitschaft);

		expect(await screen.findByText('Betriebsbereitschaft nicht geladen')).toBeTruthy();
		expect(screen.getByRole('alert').textContent).toContain('Datenbank nicht erreichbar');
		expect(screen.queryByRole('button', { name: 'Erneut versuchen' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Neu prüfen' })).toBeTruthy();
	});
});

// Die Leitfrage steht schon in der Liste und im Kopf der Kategorie; die Ansicht beginnt wie „Fehler
// im Log“ mit dem Stand neben dem Knopf.
describe('Betriebsbereitschaft: Kopfzeile', () => {
	it('nennt den Stand neben „Neu prüfen“ und wiederholt die Leitfrage nicht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(200, {
				gesamt: 'warnung',
				befunde: [{ bereich: 'Auslagerung', stufe: 'warnung', befund: 'Kein Ziel außer Haus' }]
			})
		);
		const screen = render(Betriebsbereitschaft);
		const stand = await screen.findByText('1 Punkt offen');
		const knopf = screen.getByRole('button', { name: /Neu prüfen/ });
		expect(stand.parentElement).toBe(knopf.parentElement);
		expect(screen.queryByText(/Was ist eingerichtet/)).toBeNull();
	});
});

// Ein bekannter Punkt soll keinen Alarm mehr auslösen, aber stehen bleiben. Wer ihn nicht abstellen
// darf, sieht, dass es jemand getan hat.
describe('Betriebsbereitschaft: Ignorieren', () => {
	const SEIT = '2026-12-28T20:15:00+01:00';
	const befunde = () => [
		{ bereich: 'Ferientabelle', stufe: 'ok', befund: 'Bis 2030' },
		{
			bereich: 'Mailversand',
			stufe: 'kritisch',
			befund: 'Kein Postausgang',
			folge: 'Mahnungen gehen nicht hinaus',
			abhilfe: 'Postausgang eintragen',
			ignoriert_seit: SEIT
		},
		{
			bereich: 'Bescheid',
			stufe: 'warnung',
			befund: 'Es fehlt die Zahlstelle',
			folge: 'Kein Bescheid möglich',
			abhilfe: 'Zahlstelle eintragen',
			ignoriert_seit: null
		}
	];
	/** @param {any} [antwort] auf „Ignorieren“; eine Funktion antwortet auf jeden Klick neu */
	const server = (antwort = serverAntwort(200, { ignoriert_seit: SEIT })) =>
		vi.mocked(apiFetch).mockImplementation(async (/** @type {any} */ pfad) => {
			if (pfad.endsWith('/ignoriert')) return typeof antwort === 'function' ? antwort() : antwort;
			if (pfad.endsWith('/backup-status')) return serverAntwort(200, { status: 'ok' });
			return serverAntwort(200, { gesamt: 'warnung', befunde: befunde() });
		});
	const alsAdmin = () => (authStore.currentUser = /** @type {any} */ ({ rolle: 'admin' }));
	/** @param {import('@testing-library/svelte').RenderResult<any>} screen */
	const bereiche = (screen) =>
		[...screen.container.querySelectorAll('p.text-body-large-emphasized')].map(
			(p) => p.textContent
		);

	afterEach(() => {
		authStore.currentUser = null;
		backupStatus.data = null;
	});

	it('zeigt Ignoriertes nach dem Offenen, mit Datum und ohne Folge und Abhilfe', async () => {
		alsAdmin();
		server();
		const screen = render(Betriebsbereitschaft);

		expect(await screen.findByText('1 Punkt offen, 1 ignoriert')).toBeTruthy();
		expect(bereiche(screen)).toEqual(['Bescheid', 'Mailversand', 'Ferientabelle']);
		expect(screen.getByText('Kein Postausgang')).toBeTruthy();
		expect(screen.getByText('Ignoriert seit 28.12.2026, löst keine Alarm-Mail aus')).toBeTruthy();
		expect(screen.queryByText('Postausgang eintragen')).toBeNull();
		expect(screen.getByText('Zahlstelle eintragen')).toBeTruthy();
		expect(screen.queryByRole('button', { name: /Ferientabelle/ })).toBeNull();
	});

	it('ignoriert mit einem Klick, an Ort und Stelle, und nimmt es mit demselben Knopf zurück', async () => {
		alsAdmin();
		server();
		const screen = render(Betriebsbereitschaft);
		const knopf = await screen.findByRole('button', { name: 'Bescheid: Ignorieren' });
		await fireEvent.click(knopf);

		expect(await screen.findByText('Kein Punkt offen, 2 ignoriert')).toBeTruthy();
		const anfrage = vi
			.mocked(apiFetch)
			.mock.calls.find(([pfad]) => String(pfad).endsWith('/ignoriert'));
		expect(anfrage?.[1]?.method).toBe('PUT');
		expect(JSON.parse(/** @type {string} */ (anfrage?.[1]?.body))).toEqual({
			bereich: 'Bescheid',
			stufe: 'warnung',
			ignoriert: true
		});
		expect(bereiche(screen)).toEqual(['Bescheid', 'Mailversand', 'Ferientabelle']);
		expect(knopf.isConnected).toBe(true);
		expect(knopf.textContent?.trim()).toBe('Nicht mehr ignorieren');

		server(serverAntwort(200, { ignoriert_seit: null }));
		await fireEvent.click(knopf);
		expect(await screen.findByText('1 Punkt offen, 1 ignoriert')).toBeTruthy();
		expect(screen.getByText('Zahlstelle eintragen')).toBeTruthy();
	});

	/** Der Server antwortet auf „Ignorieren“ erst, wenn der Rückgabewert gerufen wird, Klick für Klick. */
	function haltAuf() {
		/** @type {((r: any) => void)[]} */
		const offen = [];
		server(() => new Promise((fertig) => offen.push(fertig)));
		return () => offen.shift()?.(serverAntwort(200, { ignoriert_seit: SEIT }));
	}
	const geklickt = () =>
		vi
			.mocked(apiFetch)
			.mock.calls.filter(([pfad]) => String(pfad).endsWith('/ignoriert'))
			.map(([, anfrage]) => JSON.parse(/** @type {string} */ (anfrage?.body)).bereich);

	it('nimmt den Klick auf den nächsten Punkt an, bevor der erste gespeichert ist, einen Doppelklick nicht', async () => {
		alsAdmin();
		const antworte = haltAuf();
		const screen = render(Betriebsbereitschaft);
		const erster = await screen.findByRole('button', { name: 'Bescheid: Ignorieren' });
		await fireEvent.click(erster);
		await fireEvent.click(erster);
		await fireEvent.click(
			screen.getByRole('button', { name: 'Mailversand: Nicht mehr ignorieren' })
		);
		expect(geklickt()).toEqual(['Bescheid', 'Mailversand']);

		// Der erste ist gespeichert, der zweite noch nicht: Er nimmt weiter keinen Klick an.
		antworte();
		await screen.findByText('Kein Punkt offen, 2 ignoriert');
		await fireEvent.click(
			screen.getByRole('button', { name: 'Mailversand: Nicht mehr ignorieren' })
		);
		expect(geklickt()).toEqual(['Bescheid', 'Mailversand']);
		expect(screen.getByRole('button', { name: 'Neu prüfen' })).toHaveProperty('disabled', true);
		antworte();
	});

	it('nimmt mit dem zweiten Klick eines Doppelklicks nicht zurück, was schon gespeichert ist', async () => {
		alsAdmin();
		server(serverAntwort(200, { ignoriert_seit: SEIT }));
		const schutzAus = richteDoppelklickSchutzEin(document);
		const screen = render(Betriebsbereitschaft);
		const knopf = await screen.findByRole('button', { name: 'Bescheid: Ignorieren' });
		await fireEvent.pointerDown(knopf);
		await fireEvent.click(knopf, { detail: 1 });
		await screen.findByText('Kein Punkt offen, 2 ignoriert');
		await fireEvent.pointerDown(knopf);
		await fireEvent.click(knopf, { detail: 2 });
		schutzAus();

		expect(geklickt()).toEqual(['Bescheid']);
	});

	it('nimmt während „Neu prüfen“ keinen Klick an: Die Antwort überschriebe ihn', async () => {
		alsAdmin();
		server();
		const screen = render(Betriebsbereitschaft);
		const knopf = await screen.findByRole('button', { name: 'Bescheid: Ignorieren' });
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));
		await fireEvent.click(screen.getByRole('button', { name: 'Neu prüfen' }));
		expect(knopf).toHaveProperty('disabled', true);
	});

	it('prüft erst neu, wenn der Klick gespeichert ist: Der Abruf brächte sonst den Stand davor', async () => {
		alsAdmin();
		const antworte = haltAuf();
		const screen = render(Betriebsbereitschaft);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bescheid: Ignorieren' }));
		const neu = screen.getByRole('button', { name: 'Neu prüfen' });
		expect(neu).toHaveProperty('disabled', true);
		antworte();
		await waitFor(() => expect(neu).toHaveProperty('disabled', false));
		expect(screen.getByText('Kein Punkt offen, 2 ignoriert')).toBeTruthy();
	});

	// Der Hinweis auf eine fehlende Sicherung steht über jeder Seite und fragt sonst nur beim Laden.
	it('fragt danach den Stand der Sicherung neu', async () => {
		alsAdmin();
		server();
		const screen = render(Betriebsbereitschaft);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bescheid: Ignorieren' }));
		await waitFor(() => expect(backupStatus.data?.status).toBe('ok'));
	});

	it('meldet, wenn der Server ablehnt, und lässt den Punkt offen', async () => {
		alsAdmin();
		server(serverAntwort(500, { error: 'Datenbank nicht erreichbar' }));
		const meldung = vi.spyOn(snackbars, 'addToast');
		const screen = render(Betriebsbereitschaft);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bescheid: Ignorieren' }));

		await waitFor(() =>
			expect(meldung).toHaveBeenCalledWith(
				expect.stringContaining('Datenbank nicht erreichbar'),
				'error'
			)
		);
		expect(screen.getByText('1 Punkt offen, 1 ignoriert')).toBeTruthy();
		meldung.mockRestore();
	});

	it.each([
		['ohne', ['view_system_status'], 0],
		['mit', ['view_system_status', 'manage_settings'], 2]
	])(
		'zeigt den Knopf nicht am Rang: %s Recht, die Technik einzustellen',
		async (_, permissions, knoepfe) => {
			authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
			server();
			const screen = render(Betriebsbereitschaft);
			expect(await screen.findByText(/Ignoriert seit 28\.12\.2026/)).toBeTruthy();
			expect(screen.queryAllByRole('button', { name: /gnorieren/ })).toHaveLength(knoepfe);
		}
	);

	it('nennt ohne offene und ignorierte Punkte alles eingerichtet', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(200, { gesamt: 'ok', befunde: [befunde()[0]] })
		);
		const screen = render(Betriebsbereitschaft);
		expect(await screen.findByText('Alles eingerichtet, nichts liegt still')).toBeTruthy();
	});
});
