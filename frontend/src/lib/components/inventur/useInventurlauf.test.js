import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('./inventurApi.js', () => ({
	starteLauf: vi.fn(),
	ladeOffeneSessions: vi.fn(async () => []),
	brichAb: vi.fn()
}));
vi.mock('../../apiFetch.js', () => ({ apiFetch: vi.fn() }));

import { starteLauf } from './inventurApi.js';
import { useInventurlauf } from './useInventurlauf.svelte.js';

const GESTARTET = /** @type {any} */ ({
	ok: true,
	data: { session_id: 'lauf-1', erwartet: 3, fehlend: 3, label: 'Mathematik' }
});

/** @param {{ fach?: string, jahrgang?: string }} wahl */
function teilInventur({ fach = '', jahrgang = '' }) {
	const lauf = useInventurlauf();
	lauf.bereichArt = 'filter';
	lauf.gewaehltesFach = fach;
	lauf.gewaehlterJahrgang = jahrgang;
	return lauf;
}

// Eine Teil-Inventur („nur Mathe, Kl. 5") braucht ein Fach oder eine Klasse, nicht beides.
describe('Inventur starten: nach Fach oder Klasse', () => {
	beforeEach(() => vi.clearAllMocks());

	it('startet mit dem Fach allein', async () => {
		vi.mocked(starteLauf).mockResolvedValue(GESTARTET);
		const lauf = teilInventur({ fach: 'Mathematik' });

		await lauf.starteInventur();

		expect(starteLauf).toHaveBeenCalledWith({ type: 'filter', subject: 'Mathematik' });
		expect(lauf.status).toBe('active');
	});

	it('startet mit der Klasse allein', async () => {
		vi.mocked(starteLauf).mockResolvedValue(GESTARTET);
		const lauf = teilInventur({ jahrgang: '7' });

		await lauf.starteInventur();

		expect(starteLauf).toHaveBeenCalledWith({ type: 'filter', grade: 7 });
	});

	it('ohne beides: ein Hinweis, kein Start', async () => {
		const lauf = teilInventur({});

		await lauf.starteInventur();

		expect(starteLauf).not.toHaveBeenCalled();
		expect(lauf.fehler).toBe('Bitte wähle mindestens ein Fach oder eine Klasse');
	});
});

describe('Inventur starten: nach Signatur', () => {
	beforeEach(() => vi.clearAllMocks());

	/** @param {string} signatur */
	function signaturInventur(signatur) {
		const lauf = useInventurlauf();
		lauf.bereichArt = 'signature';
		lauf.gewaehlteSignatur = signatur;
		return lauf;
	}

	it('schickt die Signatur ohne Leerzeichen am Rand', async () => {
		vi.mocked(starteLauf).mockResolvedValue(GESTARTET);

		await signaturInventur(' LMF Deu 7 ').starteInventur();

		expect(starteLauf).toHaveBeenCalledWith({ type: 'signature', signatur: 'LMF Deu 7' });
	});

	it('ohne Signatur: ein Hinweis, kein Start', async () => {
		const lauf = signaturInventur('  ');

		await lauf.starteInventur();

		expect(starteLauf).not.toHaveBeenCalled();
		expect(lauf.fehler).toBe('Bitte wähle eine Signatur aus');
	});
});

// Kommt die Antwort erst, nachdem der Start-Dialog zu- und wieder aufging, gilt sie dem alten
// Dialog: Der neue bleibt offen (Antwort mit Start oder mit 409 „läuft bereits“).
describe('Inventur starten: eine späte Antwort', () => {
	beforeEach(() => vi.clearAllMocks());

	it.each([
		['Start', GESTARTET],
		['läuft bereits', /** @type {any} */ ({ ok: false, status: 409 })]
	])('schließt nach „%s“ den wieder geöffneten Dialog nicht', async (_, antwort) => {
		/** @type {() => void} */
		let antworte = () => {};
		vi.mocked(starteLauf).mockReturnValueOnce(new Promise((r) => (antworte = () => r(antwort))));
		const lauf = useInventurlauf();
		lauf.startOffen = true;
		const start = lauf.starteInventur();
		lauf.startOffen = false;
		lauf.startOffen = true;
		antworte();
		await start;
		expect(lauf.startOffen).toBe(true);
	});

	it('schließt den Dialog, wenn der Start gelingt', async () => {
		vi.mocked(starteLauf).mockResolvedValueOnce(GESTARTET);
		const lauf = useInventurlauf();
		lauf.startOffen = true;
		await lauf.starteInventur();
		expect(lauf.startOffen).toBe(false);
	});
});
