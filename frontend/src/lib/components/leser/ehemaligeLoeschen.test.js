import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import BestaetigungsDialog from '../ui/BestaetigungsDialog.svelte';
import {
	baueEhemaligeFrage,
	meldungZumErgebnis,
	typZumErgebnis,
	loescheEhemaligeMitRueckfrage
} from './ehemaligeLoeschen.js';
import { apiFetch } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', () => ({
	apiFetch: vi.fn(),
	leseApiFehler: vi.fn(async () => 'Fehler des Servers')
}));

// Die sechs Ehemaligen aus dem Bild zu Punkt 3: drei mit Büchern, drei ohne.
const zeile = (/** @type {string} */ id, /** @type {string} */ vorname, n = 0, klasse = '07A') => ({
	id,
	vorname,
	nachname: 'Test',
	klasse,
	ausgeliehen_count: n
});
const SECHS = [
	zeile('1', 'Ida', 2),
	zeile('2', 'Ben', 1),
	zeile('3', 'Emma'),
	zeile('4', 'Finn', 2, '08B'),
	zeile('5', 'Olga'),
	zeile('6', 'Jonas')
];

describe('baueEhemaligeFrage', () => {
	it('fragt wie im Bild: wer Bücher hat, geht nur mit dem Kästchen', () => {
		const frage = baueEhemaligeFrage(SECHS, true);
		expect(frage.titel).toBe('6 Ehemalige löschen?');
		expect(frage.text).toMatch(/^Sie kommen in den Papierkorb .*bis zu 180 Tage/);
		expect(frage.aktion).toBe('3 in den Papierkorb');
		expect(frage.zusatz).toEqual({
			hinweis: '3 von ihnen haben noch Bücher:',
			liste: [
				'Ida Test aus der 07A: 2 Bücher',
				'Ben Test aus der 07A: 1 Buch',
				'Finn Test aus der 08B: 2 Bücher'
			],
			nachsatz: 'Sie bleiben unter „Ehemalige“, bis ihre Bücher zurück sind',
			kaestchen: 'Auch diese 3 löschen und ihre 5 Bücher als Verlust ausbuchen',
			aktionMit: 'Alle 6 in den Papierkorb',
			noetig: false,
			gesperrt: undefined
		});
	});

	it('sperrt das Kästchen ohne „Leser endgültig löschen“ und nennt das Recht', () => {
		expect(baueEhemaligeFrage(SECHS, false).zusatz?.gesperrt).toBe(
			'Nur mit dem Recht „Leser endgültig löschen“'
		);
	});

	it('braucht kein Kästchen, wenn niemand Bücher hat', () => {
		const frage = baueEhemaligeFrage([SECHS[2], SECHS[4]], false);
		expect(frage.zusatz).toBeUndefined();
		expect(frage.aktion).toBe('2 in den Papierkorb');
	});

	it('geht nur mit dem Kästchen, wenn alle Bücher haben, und spricht einen ohne Geschlecht an', () => {
		const frage = baueEhemaligeFrage([SECHS[1]], true);
		expect(frage.aktion).toBe('In den Papierkorb');
		expect(frage.zusatz?.noetig).toBe(true);
		expect(frage.zusatz?.kaestchen).toBe(
			'Auch diesen Eintrag löschen und das Buch als Verlust ausbuchen'
		);
		expect(frage.zusatz?.nachsatz).toBe(
			'Der Eintrag bleibt unter „Ehemalige“, bis das Buch zurück ist'
		);
	});

	it('nennt ein Gerät ein Gerät, nicht ein Buch', () => {
		const geraet = { ...zeile('7', 'Lea', 1), geraete_count: 1 };
		expect(baueEhemaligeFrage([geraet], true).zusatz).toMatchObject({
			hinweis: 'Noch ausgeliehen: 1 Gerät',
			nachsatz: 'Der Eintrag bleibt unter „Ehemalige“, bis das Gerät zurück ist',
			kaestchen: 'Auch diesen Eintrag löschen und das Gerät als Verlust ausbuchen'
		});
		expect(baueEhemaligeFrage([SECHS[0], geraet, SECHS[2]], true).zusatz).toMatchObject({
			hinweis: '2 von ihnen haben noch Bücher und ein Gerät:',
			liste: ['Ida Test aus der 07A: 2 Bücher', 'Lea Test aus der 07A: 1 Gerät'],
			nachsatz: 'Sie bleiben unter „Ehemalige“, bis ihre Bücher und ihr Gerät zurück sind',
			kaestchen: 'Auch diese 2 löschen und ihre 2 Bücher und 1 Gerät als Verlust ausbuchen'
		});
	});
});

describe('meldungZumErgebnis', () => {
	it('nennt die Zahl, bei einem den Namen, und den Grund für jeden, der blieb', () => {
		expect(meldungZumErgebnis({ im_papierkorb: ['1', '2'], geblieben: [] }, SECHS)).toBe(
			'2 Ehemalige im Papierkorb'
		);
		expect(meldungZumErgebnis({ im_papierkorb: ['3'], geblieben: [] }, SECHS)).toBe(
			'Emma Test liegt im Papierkorb'
		);
		expect(
			meldungZumErgebnis(
				{ im_papierkorb: ['3', '5', '6'], geblieben: [{ id: '1', grund: 'unbezahlte Forderung' }] },
				SECHS
			)
		).toBe('3 im Papierkorb, 1 nicht: unbezahlte Forderung');
	});

	// Blieb einer stehen, ist die Meldung eine Warnung, auch wenn keiner in den Papierkorb ging.
	it('meldet einen Rest als Warnung, nicht als Erfolg', () => {
		expect(typZumErgebnis({ im_papierkorb: ['1'], geblieben: [] })).toBe('success');
		expect(typZumErgebnis({ im_papierkorb: [], geblieben: [{ id: '1', grund: 'x' }] })).toBe(
			'warning'
		);
		expect(typZumErgebnis({ im_papierkorb: ['2'], geblieben: [{ id: '1', grund: 'x' }] })).toBe(
			'warning'
		);
	});
});

describe('loescheEhemaligeMitRueckfrage', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ im_papierkorb: [], geblieben: [] }) })
		);
	});

	/** @param {boolean} darfVerlust */
	async function oeffne(darfVerlust) {
		const screen = render(BestaetigungsDialog);
		const lauf = loescheEhemaligeMitRueckfrage(SECHS, darfVerlust);
		await waitFor(() => screen.getByRole('dialog', { name: '6 Ehemalige löschen?' }));
		return { screen, lauf };
	}
	const rumpf = () => JSON.parse(/** @type {any} */ (vi.mocked(apiFetch).mock.calls[0][1]).body);

	it('schickt ohne Häkchen nur die ohne Bücher', async () => {
		const { screen, lauf } = await oeffne(true);
		await fireEvent.click(screen.getByRole('button', { name: '3 in den Papierkorb' }));
		await lauf;
		expect(vi.mocked(apiFetch).mock.calls[0][0]).toBe('/api/schueler');
		expect(rumpf()).toEqual({ ids: ['3', '5', '6'], verlust: false });
	});

	it('schickt mit Häkchen alle und bucht die Bücher als Verlust', async () => {
		const { screen, lauf } = await oeffne(true);
		await fireEvent.click(screen.getByLabelText(/Auch diese 3 löschen/));
		await fireEvent.click(screen.getByRole('button', { name: 'Alle 6 in den Papierkorb' }));
		await lauf;
		expect(rumpf()).toEqual({ ids: ['1', '2', '3', '4', '5', '6'], verlust: true });
	});

	it('zeigt ohne das Recht das Kästchen gesperrt mit dem Grund darunter', async () => {
		const { screen, lauf } = await oeffne(false);
		expect(
			/** @type {HTMLInputElement} */ (screen.getByLabelText(/Auch diese 3 löschen/)).disabled
		).toBe(true);
		expect(screen.getByText('Nur mit dem Recht „Leser endgültig löschen“')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));
		expect(await lauf).toBeNull();
		expect(apiFetch).not.toHaveBeenCalled();
	});
});
