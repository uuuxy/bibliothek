import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, cleanup } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

// Der Verlassen-Schutz der Seite fragt, was das Formular hier meldet.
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

import { apiFetch } from '../../apiFetch.js';
import AltsoftwarePaket from './AltsoftwarePaket.svelte';
import { AltsoftwarePaket as Uebernahme } from './altsoftwarePaket.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';

const ergebnis = {
	probelauf: true,
	beendet: '2026-11-28T20:15:00+01:00',
	erstellt: '2026-11-28T20:00:00+01:00',
	meldung: '',
	vollstaendig: true,
	titel: 1234,
	exemplare: 5678,
	exemplare_bestellt: 3,
	exemplare_gesperrt: 1,
	exemplare_bedarf: 2,
	schueler: 321,
	kollegium: 12,
	leser_gesperrt: 0,
	leser_leer: 1,
	fotos: 300,
	fotos_fehlen: 0,
	ausleihen: 1,
	ausleihen_fehlen: 0,
	ausleihen_frueher: 55,
	ausgesondert: 9,
	bestellungen: 1,
	altdaten_zeilen: 2468,
	warnungen: 7,
	fehler: 0
};

/** @param {Partial<typeof ergebnis>} [mit] */
const fertig = (mit = {}) => ({
	laeuft: false,
	probelauf: true,
	schritt: '',
	ergebnis: { ...ergebnis, ...mit },
	leer: mit.probelauf !== false
});
const leer = { laeuft: false, probelauf: false, schritt: '', ergebnis: null, leer: true };
const laeuft = { laeuft: true, probelauf: true, schritt: 'Leser', ergebnis: null, leer: true };

// Der Server der Seite: Der Stand wechselt mit jeder Abfrage, ein POST antwortet, was der Test sagt.
/** @type {any[]} */
let staende = [];
/** @type {any} */
let antwortAufPost = null;
/** @type {{ probelauf: string, passwort: string, datei: string }[]} */
let gesendet = [];

beforeEach(() => {
	vi.useFakeTimers();
	staende = [leer];
	antwortAufPost = serverAntwort(202, laeuft);
	gesendet = [];
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockImplementation(async (_url, options) => {
		if (options?.method === 'POST') {
			const f = /** @type {FormData} */ (options.body);
			gesendet.push({
				probelauf: String(f.get('probelauf')),
				passwort: String(f.get('passwort')),
				datei: /** @type {File} */ (f.get('file')).name
			});
			return antwortAufPost;
		}
		return serverAntwort(200, staende.length > 1 ? staende.shift() : staende[0]);
	});
});

afterEach(() => {
	cleanup();
	vi.useRealTimers();
});

/** @param {any} screen @param {string} name */
async function waehleDatei(screen, name) {
	const feld = /** @type {HTMLInputElement} */ (screen.getByTestId('altsoftwarepaket-datei'));
	const datei = new File(['x'], name);
	Object.defineProperty(feld, 'files', { value: [datei], configurable: true });
	await fireEvent.change(feld);
}

/** @param {any} screen @param {string} text */
const tippePasswort = (screen, text) =>
	fireEvent.input(screen.getByLabelText(/Passwort der Datei/), { target: { value: text } });

/** @param {any} screen */
const passwortFeld = (screen) =>
	/** @type {HTMLInputElement} */ (screen.getByLabelText(/Passwort der Datei/));

/** @param {any} screen @param {string} name */
const knopf = (screen, name) => screen.getByRole('button', { name });

// Laden und Aufhören besorgt die Seite darüber (Datenverwaltung.test.js).
async function seite() {
	const paket = new Uebernahme();
	paket.lade();
	const screen = render(AltsoftwarePaket, { paket });
	await vi.advanceTimersByTimeAsync(0);
	return screen;
}

/** Bis zum durchgegangenen Probelauf. */
async function mitProbelauf() {
	const screen = await seite();
	await waehleDatei(screen, 'Uebernahme.altsoftware');
	await tippePasswort(screen, 'geheim');
	staende = [laeuft, fertig()];
	await fireEvent.click(knopf(screen, 'Probelauf starten'));
	await vi.advanceTimersByTimeAsync(2100);
	return screen;
}

describe('AltsoftwarePaket: erst der Probelauf, dann die Übernahme', () => {
	it('schickt beim Probelauf Datei und Passwort und zeigt, was ankäme', async () => {
		const screen = await mitProbelauf();
		expect(gesendet).toEqual([
			{ probelauf: 'true', passwort: 'geheim', datei: 'Uebernahme.altsoftware' }
		]);
		expect(screen.getByText('1.234 Titel und 5.678 Exemplare')).toBeTruthy();
		expect(
			screen.getByText(
				'3 bestellt, sie stehen im Wareneingang. 1 gesperrt, der Grund steht an der Buchakte. Dazu 2 nur als Bedarf erfasst, also ohne Buch.'
			)
		).toBeTruthy();
		expect(screen.getByText('321 Schüler und 12 im Kollegium')).toBeTruthy();
		expect(screen.getByText('Dazu 1 leere ohne Namen')).toBeTruthy();
		expect(screen.getByText('300 Fotos')).toBeTruthy();
		expect(screen.getByText('1 Ausleihe')).toBeTruthy();
		expect(screen.getByText('Dazu 55 frühere')).toBeTruthy();
		expect(screen.getByText('9 ausgesonderte Bücher')).toBeTruthy();
		expect(screen.getByText('Sie stehen im Abgangsbuch')).toBeTruthy();
		expect(screen.getByText('1 Bestellung')).toBeTruthy();
		expect(screen.getByText('Sie stehen in der Bestellhistorie')).toBeTruthy();
		expect(screen.getByText('2.468 weitere Zeilen')).toBeTruthy();
		expect(screen.getByText('0 Fehler und 7 Warnungen')).toBeTruthy();
		expect(screen.getByText(/^Probelauf am 28\.11\.2026/)).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Protokoll ansehen' }).getAttribute('href')).toBe(
			'/api/import/altsoftware-paket/protokoll'
		);
	});

	it('bietet die Übernahme erst nach dem Probelauf an', async () => {
		const screen = await seite();
		await waehleDatei(screen, 'Uebernahme.altsoftware');
		await tippePasswort(screen, 'geheim');
		expect(screen.queryByRole('button', { name: 'Jetzt übernehmen' })).toBeNull();
	});

	it('übernimmt die geprüfte Datei und bietet es danach nicht noch einmal an', async () => {
		const screen = await mitProbelauf();
		antwortAufPost = serverAntwort(202, { ...laeuft, probelauf: false });
		staende = [fertig({ probelauf: false })];
		await fireEvent.click(knopf(screen, 'Jetzt übernehmen'));
		await vi.advanceTimersByTimeAsync(100);
		expect(gesendet[1]).toEqual({
			probelauf: 'false',
			passwort: 'geheim',
			datei: 'Uebernahme.altsoftware'
		});
		expect(screen.getByText(/^Übernommen am 28\.11\.2026/)).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Jetzt übernehmen' })).toBeNull();
		// Nach der Übernahme ist das Passwort verbraucht und nichts mehr ungespeichert.
		expect(passwortFeld(screen).value).toBe('');
		expect(ungespeichert()).toBe(false);
	});

	it('behält das Passwort, wenn der Server die Übernahme abweist', async () => {
		const screen = await mitProbelauf();
		antwortAufPost = serverAntwort(409, { error: 'Es läuft schon eine Übernahme' });
		await fireEvent.click(knopf(screen, 'Jetzt übernehmen'));
		await vi.advanceTimersByTimeAsync(100);
		expect(passwortFeld(screen).value).toBe('geheim');
	});

	it('eine andere Datei braucht ihren eigenen Probelauf', async () => {
		const screen = await mitProbelauf();
		expect(knopf(screen, 'Jetzt übernehmen')).toBeTruthy();
		await waehleDatei(screen, 'Andere.altsoftware');
		expect(screen.queryByRole('button', { name: 'Jetzt übernehmen' })).toBeNull();
	});

	it('nach einem gescheiterten Probelauf gibt es nichts zu übernehmen', async () => {
		const screen = await seite();
		await waehleDatei(screen, 'Uebernahme.altsoftware');
		await tippePasswort(screen, 'geheim');
		const meldung = 'Das Paket ließ sich nicht einspielen. Es ist nichts geschrieben.';
		staende = [fertig({ meldung, vollstaendig: false })];
		await fireEvent.click(knopf(screen, 'Probelauf starten'));
		await vi.advanceTimersByTimeAsync(100);
		expect(screen.getByRole('alert').textContent).toContain(meldung);
		expect(screen.queryByRole('button', { name: 'Jetzt übernehmen' })).toBeNull();
		expect(screen.queryByText('321 Schüler und 12 im Kollegium')).toBeNull();
	});

	// Hält der Lauf sofort an, ist er zu Ende, bevor die Antwort auf den Start hinausgeht.
	it('zeigt das Ergebnis auch, wenn der Lauf schon vor der Antwort zu Ende war', async () => {
		const screen = await seite();
		await waehleDatei(screen, 'Uebernahme.altsoftware');
		await tippePasswort(screen, 'geheim');
		antwortAufPost = serverAntwort(202, { ...laeuft, laeuft: false, schritt: '' });
		staende = [fertig()];
		await fireEvent.click(knopf(screen, 'Probelauf starten'));
		await vi.advanceTimersByTimeAsync(0);
		expect(screen.getByText('321 Schüler und 12 im Kollegium')).toBeTruthy();
		expect(knopf(screen, 'Jetzt übernehmen')).toBeTruthy();
	});
});

describe('AltsoftwarePaket: was dazwischenkommt', () => {
	it('verlangt das Passwort am Feld und schickt nichts', async () => {
		const screen = await seite();
		await waehleDatei(screen, 'Uebernahme.altsoftware');
		expect(passwortFeld(screen).getAttribute('aria-invalid'), 'vor dem Klick').not.toBe('true');
		expect(ungespeichert()).toBe(false);
		await fireEvent.click(knopf(screen, 'Probelauf starten'));
		await vi.advanceTimersByTimeAsync(0);
		expect(gesendet).toEqual([]);
		expect(passwortFeld(screen).getAttribute('aria-invalid')).toBe('true');
		expect(screen.getByText('Bitte das Passwort eingeben, das zur Datei gehört')).toBeTruthy();
		await tippePasswort(screen, 'geheim');
		expect(ungespeichert()).toBe(true);
		expect(screen.queryByText('Bitte das Passwort eingeben, das zur Datei gehört')).toBeNull();
		expect(document.activeElement).toBe(passwortFeld(screen));
	});

	it('nennt die Meldung des Servers', async () => {
		const screen = await seite();
		await waehleDatei(screen, 'Uebernahme.altsoftware');
		await tippePasswort(screen, 'falsch');
		const meldung = 'Das Passwort passt nicht zu dieser Datei, oder die Datei ist beschädigt';
		antwortAufPost = serverAntwort(400, { error: meldung });
		await fireEvent.click(knopf(screen, 'Probelauf starten'));
		await vi.advanceTimersByTimeAsync(0);
		expect(screen.getByRole('alert').textContent).toContain(meldung);
		// Die Meldung gehört zu dieser Datei, nicht zur nächsten.
		await waehleDatei(screen, 'Andere.altsoftware');
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('zeigt einen Lauf, der schon arbeitet, und danach sein Ergebnis', async () => {
		staende = [laeuft, laeuft, fertig()];
		const screen = await seite();
		expect(screen.getByRole('status').textContent).toContain('Der Probelauf läuft: Leser');
		expect(knopf(screen, 'Probelauf starten')).toHaveProperty('disabled', true);
		await vi.advanceTimersByTimeAsync(4100);
		expect(screen.getByText('321 Schüler und 12 im Kollegium')).toBeTruthy();
		// Zu diesem Ergebnis gehört keine Datei dieser Seite.
		expect(screen.queryByRole('button', { name: 'Jetzt übernehmen' })).toBeNull();
	});

	it('fragt weiter, wenn der Server eine Abfrage lang nicht antwortet', async () => {
		const screen = await seite();
		await waehleDatei(screen, 'Uebernahme.altsoftware');
		await tippePasswort(screen, 'geheim');
		staende = [laeuft, fertig()];
		await fireEvent.click(knopf(screen, 'Probelauf starten'));
		await vi.advanceTimersByTimeAsync(100);
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Keine Verbindung zum Server'));
		await vi.advanceTimersByTimeAsync(2000);
		expect(screen.getByRole('status').textContent).toContain('Der Probelauf läuft');
		await vi.advanceTimersByTimeAsync(2000);
		expect(screen.getByText('321 Schüler und 12 im Kollegium')).toBeTruthy();
	});
});
