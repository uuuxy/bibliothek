import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import KlassensatzReservierungen from './KlassensatzReservierungen.svelte';
import { apiFetch } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { druckeListe } from '../../utils/listenDruck.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	registriereSitzungAbgelaufenHandler: vi.fn(),
	FRIST_MAILVERSAND_MS: 1000,
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => JSON.parse(await res.text()).error)
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));
vi.mock('../../utils/listenDruck.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	druckeListe: vi.fn(async () => true)
}));

// Dieselbe Klasse wie bei den Anliegen: Eine leere Warteschlange heißt „niemand wartet",
// und genau das stand bis zum 12.09.2026 auch dann da, wenn der Abruf gescheitert war.
// Klassensätze sind Unterrichtsvorbereitung — wer hier wartet, wartet auf Bücher für
// eine Stunde mit Termin.

// Die Knöpfe stehen nur mit dem Recht handle_requests da (wie die Tür es verlangt).
beforeEach(() => {
	authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
});

describe('KlassensatzReservierungen', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('unterscheidet „niemand wartet“ von „nicht geladen“', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: false,
				status: 500,
				text: async () => JSON.stringify({ error: 'Datenbank nicht erreichbar' })
			})
		);
		const { findByText, queryByText } = render(KlassensatzReservierungen);

		expect(await findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(queryByText('Keine offenen Klassensatz-Reservierungen')).toBeNull();
	});

	it('leer bleibt leer', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
		const { findByText } = render(KlassensatzReservierungen);
		expect(await findByText('Keine offenen Klassensatz-Reservierungen')).toBeTruthy();
	});
});

// Beim Bereitstellen schickt der Server die Bereit-Mail. Scheitert sie, muss die Theke es erfahren,
// sonst wartet die Lehrkraft vergeblich. Gefragt wird in einem Fenster (NotizDialog.test.js).
describe('KlassensatzReservierungen: Bereitstellen', () => {
	const ZEILE = {
		id: 'r1',
		titel_name: 'Natura 7',
		klasse: '07A',
		anzahl: 25,
		verfuegbar: 30,
		erledigt: false,
		erstellt_am: '2026-10-01T08:00:00Z'
	};

	/** @param {any} antwort */
	async function schliesseAb(antwort) {
		vi.mocked(snackbars.addToast).mockReset();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				async (/** @type {string} */ url) =>
					String(url).endsWith('/erledigen')
						? antwort
						: { ok: true, status: 200, json: async () => [ZEILE] }
			)
		);
		const screen = render(KlassensatzReservierungen);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bereitstellen' }));
		await fireEvent.click(screen.getByRole('button', { name: /Bereitstellen & Mail senden/ }));
		return screen;
	}
	const fensterZu = (/** @type {import('@testing-library/svelte').RenderResult<any>} */ screen) =>
		waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

	it.each([
		['fehlgeschlagen', 'Bereit-Mail konnte nicht versendet werden'],
		['keine_adresse', 'Zum Konto ist keine Mail-Adresse hinterlegt']
	])('warnt, wenn die Bereit-Mail nicht rausging: %s', async (mail, text) => {
		const screen = await schliesseAb({ ok: true, status: 200, json: async () => ({ mail }) });
		await fensterZu(screen);
		expect(snackbars.addToast).toHaveBeenCalledWith(expect.stringContaining(text), 'warning');
	});

	// Das Fenster verdeckt die Zeile: Für „24 von 25“ muss darin stehen, wie viele gewünscht und da sind.
	it.each([
		['mit Notiz', 'bitte bis Montag', '25 Exemplare · 30 verfügbar · „bitte bis Montag“'],
		['ohne Notiz', '', '25 Exemplare · 30 verfügbar']
	])('nennt im Fenster die Reservierung: %s', async (_, notiz, zweiteZeile) => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => [{ ...ZEILE, angefordert_von: 'A. Beispiel', notiz }]
			})
		);
		const screen = render(KlassensatzReservierungen);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bereitstellen' }));
		const fenster = screen.getByRole('dialog', { name: 'Klassensatz bereitstellen' });
		expect(fenster.querySelector('p')?.textContent).toBe(
			`Natura 7 · Klasse 07A · A. Beispiel\n${zweiteZeile}`
		);
		expect(screen.getByRole('button', { name: 'Bereitstellen' })).toBeTruthy();
	});

	it('lässt die Reservierung stehen, wenn der Server ablehnt', async () => {
		bestaetigungStore.antworten(null);
		const screen = await schliesseAb({
			ok: false,
			status: 503,
			text: async () => JSON.stringify({ error: 'Datenbank nicht erreichbar' })
		});
		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht bereitgestellt'));
		expect(bestaetigungStore.anfrage?.text).toBe('Datenbank nicht erreichbar');
		expect(screen.getByRole('dialog', { name: 'Klassensatz bereitstellen' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Bereitstellen' })).toBeTruthy();
		expect(snackbars.addToast).not.toHaveBeenCalled();
		bestaetigungStore.antworten(null);
	});

	it('meldet Erfolg, wenn die Mail rausging, und schließt das Fenster', async () => {
		const screen = await schliesseAb({
			ok: true,
			status: 200,
			json: async () => ({ mail: 'versendet' })
		});
		await fensterZu(screen);
		expect(snackbars.addToast).toHaveBeenCalledWith('Klassensatz bereitgestellt', 'success');
		expect(apiFetch).toHaveBeenCalledWith('/api/reservierungen/klassensatz/anzahl');
	});

	// Die Notiz steht in der Bereit-Mail und danach in „Zuletzt bereitgestellt".
	it('schickt die Notiz mit und zeigt sie in „Zuletzt bereitgestellt“', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				async (/** @type {string} */ url) => ({
					ok: true,
					status: 200,
					json: async () => (String(url).endsWith('/erledigen') ? { mail: 'versendet' } : [ZEILE])
				})
			)
		);
		const screen = render(KlassensatzReservierungen);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bereitstellen' }));
		await fireEvent.input(screen.getByLabelText('Notiz für die Bereit-Mail an die Lehrkraft'), {
			target: { value: ' 24 von 25 ' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Bereitstellen & Mail senden' }));

		const ruf = vi.mocked(apiFetch).mock.calls.find(([url]) => String(url).endsWith('/erledigen'));
		expect(JSON.parse(/** @type {any} */ (ruf?.[1]).body)).toEqual({ notiz: ' 24 von 25 ' });
		// Die Zeile wandert in den zugeklappten Abschnitt; die Zahl daran steigt.
		const aufklappen = await screen.findByRole('button', { name: 'Zuletzt bereitgestellt: 1' });
		expect(screen.queryByText(/Notiz: „24 von 25“/)).toBeNull();
		await fireEvent.click(aufklappen);
		expect(aufklappen.getAttribute('aria-expanded')).toBe('true');
		expect(await screen.findByText(/Notiz: „24 von 25“/)).toBeTruthy();
	});

	// „Zuletzt bereitgestellt“ nennt das zuletzt Bereitgestellte zuerst, wie der Server nach dem
	// Neuladen, auch wenn es die ältere Anfrage war.
	it('stellt das zuletzt Bereitgestellte an den Anfang', async () => {
		const zeilen = [
			{ ...ZEILE, id: 'r1', klasse: '07A' },
			{ ...ZEILE, id: 'r2', klasse: '08B', erstellt_am: '2026-10-02T08:00:00Z' },
			{ ...ZEILE, id: 'r0', klasse: '05C', erledigt: true, erledigt_am: '01.10.2026' }
		];
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				async (/** @type {string} */ url) => ({
					ok: true,
					status: 200,
					json: async () => (String(url).endsWith('/erledigen') ? { mail: 'versendet' } : zeilen)
				})
			)
		);
		const screen = render(KlassensatzReservierungen);
		for (const [klasse, zahl] of [
			['07A', 2],
			['08B', 3]
		]) {
			const li = /** @type {HTMLElement} */ (
				(await screen.findByText(`Klasse ${klasse}`)).closest('li')
			);
			await fireEvent.click(within(li).getByRole('button', { name: 'Bereitstellen' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Bereitstellen & Mail senden' }));
			await screen.findByRole('button', { name: `Zuletzt bereitgestellt: ${zahl}` });
		}
		await fireEvent.click(screen.getByRole('button', { name: /^Zuletzt bereitgestellt/ }));
		const abschnitt = /** @type {HTMLElement} */ (
			document.getElementById('klassensatz-bereitgestellt')
		);
		expect(
			within(abschnitt)
				.getAllByText(/^Klasse /)
				.map((e) => e.textContent)
		).toEqual(['Klasse 08B', 'Klasse 07A', 'Klasse 05C']);
	});

	// Reservieren sperrt nichts: Die zweite Reservierung desselben Titels bekommt, was nach der
	// ersten im Regal bleibt, wie die Lehrkraft es im Portal liest.
	it('zieht am Chip die Reservierungen desselben Titels davor ab', async () => {
		const satz = { titel_id: 't1', titel_name: 'Tschick', verfuegbar: 104, erledigt: false };
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => [
					{ ...satz, id: 'r1', klasse: '11t4', anzahl: 95, erstellt_am: '01.12.2026' },
					{ ...satz, id: 'r2', klasse: '10a', anzahl: 30, erstellt_am: '02.12.2026' }
				]
			})
		);
		const screen = render(KlassensatzReservierungen);
		const [erste, zweite] = await screen.findAllByRole('listitem');
		expect(within(erste).getByText('104 verfügbar')).toBeTruthy();
		expect(within(zweite).getByText('nur 9 frei nach 11t4')).toBeTruthy();
	});

	it('schließt das Fenster auch, wenn jemand anderes schon bereitgestellt hat', async () => {
		const screen = await schliesseAb({ ok: false, status: 404, json: async () => ({}) });
		await fensterZu(screen);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Der Klassensatz war schon bereitgestellt',
			'success'
		);
		expect(screen.queryByText('Natura 7')).toBeNull();
		// Die Zahl am Menüpunkt zählte die Zeile noch mit, die gerade verschwunden ist.
		expect(apiFetch).toHaveBeenCalledWith('/api/reservierungen/klassensatz/anzahl');
	});

	it('schließt das Fenster mit „Abbrechen“, ohne etwas zu schicken', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, status: 200, json: async () => [ZEILE] })
		);
		const screen = render(KlassensatzReservierungen);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bereitstellen' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		expect(screen.queryByRole('button', { name: /Bereitstellen & Mail senden/ })).toBeNull();
		expect(screen.getByRole('button', { name: 'Bereitstellen' })).toBeTruthy();
		expect(
			vi.mocked(apiFetch).mock.calls.filter(([u]) => String(u).endsWith('/erledigen'))
		).toEqual([]);
	});

	// Während die Antwort zur ersten Zeile unterwegs ist, kann das Fenster schon zur zweiten offen sein.
	// Die späte Antwort schließt nur das ihrer eigenen Zeile.
	it.each([
		['Erfolg', { ok: true, status: 200, json: async () => ({ mail: 'versendet' }) }],
		['schon bereitgestellt', { ok: false, status: 404, json: async () => ({}) }]
	])('lässt das Fenster einer anderen Zeile stehen: %s', async (_, antwort) => {
		/** @type {(wert: any) => void} */
		let antworte = () => {};
		vi.mocked(snackbars.addToast).mockReset();
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				(/** @type {string} */ url) =>
					String(url).endsWith('/erledigen')
						? new Promise((fertig) => (antworte = fertig))
						: Promise.resolve({
								ok: true,
								status: 200,
								json: async () => [ZEILE, { ...ZEILE, id: 'r2', klasse: '08B' }]
							})
			)
		);
		const screen = render(KlassensatzReservierungen);
		const [erste] = await screen.findAllByRole('button', { name: 'Bereitstellen' });
		await fireEvent.click(erste);
		await fireEvent.click(screen.getByRole('button', { name: /Bereitstellen & Mail senden/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));

		const buttons = screen.getAllByRole('button', { name: 'Bereitstellen' });
		await fireEvent.click(buttons[buttons.length - 1]);
		expect(
			/** @type {HTMLButtonElement} */ (
				screen.getByRole('button', { name: /Bereitstellen & Mail senden/ })
			).disabled,
			'eine Mail nach der anderen'
		).toBe(true);
		antworte(antwort);

		await waitFor(() => expect(snackbars.addToast).toHaveBeenCalled());
		expect(screen.getByRole('dialog').textContent).toContain('Klasse 08B');
		await waitFor(() =>
			expect(
				screen.getByRole('button', { name: /Bereitstellen & Mail senden/ }),
				'danach ist sie an der Reihe'
			).toHaveProperty('disabled', false)
		);
	});
});

// Die Zahl am Reiter und im Menü läuft weiter; ohne das Nachladen stünde eine neue Reservierung
// nur in ihr und nicht in der Liste darunter.
describe('KlassensatzReservierungen: andere Plätze', () => {
	const ZEILE = { id: 'r1', titel_name: 'Natura 7', klasse: '07A', anzahl: 25, erledigt: false };
	const FERTIG = { ...ZEILE, id: 'r0', klasse: '05C', erledigt: true };
	/** @param {any[]} zeilen @returns {any} */
	const antwort = (zeilen) => ({ ok: true, status: 200, json: async () => zeilen });
	const knoepfe = (/** @type {import('@testing-library/svelte').RenderResult<any>} */ screen) =>
		screen.queryAllByRole('button', { name: 'Bereitstellen' }).length;

	beforeEach(() => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		vi.mocked(apiFetch).mockReset();
	});
	afterEach(() => vi.useRealTimers());

	it('lädt jede halbe Minute neu und zählt für das Menü nur die offenen', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([ZEILE, FERTIG]));
		const screen = render(KlassensatzReservierungen);
		await waitFor(() => expect(knoepfe(screen)).toBe(1));
		expect(uiStore.pendingReservierungen).toBe(1);

		vi.mocked(apiFetch).mockResolvedValue(antwort([ZEILE, { ...ZEILE, id: 'r2' }, FERTIG]));
		vi.advanceTimersByTime(30_000);
		await waitFor(() => expect(knoepfe(screen)).toBe(2));
		expect(uiStore.pendingReservierungen).toBe(2);
	});

	// Der Abruf ging vor dem Bereitstellen los und nennt die Zeile noch offen.
	it('holt eine hier bereitgestellte Zeile nicht zurück', async () => {
		/** @type {(wert: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockResolvedValue(antwort([ZEILE]));
		const screen = render(KlassensatzReservierungen);
		await fireEvent.click(await screen.findByRole('button', { name: 'Bereitstellen' }));
		vi.mocked(apiFetch).mockImplementation((url) => {
			if (/\/(erledigen|anzahl)$/.test(String(url))) return Promise.resolve(antwort([]));
			return new Promise((fertig) => (antworte = fertig));
		});
		vi.advanceTimersByTime(30_000);
		await fireEvent.click(screen.getByRole('button', { name: 'Bereitstellen & Mail senden' }));
		await screen.findByRole('button', { name: 'Zuletzt bereitgestellt: 1' });

		antworte(antwort([ZEILE]));
		await new Promise((weiter) => setTimeout(weiter));
		expect(knoepfe(screen)).toBe(0);
	});
});

// Die Tür verlangt handle_requests, nicht „Meldungen erledigen“: Ohne das Recht lehnte sie das
// Bereitstellen mit 403 ab, und der Knopf steht nicht da; mit ihm steht er da, auch ohne bestellen zu
// dürfen.
describe('KlassensatzReservierungen: Recht zum Erledigen', () => {
	it.each([
		[['view_orders'], false],
		[['view_orders', 'create_orders', 'handle_reports'], false],
		[['view_orders', 'handle_requests'], true]
	])('mit %j steht „Bereitstellen“ da: %s', async (permissions, da) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => [
					{
						id: 'r1',
						titel_name: 'Natura 7',
						klasse: '07A',
						anzahl: 25,
						verfuegbar: 30,
						erledigt: false,
						erstellt_am: '2026-10-01T08:00:00Z'
					}
				]
			})
		);
		const screen = render(KlassensatzReservierungen);
		expect(await screen.findByText('Natura 7')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Bereitstellen' }) !== null).toBe(da);
	});
});

// Die Bibliothek holt die Bücher aus dem Regal: Vorn steht das Buch, gleich darunter die Klasse,
// in der offenen Liste wie in „Zuletzt bereitgestellt".
describe('KlassensatzReservierungen: das Buch der Reservierung', () => {
	/** @param {Record<string, any>} felder */
	async function zeile(felder) {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'admin', permissions: ['*'] });
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				status: 200,
				json: async () => [
					{
						id: 'r1',
						titel_name: 'Natura 7',
						isbn: '9783120000001',
						cover_url: 'https://c.invalid/n.jpg',
						klasse: '07A',
						anzahl: 25,
						verfuegbar: 30,
						angefordert_von: 'A. Beispiel',
						erledigt: false,
						erstellt_am: '01.12.2026',
						...felder
					}
				]
			})
		);
		const s = render(KlassensatzReservierungen);
		// Das Bereitgestellte steht zugeklappt; nachgeschlagen wird mit einem Klick.
		if (felder.erledigt) {
			await fireEvent.click(await s.findByRole('button', { name: /^Zuletzt bereitgestellt/ }));
		}
		const li = await s.findByRole('listitem');
		return { li, text: li.textContent?.replace(/\s+/g, ' ').trim() };
	}

	it.each([
		['offen', {}],
		['bereitgestellt', { erledigt: true }]
	])('zeigt das Cover: %s', async (_, felder) => {
		const { li } = await zeile(felder);
		expect(within(li).getByRole('button', { name: 'Cover von Natura 7 anzeigen' })).toBeTruthy();
		expect(li.querySelector('img')?.getAttribute('src')).toBe(
			'/api/images/cover?isbn=9783120000001&url=https%3A%2F%2Fc.invalid%2Fn.jpg'
		);
	});

	it('nennt an der offenen Klasse, Person, Tag, Zitat, Bestand und Menge', async () => {
		const { text } = await zeile({ notiz: 'bitte bis Montag' });
		expect(text).toContain('Klasse 07A · A. Beispiel · 01.12.2026 · „bitte bis Montag“');
		expect(text).toContain('30 verfügbar');
		expect(text).toMatch(/25 ?Exemplare/);
	});

	it('nennt an der bereitgestellten Klasse, Person, Tag, Notiz und Menge, ohne Aktion', async () => {
		const { li, text } = await zeile({
			anzahl: 1,
			erledigt: true,
			erledigt_am: '02.12.2026',
			erledigt_notiz: '24 von 25'
		});
		expect(text).toContain('Klasse 07A · A. Beispiel · 02.12.2026 · Notiz: „24 von 25“');
		expect(text).toMatch(/1 ?Exemplar$/);
		expect(within(li).queryByRole('button', { name: 'Bereitstellen' })).toBeNull();
	});

	it('sagt ohne Tag und Notiz nur Klasse und Person', async () => {
		const { text } = await zeile({ erledigt: true, titel_name: 'N' });
		expect(text).toMatch(/Klasse 07A · A\. Beispiel ?25 ?Exemplare$/);
	});
});

// Die Bücherei holt die Sätze mit dem Blatt in der Hand: darauf steht, was offen ist, nicht
// „Zuletzt bereitgestellt".
describe('KlassensatzReservierungen: Liste drucken', () => {
	const OFFEN = {
		id: 'r1',
		titel_name: 'Natura 7',
		klasse: '07A',
		anzahl: 25,
		verfuegbar: 30,
		erledigt: false,
		erstellt_am: '2026-10-01T08:00:00Z'
	};
	const ERLEDIGT = {
		id: 'r2',
		titel_name: 'Fokus Physik 8',
		klasse: '08B',
		anzahl: 28,
		verfuegbar: 28,
		erledigt: true,
		erledigt_am: '02.10.2026',
		erstellt_am: '2026-09-30T08:00:00Z'
	};

	/** @param {any[]} liste */
	function zeige(liste) {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(snackbars.addToast).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, status: 200, json: async () => liste })
		);
		return render(KlassensatzReservierungen);
	}

	afterEach(() => {
		vi.restoreAllMocks();
	});

	it('druckt die offenen Reservierungen, nicht die bereitgestellten', async () => {
		const screen = zeige([OFFEN, ERLEDIGT]);
		await screen.findByText('Natura 7');

		await fireEvent.click(screen.getByRole('button', { name: 'Liste drucken' }));

		const [liste] = vi.mocked(druckeListe).mock.lastCall ?? [];
		expect(liste?.titel).toBe('Klassensatz-Reservierungen');
		expect(liste?.zeilen).toHaveLength(1);
		expect(JSON.stringify(liste?.zeilen)).toContain('Natura 7');
	});

	it('sperrt „Liste drucken“, solange niemand wartet', async () => {
		const screen = zeige([ERLEDIGT]);
		await screen.findByText('Keine offenen Klassensatz-Reservierungen');
		expect(screen.getByRole('button', { name: 'Liste drucken' })).toHaveProperty('disabled', true);
	});
});
