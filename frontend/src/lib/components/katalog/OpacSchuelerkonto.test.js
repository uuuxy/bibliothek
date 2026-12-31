import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import OpacSuche from './OpacSuche.svelte';
import { ABMELDEN_NACH_MS } from './eigenesKonto.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { programmstand } from '../../stores/programmstand.svelte.js';
import { schule } from '../../stores/schule.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

// Das Schülerkonto im Katalog, am Bauteil der ganzen Seite: Der Server ist nachgestellt, er merkt
// sich Vormerkungen wie der echte (internal/api/portal/schuelerkonto_pg_test.go).

const KONTO = '/api/public/schuelerkonto';
const TREFFER = [
	{ id: 'frei', titel: 'Momo', autor: '', verfuegbar: 1, gesamt: 2, vormerkbar: true },
	{
		id: 'weg',
		titel: 'Tschick',
		autor: 'Wolfgang Herrndorf',
		verfuegbar: 0,
		gesamt: 1,
		vormerkbar: true
	},
	{ id: 'gesperrt', titel: 'Atlas', autor: '', verfuegbar: 0, gesamt: 1, vormerkbar: false }
];

/** @param {any} daten @param {number} [status] */
const antwort = (daten, status = 200) =>
	new Response(JSON.stringify(daten), { status, headers: { 'X-Treffer-Gesamt': '2' } });

/** @type {{ konto: boolean, treffer: any[], vormerkungen: any[], ausleihen: any[], tokenGilt: boolean, schule: () => Response | null, anmelden: () => Response | null, laden: () => Response | null, vormerken: () => Response | null }} */
let server;
/** @type {ReturnType<typeof vi.fn>} */
let abruf;

beforeEach(() => {
	document.cookie = 'csrf_token=probe';
	server = {
		konto: true,
		treffer: TREFFER,
		vormerkungen: [],
		ausleihen: [
			{
				ausleihe_id: 'a1',
				barcode_id: 'B-00012',
				titel: 'Krabat',
				ist_geraet: false,
				rueckgabe_frist: '2020-02-03'
			},
			{
				ausleihe_id: 'a2',
				barcode_id: 'G-00003',
				titel: 'Tablet 3',
				ist_geraet: true,
				rueckgabe_frist: '2099-05-04'
			}
		],
		tokenGilt: true,
		schule: () => null,
		anmelden: () => null,
		laden: () => null,
		vormerken: () => null
	};
	abruf = vi.fn(async (/** @type {string} */ url, /** @type {any} */ optionen = {}) => {
		if (url === '/api/public/schule')
			return (
				server.schule() ??
				antwort({ name: 'Testschule', strasse: '', plz: '', ort: '', schuelerkonto: server.konto })
			);
		if (url === '/api/public/opac/neu') return antwort([]);
		if (url.startsWith('/api/public/opac/suche')) return antwort(server.treffer);
		if (url === `${KONTO}/anmelden`) {
			const spaet = server.anmelden();
			if (spaet) return spaet;
			const { benutzername, passwort } = JSON.parse(optionen.body);
			return benutzername === 'mia.muster' && passwort === 'geheim'
				? antwort({ token: 'tok-mia' })
				: antwort({ error: 'Benutzername oder Passwort stimmt nicht' }, 401);
		}
		if (optionen.headers?.Authorization !== 'Bearer tok-mia' || !server.tokenGilt)
			return antwort({ error: 'Nicht angemeldet. Bitte neu anmelden.' }, 401);
		if (url === KONTO) return server.laden() ?? antwort(meinKonto());
		if (optionen.method === 'POST') {
			const abgelehnt = server.vormerken();
			if (abgelehnt) return abgelehnt;
			const { titel_id } = JSON.parse(optionen.body);
			const titel = server.treffer.find((t) => t.id === titel_id)?.titel;
			server.vormerkungen = [
				...server.vormerkungen,
				{ id: `v-${titel_id}`, titel_id, titel, status: 'wartend', erstellt_am: '2026-12-01' }
			];
			return antwort({ id: `v-${titel_id}` }, 201);
		}
		server.vormerkungen = server.vormerkungen.filter((v) => !url.endsWith(`/${v.id}`));
		return antwort({ success: true });
	});
	vi.stubGlobal('fetch', abruf);
});

afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	schule.name = '';
	schule.schuelerkonto = false;
	programmstand.eigener = '';
	programmstand.server = '';
	snackbars.toasts = [];
	bestaetigungStore.antworten(false);
});

const meinKonto = () => ({
	name: 'Mia Muster',
	klasse: '07A',
	ausleihen: server.ausleihen,
	vormerkungen: server.vormerkungen
});

const meldung = () => snackbars.toasts[0]?.message;
/** @param {string} methode @param {string} [pfad] */
const anfragen = (methode, pfad = `${KONTO}/vormerkungen`) =>
	abruf.mock.calls.filter(
		([url, optionen]) => url.startsWith(pfad) && (optionen?.method ?? 'GET') === methode
	);

async function oeffneKatalog() {
	const seite = render(OpacSuche);
	await seite.findByLabelText('Benutzername');
	return seite;
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
async function suche(seite) {
	await fireEvent.input(seite.getByRole('searchbox'), { target: { value: 'Buch' } });
	await seite.findByRole('heading', { name: 'Tschick' });
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite @param {string} [passwort] @param {string} [name] */
async function meldeAn(seite, passwort = 'geheim', name = 'mia.muster') {
	const tippe = (/** @type {string} */ feld, /** @type {string} */ value) =>
		fireEvent.input(seite.getByLabelText(feld), { target: { value } });
	await tippe('Benutzername', name);
	await tippe('Passwort', passwort);
	await fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));
}

/** Meldet Mia an; danach steht sie im Kopf. @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
async function kommeHinein(seite) {
	await meldeAn(seite);
	await seite.findByText('Mia Muster, Klasse 07A');
}

/** Meldet Mia an und sucht. @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
async function oeffneSuche(seite) {
	await kommeHinein(seite);
	await suche(seite);
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite @param {string} name */
const waehle = (seite, name) => fireEvent.click(seite.getByRole('tab', { name }));

/** Meldet Mia an und öffnet ihre Ausleihen. @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
async function oeffneAusleihen(seite) {
	await kommeHinein(seite);
	await waehle(seite, 'Deine Ausleihen');
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
const offenerReiter = (seite) => seite.getByRole('tab', { selected: true }).textContent?.trim();

/** Lässt den Server an dieser Tür erst antworten, wenn der Rückgabewert gerufen wird. @param {'schule' | 'anmelden' | 'laden' | 'vormerken'} tuer */
function haltAuf(tuer) {
	/** @type {(r: Response) => void} */
	let antworte = () => {};
	server[tuer] = () => /** @type {any} */ (new Promise((fertig) => (antworte = fertig)));
	return async (/** @type {Response} */ spaet) => {
		antworte(spaet);
		server[tuer] = () => null;
		await new Promise((fertig) => setTimeout(fertig));
	};
}

const verlasseSeite = () => fireEvent(window, new Event('pagehide'));

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
const meldeAb = (seite) => fireEvent.click(seite.getByRole('button', { name: 'Abmelden' }));

/**
 * Merkt „Tschick“ vor und meldet sich ab, bevor der Server antwortet.
 * @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite @param {Response} spaet
 * @param {() => Promise<unknown>} [davor] was bis zur Antwort noch geschieht
 */
async function meldeVorDerAntwortAb(seite, spaet, davor) {
	await oeffneSuche(seite);
	const antworte = haltAuf('vormerken');
	await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));
	await meldeAb(seite);
	await davor?.();
	await antworte(spaet);
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
const zeilen = (seite) =>
	seite.getAllByRole('listitem').map((li) => li.textContent?.replace(/\s+/g, ' ').trim());

describe('Katalog ohne Schülerkonto', () => {
	it('bleibt offen: keine Anmeldung, keine Reiter, kein „Reservieren“, der Hinweis zum Datenschutz', async () => {
		server.konto = false;
		const seite = render(OpacSuche);
		await seite.findByText('Testschule');
		await suche(seite);

		expect(seite.queryByLabelText('Benutzername')).toBeNull();
		expect(seite.queryByRole('tab')).toBeNull();
		expect(seite.queryByRole('button', { name: /reservieren/i })).toBeNull();
		expect(seite.getByText('Öffentlicher Medienkatalog')).toBeTruthy();
		expect(seite.getByText('DSGVO-konform · Keine Namen sichtbar')).toBeTruthy();
	});

	it('bleibt offen, wenn der Server nicht sagt, ob es das Schülerkonto gibt', async () => {
		server.schule = () => antwort({ error: 'Gestört' }, 500);
		const seite = render(OpacSuche);
		await seite.findByText('Schulbibliothek');
		expect(seite.queryByLabelText('Benutzername')).toBeNull();
		await suche(seite);
	});
});

describe('Katalog mit Schülerkonto: Anmeldung', () => {
	it('beginnt damit: Vorher ist vom Katalog nichts zu sehen und nichts geholt', async () => {
		const antworte = haltAuf('schule');
		const seite = render(OpacSuche);
		const leer = () => ['searchbox', 'tab'].every((rolle) => !seite.queryByRole(rolle));
		expect(seite.getByRole('progressbar', { name: 'Katalog lädt' })).toBeTruthy();
		expect(seite.queryByLabelText('Benutzername')).toBeNull();
		expect(leer()).toBe(true);

		await antworte(antwort({ name: 'Testschule', schuelerkonto: true }));
		expect(document.activeElement).toBe(seite.getByLabelText('Benutzername'));
		expect(seite.getByRole('heading', { level: 1 }).textContent).toBe('Anmelden');
		expect(seite.getByText('Zum Katalog mit deinen Zugangsdaten vom Schulportal')).toBeTruthy();
		expect(seite.queryByText(/demo/i), 'der Demo-Zugang steht nur beim Vorführen da').toBeNull();
		expect(leer()).toBe(true);
		expect(anfragen('GET', '/api/public/opac')).toHaveLength(0);
	});

	it('öffnet die Suche mit dem Cursor im Feld und nennt im Kopf, wer angemeldet ist', async () => {
		const seite = await oeffneKatalog();
		await kommeHinein(seite);

		expect(offenerReiter(seite)).toBe('Bücher suchen');
		expect(document.activeElement).toBe(seite.getByRole('searchbox'));
		expect(seite.getByText('Medienkatalog')).toBeTruthy();
		expect(seite.queryByText(/Keine Namen sichtbar/)).toBeNull();
		expect(seite.queryByText(/Demo/), 'nur beim erfundenen Kind').toBeNull();
	});

	it('nennt ein falsches Passwort und leert nur das Passwortfeld', async () => {
		const seite = await oeffneKatalog();
		await meldeAn(seite, 'falsch');

		expect((await seite.findByRole('alert')).textContent?.trim()).toBe(
			'Benutzername oder Passwort stimmt nicht'
		);
		expect(seite.getByLabelText('Passwort')).toHaveProperty('value', '');
		expect(seite.getByLabelText('Benutzername')).toHaveProperty('value', 'mia.muster');
	});

	/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
	const schickeLeerAb = (seite) => fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));

	it('führt zum leeren Feld, sagt dort, was fehlt, und fragt den Server nicht', async () => {
		const seite = await oeffneKatalog();
		const [name, passwort] = ['Benutzername', 'Passwort'].map((feld) => seite.getByLabelText(feld));
		passwort.focus();
		await schickeLeerAb(seite);
		expect(seite.getByText('Bitte deinen Benutzernamen eintragen')).toBeTruthy();
		expect(document.activeElement).toBe(name);

		await fireEvent.input(name, { target: { value: 'mia.muster' } });
		await schickeLeerAb(seite);
		expect(seite.getByText('Bitte dein Passwort eintragen')).toBeTruthy();
		expect(document.activeElement).toBe(passwort);
		expect(anfragen('POST', `${KONTO}/anmelden`)).toHaveLength(0);
	});

	it('nimmt den Benutzernamen auch mit dem Leerzeichen, das die Handy-Tastatur anhängt', async () => {
		const seite = await oeffneKatalog();
		await meldeAn(seite, 'geheim', 'mia.muster ');
		expect(await seite.findByText('Mia Muster, Klasse 07A')).toBeTruthy();
	});

	/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
	async function scanneAusweis(seite) {
		const feld = seite.getByLabelText('Benutzername');
		for (const key of ['A', '-', '1', '0', '4', '7', '1', '1', 'Enter'])
			await fireEvent.keyDown(feld, { key });
	}

	it('nimmt einen gescannten Ausweis nicht als Anmeldung und sagt, was gilt', async () => {
		const seite = await oeffneKatalog();
		await scanneAusweis(seite);

		expect(seite.getByRole('alert').textContent?.trim()).toBe(
			'Scan erkannt: Bitte Benutzername und Passwort eintippen'
		);
		await kommeHinein(seite);
	});

	it('sagt vor und nach der Anmeldung, dass eine neue Fassung eingespielt ist', async () => {
		programmstand.eigener = 'alt';
		programmstand.server = 'neu';
		const hinweis = 'Eine neue Fassung des Programms ist eingespielt';
		const seite = await oeffneKatalog();
		expect(seite.getAllByText(hinweis)).toHaveLength(1);
		await kommeHinein(seite);
		expect(seite.getAllByText(hinweis)).toHaveLength(1);
	});

	it.each([
		['fünf Minuten nichts tut', () => vi.advanceTimersByTimeAsync(ABMELDEN_NACH_MS)],
		['die Seite verlässt', verlasseSeite]
	])('leert die halb ausgefüllte Anmeldung, wenn jemand %s', async (_, gehe) => {
		const seite = await oeffneKatalog();
		vi.useFakeTimers({ shouldAdvanceTime: true });
		await meldeAn(seite, 'falsch');
		await seite.findByRole('alert');
		seite.getByLabelText('Passwort').focus();
		await fireEvent.input(seite.getByLabelText('Passwort'), { target: { value: 'geheim' } });
		await gehe();

		expect(seite.queryByRole('alert')).toBeNull();
		expect(seite.getByLabelText('Benutzername')).toHaveProperty('value', '');
		expect(seite.getByLabelText('Passwort')).toHaveProperty('value', '');
		// Der Nächste tippte seinen Benutzernamen sonst ins Passwortfeld.
		expect(document.activeElement).toBe(seite.getByLabelText('Benutzername'));
	});

	it.each([
		['Scan erkannt: Bitte Benutzername und Passwort eintippen', scanneAusweis],
		['Bitte deinen Benutzernamen eintragen', schickeLeerAb]
	])('lässt „%s“ keine fünf Minuten für den Nächsten stehen', async (hinweis, loeseAus) => {
		const seite = await oeffneKatalog();
		vi.useFakeTimers({ shouldAdvanceTime: true });
		await loeseAus(seite);
		expect(seite.getByText(hinweis)).toBeTruthy();
		await vi.advanceTimersByTimeAsync(ABMELDEN_NACH_MS);
		expect(seite.queryByText(hinweis)).toBeNull();
	});

	it.each([
		['Anmeldung', antwort({ token: 'tok-mia' })],
		['Absage', antwort({ error: 'Benutzername oder Passwort stimmt nicht' }, 401)]
	])('verwirft eine %s, die erst nach dem Verlassen der Seite kommt', async (_, spaet) => {
		const seite = await oeffneKatalog();
		const antworte = haltAuf('anmelden');
		await meldeAn(seite);
		await verlasseSeite();
		expect(seite.getByRole('button', { name: 'Anmelden' })).toHaveProperty('disabled', false);
		await antworte(spaet);

		expect(seite.queryByRole('searchbox')).toBeNull();
		expect(seite.queryByRole('alert')).toBeNull();
		await kommeHinein(seite);
	});

	it('zeigt dem Nächsten kein Konto, das erst nach dem Verlassen der Seite ankommt', async () => {
		const seite = await oeffneKatalog();
		const antworte = haltAuf('laden');
		await meldeAn(seite);
		await waitFor(() => expect(anfragen('GET', KONTO)).toHaveLength(1));
		await verlasseSeite();
		await antworte(antwort(meinKonto()));

		expect(seite.queryByText('Mia Muster, Klasse 07A')).toBeNull();
		expect(seite.getByRole('button', { name: 'Anmelden' })).toHaveProperty('disabled', false);
	});

	it('lässt die Anmeldung des Nächsten laufen, wenn die Antwort an den Vorigen kommt', async () => {
		const seite = await oeffneKatalog();
		const antworteDemVorigen = haltAuf('anmelden');
		await meldeAn(seite);
		expect(seite.getByRole('button', { name: 'Anmelden …' })).toHaveProperty('disabled', true);
		await verlasseSeite();
		const antworte = haltAuf('anmelden');
		await meldeAn(seite);
		await antworteDemVorigen(antwort({ token: 'tok-mia' }));

		expect(seite.queryByRole('searchbox')).toBeNull();
		expect(seite.queryByRole('button', { name: 'Anmelden' })).toBeNull();
		await antworte(antwort({ token: 'tok-mia' }));
		await seite.findByText('Mia Muster, Klasse 07A');
	});
});

describe('Katalog mit Schülerkonto: Deine Ausleihen', () => {
	it('zeigt die Bücher mit Barcode und dem Tag der Rückgabe', async () => {
		const seite = await oeffneKatalog();
		await oeffneAusleihen(seite);
		expect(zeilen(seite)).toEqual([
			'K Krabat Barcode B-00012 · Zurück bis 03.02.2020 Überfällig',
			'Tablet 3 Barcode G-00003 · Zurück bis 04.05.2099'
		]);
		expect(seite.queryByText('Reserviert')).toBeNull();
	});

	it.each(['Bücher suchen', 'Deine Ausleihen'])(
		'„Abmelden“ führt aus „%s“ zur Anmeldung; der Nächste beginnt mit der leeren Suche',
		async (reiter) => {
			const seite = await oeffneKatalog();
			await oeffneSuche(seite);
			await waehle(seite, reiter);
			await meldeAb(seite);

			for (const text of ['Mia Muster, Klasse 07A', 'Krabat', 'Tschick'])
				expect(seite.queryByText(text)).toBeNull();
			expect(document.activeElement).toBe(seite.getByLabelText('Benutzername'));
			await kommeHinein(seite);
			expect(offenerReiter(seite)).toBe('Bücher suchen');
			expect(seite.getByRole('searchbox')).toHaveProperty('value', '');
		}
	);

	it('fragt nach dem Abmelden nicht mehr nach dem zuletzt getippten Wort', async () => {
		const seite = await oeffneKatalog();
		await kommeHinein(seite);
		vi.useFakeTimers({ shouldAdvanceTime: true });
		await fireEvent.input(seite.getByRole('searchbox'), { target: { value: 'Buch' } });
		await meldeAb(seite);
		await vi.advanceTimersByTimeAsync(1000);
		expect(anfragen('GET', '/api/public/opac/suche')).toHaveLength(0);
	});

	it('meldet beim Verlassen der Seite ab: Der Zurück-Knopf zeigt nicht das Kind davor', async () => {
		server.vormerkungen = [
			{ id: 'v1', titel_id: 'weg', titel: 'Tschick', status: 'wartend', erstellt_am: '2026-12-01' }
		];
		const seite = await oeffneKatalog();
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Reservierung löschen' }));
		await waitFor(() => expect(bestaetigungStore.anfrage).toBeTruthy());
		await verlasseSeite();

		expect(seite.queryByText('Krabat')).toBeNull();
		expect(seite.getByLabelText('Benutzername')).toBeTruthy();
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(anfragen('DELETE')).toHaveLength(0);
	});

	it.each([
		['verlassen', verlasseSeite],
		['abgemeldet', meldeAb]
	])(
		'nimmt das Vormerken des Nächsten an, bevor der Server dem Vorigen geantwortet hat (%s)',
		async (_, gehe) => {
			const seite = await oeffneKatalog();
			await oeffneSuche(seite);
			const antworteDemVorigen = haltAuf('vormerken');
			const knopf = () => seite.getByRole('button', { name: 'Tschick reservieren' });
			await fireEvent.click(knopf());
			await gehe(seite);

			await oeffneSuche(seite);
			const antworte = haltAuf('vormerken');
			await fireEvent.click(knopf());
			expect(anfragen('POST')).toHaveLength(2);
			await antworteDemVorigen(/** @type {any} */ (Promise.reject(new TypeError('kein Netz'))));
			expect(meldung()).toBeUndefined();
			expect(knopf()).toHaveProperty('disabled', true);
			await antworte(antwort({}, 201));
			await waitFor(() => expect(meldung()).toBe('Reserviert für Mia Muster'));
		}
	);

	it('nimmt beim Verlassen der Seite die Meldung mit dem Namen weg, auch eine verspätete', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));
		await waitFor(() => expect(meldung()).toBe('Reserviert für Mia Muster'));
		await verlasseSeite();
		expect(meldung()).toBeUndefined();

		server.vormerkungen = [];
		await oeffneSuche(seite);
		const antworte = haltAuf('vormerken');
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));
		await verlasseSeite();
		await antworte(antwort({}, 201));
		expect(meldung()).toBeUndefined();
	});

	it('sagt es, wenn das Buch vorgemerkt ist und nur die neue Liste nicht kommt', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		server.laden = () => antwort({ error: 'Nicht erreichbar' }, 503);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));
		await waitFor(() =>
			expect(snackbars.toasts.map((t) => t.message)).toContain(
				'Reserviert, die Liste konnte nicht neu geladen werden'
			)
		);
	});

	it('sagt dem Nächsten nichts, wenn die neue Liste des Vorigen erst nach dem Verlassen scheitert', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		const antworte = haltAuf('laden');
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));
		await waitFor(() => expect(meldung()).toBe('Reserviert für Mia Muster'));
		await verlasseSeite();
		await antworte(antwort({ error: 'Nicht erreichbar' }, 503));
		expect(meldung()).toBeUndefined();
	});

	it.each(['Bücher suchen', 'Deine Ausleihen'])(
		'meldet nach fünf Minuten ohne Bedienung ab, auch von „%s“ aus',
		async (reiter) => {
			const seite = await oeffneKatalog();
			vi.useFakeTimers({ shouldAdvanceTime: true });
			await kommeHinein(seite);
			await waehle(seite, reiter);
			await vi.advanceTimersByTimeAsync(ABMELDEN_NACH_MS);

			expect(seite.queryByText('Mia Muster, Klasse 07A')).toBeNull();
			expect(seite.getByLabelText('Benutzername')).toBeTruthy();
		}
	);
});

describe('Katalog mit Schülerkonto: Vormerken', () => {
	it('nennt ein Buch, dessen Exemplare alle gesperrt sind, nicht „Ausgeliehen“', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		const stand = (/** @type {string} */ titel) =>
			seite.getByRole('heading', { name: titel }).parentElement?.parentElement?.textContent;

		expect(stand('Momo')).toContain('Verfügbar');
		expect(stand('Tschick')).toContain('Ausgeliehen');
		expect(stand('Atlas')).toContain('Nicht ausleihbar');
		expect(seite.queryByRole('button', { name: 'Atlas reservieren' })).toBeNull();
	});

	// Das einzige Exemplar steht im Regal und ist für ein anderes Kind zurückzulegen: Verliehen ist
	// nichts, und wer sich anstellt, bekommt es danach.
	it('nennt ein Buch „Reserviert“, von dem alles für andere zurückliegt, und nimmt an', async () => {
		server.treffer = [
			{ ...TREFFER[1], vormerkbar: true, vorgemerkt: true },
			{ ...TREFFER[0], vorgemerkt: false }
		];
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		const karte = /** @type {HTMLElement} */ (
			seite.getByRole('heading', { name: 'Tschick' }).parentElement?.parentElement
		);
		expect(within(karte).getByText('Reserviert')).toBeTruthy();
		expect(within(karte).queryByText('Ausgeliehen')).toBeNull();
		expect(within(karte).getByRole('button', { name: 'Tschick reservieren' })).toBeTruthy();
	});

	it('bietet es auch an, wenn das Buch im Regal steht', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		expect(seite.getAllByRole('button', { name: /reservieren/ }).map((k) => k.ariaLabel)).toEqual([
			'Momo reservieren',
			'Tschick reservieren'
		]);
	});

	it('merkt mit einem Klick vor und nennt es am Treffer', async () => {
		server.treffer = TREFFER.slice(1);
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));

		await waitFor(() => expect(meldung()).toBe('Reserviert für Mia Muster'));
		await seite.findByText('Reserviert');
		expect(seite.queryByRole('button', { name: /reservieren/ })).toBeNull();
		await waehle(seite, 'Deine Ausleihen');
		expect(zeilen(seite)[0]).toBe('T Tschick Wartet seit: 01.12.2026');
		expect(anfragen('POST')).toHaveLength(1);
	});

	it('bleibt angemeldet auf der Suche, auch wenn der Server ablehnt', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		const grund = 'Dieses Buch hast du schon ausgeliehen';
		server.vormerken = () => antwort({ error: grund }, 409);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));

		await waitFor(() => expect(meldung()).toBe(grund));
		const nochmal = seite.getByRole('button', { name: 'Tschick reservieren' });
		await waitFor(() => expect(nochmal).toHaveProperty('disabled', false));
	});

	it('nimmt den Klick auf das nächste Buch an, bevor das erste vorgemerkt ist', async () => {
		server.treffer = TREFFER.map((t) => ({ ...t, vormerkbar: true }));
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		const knopf = (/** @type {string} */ titel) =>
			seite.queryByRole('button', { name: `${titel} reservieren` });
		const klicke = (/** @type {string} */ titel) =>
			fireEvent.click(/** @type {HTMLElement} */ (knopf(titel)));

		// Das erste Buch ist gespeichert, die neue Liste noch unterwegs.
		const antworte = haltAuf('laden');
		void klicke('Tschick');
		await klicke('Tschick');
		await waitFor(() => expect(server.vormerkungen).toHaveLength(1));
		const standNachDemErsten = antwort(meinKonto());
		server.laden = () => null;
		await klicke('Atlas');
		await waitFor(() => expect(knopf('Atlas')).toBeNull());
		expect(anfragen('POST')).toHaveLength(2);

		await antworte(standNachDemErsten);
		expect(knopf('Tschick')).toBeNull();
		expect(knopf('Atlas')).toBeNull();
		expect(knopf('Momo')).toHaveProperty('disabled', false);
	});

	it('verlangt nach abgelaufener Anmeldung eine neue und merkt danach nichts von selbst vor', async () => {
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);
		server.tokenGilt = false;
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick reservieren' }));
		expect((await seite.findByRole('alert')).textContent?.trim()).toBe(
			'Du bist abgemeldet. Melde dich bitte neu an.'
		);

		// Vielleicht meldet sich jetzt schon der Nächste an.
		server.tokenGilt = true;
		await kommeHinein(seite);
		expect(offenerReiter(seite)).toBe('Bücher suchen');
		expect(anfragen('POST'), 'nur der abgelaufene Versuch').toHaveLength(1);
		expect(meldung(), 'dass sie abgelaufen ist, stand schon an der Anmeldung').toBeUndefined();
	});

	it.each([
		['gleich richtig', null],
		['erst mit falschem Passwort', 'falsch']
	])(
		'merkt nichts für das nächste Kind vor, wenn das erste sich vor der Antwort abmeldet: %s',
		async (_, passwort) => {
			const seite = await oeffneKatalog();
			await meldeVorDerAntwortAb(
				seite,
				antwort({ error: 'Nicht angemeldet. Bitte neu anmelden.' }, 401),
				async () => {
					if (!passwort) return;
					await meldeAn(seite, passwort);
					await seite.findByRole('alert');
				}
			);
			await kommeHinein(seite);
			expect(anfragen('POST')).toHaveLength(1);
		}
	);

	it('sagt nach dem Abmelden noch, für wen vorgemerkt ist, und zeigt dem Nächsten keinen Fehler', async () => {
		const seite = await oeffneKatalog();
		await meldeVorDerAntwortAb(seite, antwort({}, 201));
		expect(meldung()).toBe('Reserviert für Mia Muster');
		expect(seite.queryByRole('alert')).toBeNull();
	});

	it('nennt am Treffer, bis wann das Buch bereitliegt', async () => {
		server.vormerkungen = [
			{
				id: 'v1',
				titel_id: 'weg',
				titel: 'Tschick',
				status: 'abholbereit',
				erstellt_am: '2026-12-01',
				bereitgestellt_bis: '2026-12-22'
			}
		];
		const seite = await oeffneKatalog();
		await oeffneSuche(seite);

		expect(seite.getByText('Abholbereit bis: 22.12.2026')).toBeTruthy();
		expect(seite.queryByRole('button', { name: 'Tschick reservieren' })).toBeNull();
	});

	it('zeigt, was bereitliegt, und löscht nach der Rückfrage', async () => {
		server.vormerkungen = [
			{
				id: 'v1',
				titel_id: 'weg',
				titel: 'Tschick',
				status: 'abholbereit',
				erstellt_am: '2026-12-01',
				bereitgestellt_bis: '2026-12-22'
			}
		];
		const seite = await oeffneKatalog();
		await oeffneAusleihen(seite);
		const zeile = seite.getAllByRole('listitem')[0];
		expect(zeile.textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'T Tschick Abholbereit bis: 22.12.2026'
		);

		const loesche = async () => {
			await fireEvent.click(within(zeile).getByRole('button', { name: 'Reservierung löschen' }));
			await waitFor(() => expect(bestaetigungStore.anfrage).toBeTruthy());
		};
		await loesche();
		bestaetigungStore.antworten(false);
		await waitFor(() => expect(bestaetigungStore.anfrage).toBeNull());
		expect(anfragen('DELETE')).toHaveLength(0);

		within(zeile).getByRole('button', { name: 'Reservierung löschen' }).focus();
		await loesche();
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(meldung()).toBe('Reservierung gelöscht'));
		expect(anfragen('DELETE').map(([url]) => url)).toEqual([`${KONTO}/vormerkungen/v1`]);
		expect(seite.queryByText('Tschick')).toBeNull();
		expect(document.activeElement, 'der Fokus bleibt auf der Seite').not.toBe(document.body);
	});
});
