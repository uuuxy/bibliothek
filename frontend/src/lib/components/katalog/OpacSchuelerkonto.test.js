import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import OpacSuche from './OpacSuche.svelte';
import { ABMELDEN_NACH_MS } from './eigenesKonto.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { schule } from '../../stores/schule.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

// Das Schülerkonto im Katalog, am Bauteil der ganzen Seite: Der Server ist nachgestellt, er merkt
// sich Vormerkungen wie der echte (internal/api/portal/schuelerkonto_pg_test.go).

const KONTO = '/api/public/schuelerkonto';
const TREFFER = [
	{ id: 'frei', titel: 'Momo', autor: '', verfuegbar: 1, gesamt: 2, vormerkbar: false },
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

/** @type {{ konto: boolean, treffer: any[], vormerkungen: any[], ausleihen: any[], tokenGilt: boolean, anmelden: () => Response | null, laden: () => Response | null, vormerken: () => Response | null }} */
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
			{ ausleihe_id: 'a1', titel: 'Krabat', ist_geraet: false, rueckgabe_frist: '2020-02-03' },
			{ ausleihe_id: 'a2', titel: 'Tablet 3', ist_geraet: true, rueckgabe_frist: '2099-05-04' }
		],
		tokenGilt: true,
		anmelden: () => null,
		laden: () => null,
		vormerken: () => null
	};
	abruf = vi.fn(async (/** @type {string} */ url, /** @type {any} */ optionen = {}) => {
		if (url === '/api/public/schule')
			return antwort({
				name: 'Testschule',
				strasse: '',
				plz: '',
				ort: '',
				schuelerkonto: server.konto
			});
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
	await seite.findByRole('tab', { name: 'Deine Ausleihen' });
	return seite;
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
async function suche(seite) {
	await fireEvent.input(seite.getByRole('searchbox'), { target: { value: 'Buch' } });
	await seite.findByRole('heading', { name: 'Tschick' });
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite @param {string} [passwort] */
async function meldeAn(seite, passwort = 'geheim') {
	const tippe = (/** @type {string} */ feld, /** @type {string} */ value) =>
		fireEvent.input(seite.getByLabelText(feld), { target: { value } });
	await tippe('Benutzername', 'mia.muster');
	await tippe('Passwort', passwort);
	await fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
async function oeffneAusleihen(seite) {
	await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
	await meldeAn(seite);
	await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
const offenerReiter = (seite) => seite.getByRole('tab', { selected: true }).textContent?.trim();

/** Lässt den Server an dieser Tür erst antworten, wenn der Rückgabewert gerufen wird. @param {'anmelden' | 'laden' | 'vormerken'} tuer */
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
async function meldeAb(seite) {
	await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
	await fireEvent.click(seite.getByRole('button', { name: 'Abmelden' }));
}

/**
 * Merkt „Tschick“ vor und meldet sich ab, bevor der Server antwortet.
 * @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite @param {Response} spaet
 * @param {() => Promise<unknown>} [davor] was bis zur Antwort noch geschieht
 */
async function meldeVorDerAntwortAb(seite, spaet, davor) {
	await suche(seite);
	await oeffneAusleihen(seite);
	await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
	const antworte = haltAuf('vormerken');
	await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
	await meldeAb(seite);
	await davor?.();
	await antworte(spaet);
}

/** @param {Awaited<ReturnType<typeof oeffneKatalog>>} seite */
const zeilen = (seite) =>
	seite.getAllByRole('listitem').map((li) => li.textContent?.replace(/\s+/g, ' ').trim());

describe('Katalog ohne Schülerkonto', () => {
	it('bleibt, wie er ist: keine Reiter, kein „Vormerken“, der Hinweis zum Datenschutz', async () => {
		server.konto = false;
		const seite = render(OpacSuche);
		await seite.findByText('Testschule');
		await suche(seite);

		expect(seite.queryByRole('tab')).toBeNull();
		expect(seite.queryByRole('button', { name: /vormerken/i })).toBeNull();
		expect(seite.getByText('DSGVO-konform · Keine Namen sichtbar')).toBeTruthy();
	});
});

describe('Katalog mit Schülerkonto: Deine Ausleihen', () => {
	it('zeigt nach der Anmeldung die Bücher mit dem Tag der Rückgabe', async () => {
		const seite = await oeffneKatalog();
		expect(seite.queryByText(/Keine Namen sichtbar/)).toBeNull();
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		expect(document.activeElement).toBe(seite.getByLabelText('Benutzername'));
		await meldeAn(seite);

		const kopf = await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
		expect(document.activeElement).toBe(kopf);
		expect(zeilen(seite)).toEqual([
			'K Krabat Zurück bis 03.02.2020 Überfällig',
			'Tablet 3 Zurück bis 04.05.2099'
		]);
		expect(seite.queryByText('Vorgemerkt')).toBeNull();
		expect(seite.queryByText(/Demo/), 'nur beim erfundenen Kind').toBeNull();
	});

	it('nennt ein falsches Passwort und leert nur das Passwortfeld', async () => {
		const seite = await oeffneKatalog();
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		await meldeAn(seite, 'falsch');

		expect((await seite.findByRole('alert')).textContent).toBe(
			'Benutzername oder Passwort stimmt nicht'
		);
		expect(/** @type {HTMLInputElement} */ (seite.getByLabelText('Passwort')).value).toBe('');
		expect(/** @type {HTMLInputElement} */ (seite.getByLabelText('Benutzername')).value).toBe(
			'mia.muster'
		);
		// Der Nächste am Rechner findet ein leeres Feld und keine Absage.
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		expect(seite.queryByRole('alert')).toBeNull();
	});

	it('sagt am leeren Feld, was fehlt, und fragt den Server nicht', async () => {
		const seite = await oeffneKatalog();
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		await fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));

		expect(seite.getByText('Bitte deinen Benutzernamen eintragen')).toBeTruthy();
		expect(anfragen('POST', `${KONTO}/anmelden`)).toHaveLength(0);
	});

	it('nimmt einen gescannten Ausweis nicht als Anmeldung und sagt, was gilt', async () => {
		const seite = await oeffneKatalog();
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		const feld = seite.getByLabelText('Benutzername');
		for (const key of ['A', '-', '1', '0', '4', '7', '1', '1', 'Enter'])
			await fireEvent.keyDown(feld, { key });

		expect(seite.getByRole('alert').textContent).toBe(
			'Scan erkannt: Bitte Benutzername und Passwort eintippen'
		);
		await meldeAn(seite);
		await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
	});

	it('zeigt nach „Abmelden“ nichts mehr und lässt die Suche stehen', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Abmelden' }));

		expect(seite.queryByText('Krabat')).toBeNull();
		expect(seite.getByLabelText('Benutzername')).toBeTruthy();
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		expect(seite.getByRole('heading', { name: 'Tschick' })).toBeTruthy();
	});

	it('meldet beim Verlassen der Seite ab: Der Zurück-Knopf zeigt nicht das Kind davor', async () => {
		server.vormerkungen = [
			{ id: 'v1', titel_id: 'weg', titel: 'Tschick', status: 'wartend', erstellt_am: '2026-12-01' }
		];
		const seite = await oeffneKatalog();
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Vormerkung löschen' }));
		await waitFor(() => expect(bestaetigungStore.anfrage).toBeTruthy());
		await fireEvent(window, new Event('pagehide'));

		expect(seite.queryByText('Krabat')).toBeNull();
		expect(offenerReiter(seite)).toBe('Bücher suchen');
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(anfragen('DELETE')).toHaveLength(0);
	});

	it.each([
		['Anmeldung', antwort({ token: 'tok-mia' })],
		['Absage', antwort({ error: 'Benutzername oder Passwort stimmt nicht' }, 401)]
	])('verwirft eine %s, die erst nach dem Verlassen der Seite kommt', async (_, spaet) => {
		const seite = await oeffneKatalog();
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		const antworte = haltAuf('anmelden');
		await meldeAn(seite);
		await fireEvent(window, new Event('pagehide'));
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		expect(seite.getByRole('button', { name: 'Anmelden' })).toHaveProperty('disabled', false);
		await antworte(spaet);

		expect(seite.queryByText('Krabat')).toBeNull();
		expect(seite.queryByRole('alert')).toBeNull();
		await meldeAn(seite);
		await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
	});

	it('lässt die Anmeldung des Nächsten laufen, wenn die Antwort an den Vorigen kommt', async () => {
		const seite = await oeffneKatalog();
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		const antworteDemVorigen = haltAuf('anmelden');
		await meldeAn(seite);
		await fireEvent(window, new Event('pagehide'));
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		const antworte = haltAuf('anmelden');
		await meldeAn(seite);
		await antworteDemVorigen(antwort({ token: 'tok-mia' }));

		expect(seite.queryByText('Krabat')).toBeNull();
		expect(seite.queryByRole('button', { name: 'Anmelden' })).toBeNull();
		await antworte(antwort({ token: 'tok-mia' }));
		await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
	});

	it.each([
		['verlassen', verlasseSeite],
		['abgemeldet', meldeAb]
	])(
		'nimmt das Vormerken des Nächsten an, bevor der Server dem Vorigen geantwortet hat (%s)',
		async (_, gehe) => {
			const seite = await oeffneKatalog();
			await suche(seite);
			await oeffneAusleihen(seite);
			await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
			const antworteDemVorigen = haltAuf('vormerken');
			const knopf = () => seite.getByRole('button', { name: 'Tschick vormerken' });
			await fireEvent.click(knopf());
			await gehe(seite);

			await oeffneAusleihen(seite);
			await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
			const antworte = haltAuf('vormerken');
			await fireEvent.click(knopf());
			expect(anfragen('POST')).toHaveLength(2);
			await antworteDemVorigen(/** @type {any} */ (Promise.reject(new TypeError('kein Netz'))));
			expect(meldung()).toBeUndefined();
			expect(knopf()).toHaveProperty('disabled', true);
			await antworte(antwort({}, 201));
			await waitFor(() => expect(meldung()).toBe('Vorgemerkt für Mia Muster'));
		}
	);

	it.each([
		[
			'nach dem Schließen der Anmeldung',
			async (/** @type {any} */ seite, /** @type {() => Promise<void>} */ sageAb) => {
				await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
				await sageAb();
			}
		],
		[
			'vor dem Verlassen der Seite',
			async (/** @type {any} */ seite, /** @type {() => Promise<void>} */ sageAb) => {
				await sageAb();
				await seite.findByRole('alert');
				await verlasseSeite();
			}
		]
	])('zeigt beim nächsten „Vormerken“ keine Absage, die %s kam', async (_, gehe) => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		const antworte = haltAuf('anmelden');
		await meldeAn(seite, 'falsch');
		const absage = antwort({ error: 'Benutzername oder Passwort stimmt nicht' }, 401);
		await gehe(seite, () => antworte(absage));

		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		expect(seite.getByLabelText('Passwort')).toBeTruthy();
		expect(seite.queryByRole('alert')).toBeNull();
	});

	it.each([
		['angenommen', () => antwort({ token: 'tok-mia' })],
		['abgelehnt', () => antwort({ error: 'Benutzername oder Passwort stimmt nicht' }, 401)]
	])(
		'bricht die Anmeldung ab, wer sie verlässt: Dem Nächsten gilt ihre Antwort nicht (%s)',
		async (_, spaet) => {
			const seite = await oeffneKatalog();
			await suche(seite);
			await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
			const antworte = haltAuf('anmelden');
			await meldeAn(seite);
			await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));

			await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
			await antworte(spaet());
			expect(server.vormerkungen).toEqual([]);
			expect(seite.queryByRole('alert')).toBeNull();
			await meldeAn(seite);
			await waitFor(() => expect(meldung()).toBe('Vorgemerkt für Mia Muster'));
		}
	);

	it('nimmt beim Verlassen der Seite die Meldung mit dem Namen weg, auch eine verspätete', async () => {
		const seite = await oeffneKatalog();
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		await suche(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		await waitFor(() => expect(meldung()).toBe('Vorgemerkt für Mia Muster'));
		await fireEvent(window, new Event('pagehide'));
		expect(meldung()).toBeUndefined();

		server.vormerkungen = [];
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		const antworte = haltAuf('vormerken');
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		await fireEvent(window, new Event('pagehide'));
		await antworte(antwort({}, 201));
		expect(meldung()).toBeUndefined();
	});

	it('sagt dem Nächsten nichts, wenn die neue Liste des Vorigen erst nach dem Verlassen scheitert', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		const antworte = haltAuf('laden');
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		await waitFor(() => expect(meldung()).toBe('Vorgemerkt für Mia Muster'));
		await fireEvent(window, new Event('pagehide'));
		await antworte(antwort({ error: 'Nicht erreichbar' }, 503));
		expect(meldung()).toBeUndefined();
	});

	it('meldet nach fünf Minuten ohne Bedienung ab, auch von der Suche aus', async () => {
		const seite = await oeffneKatalog();
		vi.useFakeTimers({ shouldAdvanceTime: true });
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		vi.advanceTimersByTime(ABMELDEN_NACH_MS);

		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		expect(seite.queryByText('Krabat')).toBeNull();
		expect(seite.getByLabelText('Benutzername')).toBeTruthy();
	});

	it('schließt nach fünf Minuten auch die offene Anmeldung, mit Eingabe und gewähltem Buch', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		vi.useFakeTimers({ shouldAdvanceTime: true });
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		await fireEvent.input(seite.getByLabelText('Passwort'), { target: { value: 'geheim' } });
		await vi.advanceTimersByTimeAsync(ABMELDEN_NACH_MS);

		expect(offenerReiter(seite)).toBe('Bücher suchen');
		await fireEvent.click(seite.getByRole('tab', { name: 'Deine Ausleihen' }));
		expect(seite.getByLabelText('Passwort')).toHaveProperty('value', '');
		await meldeAn(seite);
		await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
		expect(anfragen('POST')).toHaveLength(0);
	});
});

describe('Katalog mit Schülerkonto: Vormerken', () => {
	it('nennt ein Buch, dessen Exemplare alle gesperrt sind, nicht „Ausgeliehen“', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		const stand = (/** @type {string} */ titel) =>
			seite.getByRole('heading', { name: titel }).parentElement?.parentElement?.textContent;

		expect(stand('Momo')).toContain('Verfügbar');
		expect(stand('Tschick')).toContain('Ausgeliehen');
		expect(stand('Atlas')).toContain('Nicht ausleihbar');
		expect(seite.queryByRole('button', { name: 'Atlas vormerken' })).toBeNull();
	});

	it('bietet es nur an, wo kein Exemplar frei ist', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		expect(seite.getAllByRole('button', { name: /vormerken/ }).map((k) => k.ariaLabel)).toEqual([
			'Tschick vormerken'
		]);
	});

	it('führt ohne Anmeldung erst dorthin und merkt danach vor', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		expect(anfragen('POST')).toHaveLength(0);
		expect(
			seite.getByText('Mit deinen Zugangsdaten vom Schulportal, um „Tschick“ vorzumerken')
		).toBeTruthy();
		await meldeAn(seite);

		await waitFor(() => expect(meldung()).toBe('Vorgemerkt für Mia Muster'));
		await waitFor(() => expect(zeilen(seite)[0]).toBe('T Tschick Wartet seit: 01.12.2026'));
		expect(anfragen('POST')).toHaveLength(1);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		expect(seite.queryByRole('button', { name: /vormerken/ })).toBeNull();
		expect(seite.getByText('Vorgemerkt')).toBeTruthy();
	});

	it('vergisst das Buch, wenn jemand die Anmeldung wieder verlässt', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		await oeffneAusleihen(seite);
		expect(anfragen('POST')).toHaveLength(0);
	});

	it('bleibt angemeldet auf der Suche, auch wenn der Server ablehnt', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		const grund = 'Das Buch ist wieder da. Du kannst es in der Bibliothek ausleihen.';
		server.vormerken = () => antwort({ error: grund }, 409);
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));

		await waitFor(() => expect(meldung()).toBe(grund));
		const nochmal = seite.getByRole('button', { name: 'Tschick vormerken' });
		await waitFor(() => expect(nochmal).toHaveProperty('disabled', false));
	});

	it('nimmt den Klick auf das nächste Buch an, bevor das erste vorgemerkt ist', async () => {
		server.treffer = TREFFER.map((t) => ({ ...t, vormerkbar: true }));
		const seite = await oeffneKatalog();
		await suche(seite);
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		const knopf = (/** @type {string} */ titel) =>
			seite.queryByRole('button', { name: `${titel} vormerken` });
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

	it('verlangt nach abgelaufener Anmeldung eine neue und merkt dann vor', async () => {
		const seite = await oeffneKatalog();
		await suche(seite);
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));
		server.tokenGilt = false;
		await fireEvent.click(seite.getByRole('button', { name: 'Tschick vormerken' }));
		expect((await seite.findByRole('alert')).textContent).toBe(
			'Du bist abgemeldet. Melde dich bitte neu an.'
		);

		server.tokenGilt = true;
		await meldeAn(seite);
		await waitFor(() => expect(meldung()).toBe('Vorgemerkt für Mia Muster'));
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
			await meldeAn(seite);
			await seite.findByRole('heading', { name: 'Mia Muster, Klasse 07A' });
			expect(anfragen('POST')).toHaveLength(1);
		}
	);

	it('sagt nach dem Abmelden noch, für wen vorgemerkt ist, und zeigt dem Nächsten keinen Fehler', async () => {
		const seite = await oeffneKatalog();
		await meldeVorDerAntwortAb(seite, antwort({}, 201));
		expect(meldung()).toBe('Vorgemerkt für Mia Muster');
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
		await suche(seite);
		await oeffneAusleihen(seite);
		await fireEvent.click(seite.getByRole('tab', { name: 'Bücher suchen' }));

		expect(seite.getByText('Abholbereit bis: 22.12.2026')).toBeTruthy();
		expect(seite.queryByRole('button', { name: 'Tschick vormerken' })).toBeNull();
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
			await fireEvent.click(within(zeile).getByRole('button', { name: 'Vormerkung löschen' }));
			await waitFor(() => expect(bestaetigungStore.anfrage).toBeTruthy());
		};
		await loesche();
		bestaetigungStore.antworten(false);
		await waitFor(() => expect(bestaetigungStore.anfrage).toBeNull());
		expect(anfragen('DELETE')).toHaveLength(0);

		await loesche();
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(meldung()).toBe('Vormerkung gelöscht'));
		expect(anfragen('DELETE').map(([url]) => url)).toEqual([`${KONTO}/vormerkungen/v1`]);
		expect(seite.queryByText('Tschick')).toBeNull();
	});
});
