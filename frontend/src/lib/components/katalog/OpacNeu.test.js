import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import OpacSuche from './OpacSuche.svelte';
import { NACHLADEN_MS } from '../../monitor/monitorTakt.svelte.js';
import { schule } from '../../stores/schule.svelte.js';

// „Neu eingetroffen“, womit der Katalog öffnet, am Bauteil der ganzen Seite.

const KONTO = '/api/public/schuelerkonto';

/** @param {string} titel @param {object} [mehr] */
const buch = (titel, mehr) => ({
	id: titel,
	titel,
	autor: '',
	verfuegbar: 1,
	gesamt: 1,
	vormerkbar: false,
	...mehr
});
/** @param {any} daten @param {number} [status] */
const antwort = (daten, status = 200) => new Response(JSON.stringify(daten), { status });

/** @type {{ konto: boolean, neu: () => Response | Promise<Response>, suche: () => Response | Promise<Response> }} */
let server;

beforeEach(() => {
	document.cookie = 'csrf_token=probe';
	vi.useFakeTimers();
	server = {
		konto: false,
		neu: () => antwort([buch('Momo'), buch('Krabat')]),
		suche: () => antwort([buch('Tschick')])
	};
	vi.stubGlobal(
		'fetch',
		vi.fn(async (/** @type {string} */ url) => {
			if (url === '/api/public/opac/neu') return server.neu();
			if (url.startsWith('/api/public/opac/suche')) return server.suche();
			if (url === `${KONTO}/anmelden`) return antwort({ token: 'tok-mia' });
			if (url === KONTO)
				return antwort({ name: 'Mia Muster', klasse: '07A', ausleihen: [], vormerkungen: [] });
			return antwort({ name: 'Testschule', schuelerkonto: server.konto });
		})
	);
});

afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	schule.name = '';
	schule.schuelerkonto = false;
});

const warte = (ms = 0) => vi.advanceTimersByTimeAsync(ms);

async function oeffne() {
	const seite = render(OpacSuche);
	await warte();
	return seite;
}

/** @param {Awaited<ReturnType<typeof oeffne>>} seite @param {string} value */
const tippe = (seite, value) =>
	fireEvent.input(seite.getByRole('searchbox'), { target: { value } });

/** Die Überschriften unter dem Namen der Schule. @param {Awaited<ReturnType<typeof oeffne>>} seite */
const ueberschriften = (seite) =>
	seite
		.getAllByRole('heading')
		.slice(1)
		.map((h) => h.textContent?.trim());

const NEU = ['Neu eingetroffen', 'Momo', 'Krabat'];

describe('Katalog, solange niemand sucht', () => {
	it('öffnet mit den neuen Büchern, zeigt nach dem Tippen die Treffer und danach wieder die neuen', async () => {
		const seite = await oeffne();
		expect(ueberschriften(seite)).toEqual(NEU);
		expect(seite.queryByText(/Treffer/), 'keine Zahl ohne Suche').toBeNull();
		expect(seite.queryByText('Suche nach einem Buch')).toBeNull();

		/** @type {(r: Response) => void} */
		let antworte = () => {};
		server.suche = () => new Promise((fertig) => (antworte = fertig));
		await tippe(seite, 'Tschick');
		await warte(400);
		expect(ueberschriften(seite), 'bis zur Antwort bleibt die Seite stehen').toEqual(NEU);
		antworte(antwort([buch('Tschick')]));
		await warte();
		expect(ueberschriften(seite)).toEqual(['Tschick']);
		expect(seite.getByText('1 Treffer')).toBeTruthy();

		server.neu = () => new Promise(() => {});
		await tippe(seite, '');
		expect(ueberschriften(seite), 'ohne auf den Server zu warten').toEqual(NEU);
	});

	it.each([
		['es keine gibt', () => antwort([])],
		['der Server sie nicht liefert', () => antwort({ error: 'Fehler' }, 500)],
		['der Server nicht antwortet', () => Promise.reject(new TypeError('Failed to fetch'))]
	])('bittet zu suchen, wenn %s', async (_, neu) => {
		server.neu = neu;
		const seite = await oeffne();
		expect(ueberschriften(seite)).toEqual([]);
		expect(seite.getByText('Suche nach einem Buch')).toBeTruthy();
	});

	it('zeigt bis zur ersten Antwort keins von beiden', async () => {
		server.neu = () => new Promise(() => {});
		const seite = await oeffne();
		expect(ueberschriften(seite)).toEqual([]);
		expect(seite.queryByText('Suche nach einem Buch')).toBeNull();
	});

	it('holt die neuen Bücher alle fünf Minuten und behält sie, wenn das scheitert', async () => {
		const seite = await oeffne();
		server.neu = () => antwort({ error: 'Fehler' }, 500);
		await warte(NACHLADEN_MS);
		expect(ueberschriften(seite)).toEqual(NEU);

		server.neu = () => antwort([buch('Atlas'), buch('Momo')]);
		await warte(NACHLADEN_MS);
		expect(ueberschriften(seite)).toEqual(['Neu eingetroffen', 'Atlas', 'Momo']);

		const abrufe = () =>
			vi.mocked(fetch).mock.calls.filter(([url]) => url === '/api/public/opac/neu');
		const vorher = abrufe().length;
		seite.unmount();
		await warte(NACHLADEN_MS);
		expect(abrufe(), 'nach dem Verlassen fragt niemand mehr').toHaveLength(vorher);
	});

	it('bietet das Vormerken erst nach der Anmeldung am Schülerkonto an', async () => {
		server.neu = () => antwort([buch('Momo', { verfuegbar: 0, vormerkbar: true })]);
		const offen = await oeffne();
		expect(ueberschriften(offen)).toEqual(['Neu eingetroffen', 'Momo']);
		expect(offen.queryByRole('button', { name: 'Momo reservieren' })).toBeNull();
		offen.unmount();

		server.konto = true;
		const seite = await oeffne();
		for (const feld of ['Benutzername', 'Passwort'])
			await fireEvent.input(seite.getByLabelText(feld), { target: { value: 'mia' } });
		await fireEvent.click(seite.getByRole('button', { name: 'Anmelden' }));
		await warte();
		expect(ueberschriften(seite)).toEqual(['Neu eingetroffen', 'Momo']);
		expect(seite.getByRole('button', { name: 'Momo reservieren' })).toBeTruthy();
	});

	it('nennt am verliehenen Buch den Tag, an dem es zurück sein soll', async () => {
		server.neu = () =>
			antwort([
				buch('Momo', { verfuegbar: 0, gesamt: 2, zurueck_bis: '2027-01-13' }),
				buch('Krabat', { verfuegbar: 0 })
			]);
		const seite = await oeffne();
		const kachel = (/** @type {string} */ titel) =>
			seite
				.getByRole('heading', { name: titel })
				.parentElement?.textContent?.replace(/\s+/g, ' ')
				.trim();
		expect(kachel('Momo')).toBe('Momo 0 von 2 verfügbar Zurück bis 13.01.2027');
		expect(kachel('Krabat')).toBe('Krabat 0 von 1 verfügbar');
	});
});
