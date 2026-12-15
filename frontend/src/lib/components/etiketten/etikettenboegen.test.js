import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiFetch } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bogenstand } from './etikettenboegen.svelte.js';
import { druckeinstellungen } from '../../stores/etikettenDruckeinstellungen.svelte.js';
import { erzeugeAusweisdruck } from '../leser/ausweisdruck.svelte.js';
import { vergissDesignLadezustand } from '../../designer/designSitzung.js';

// Der Server hält bei jedem Druck fest, auf welchem Feld eines Bogens der nächste beginnt
// (internal/api/druck/etikettenboegen.go). Druck-Center und Schülerdatei setzen damit ihre
// Startposition, bis jemand eine Zahl von Hand einträgt; danach gilt sie bis zum nächsten Druck.

/** Der Stand der Bögen, den der Server gerade kennt. @type {Record<string, object>} */
let amServer = {};

/** @param {string} adresse */
async function antwort(adresse) {
	if (adresse === '/api/print/etikettenboegen') {
		return { ok: true, json: async () => structuredClone(amServer) };
	}
	if (adresse === '/api/ausweis-layout') {
		return { ok: true, json: async () => ({ printMode: 'etikett', etikettFormat: 'herma_4610' }) };
	}
	return { ok: true, blob: async () => new Blob(['%PDF']) };
}

/** Lässt die anstehenden Microtasks (Design laden, Stand laden) durchlaufen. */
const stillhalten = () => new Promise((fertig) => setTimeout(fertig, 0));

/** Der Rumpf des Auftrags an adresse. @param {string} adresse */
const auftragAn = (adresse) =>
	JSON.parse(String(vi.mocked(apiFetch).mock.calls.find(([ziel]) => ziel === adresse)?.[1]?.body));

beforeEach(async () => {
	vi.clearAllMocks();
	vi.stubGlobal(
		'open',
		vi.fn(() => ({ closed: false, close: vi.fn(), location: { replace: vi.fn() } }))
	);
	URL.createObjectURL = vi.fn(() => 'blob:bogen');
	vi.mocked(apiFetch).mockImplementation(/** @type {any} */ (antwort));
	amServer = {};
	await bogenstand.lade();
	druckeinstellungen.formatId = 'zweckform_l4760';
	vergissDesignLadezustand();
});
afterEach(() => vi.unstubAllGlobals());

describe('Druck-Center: die Startposition folgt dem angefangenen Bogen', () => {
	it('ein anderer Bogen bringt sein nächstes freies Feld und seine Schriftgröße mit', async () => {
		amServer = { herma_4610: { naechstesFeld: 17, signaturSchrift: 20 } };
		await bogenstand.lade();
		expect(druckeinstellungen.startFeld).toBe(1);
		druckeinstellungen.startFeld = 5;
		druckeinstellungen.signaturSchrift = 18;

		druckeinstellungen.formatId = 'herma_4610';

		expect([druckeinstellungen.startFeld, druckeinstellungen.signaturSchrift]).toEqual([17, 20]);
	});

	it('eine Zahl von Hand bleibt, auch wenn der Stand danach kommt', async () => {
		druckeinstellungen.startFeld = 5;
		druckeinstellungen.signaturSchrift = 18;
		amServer = { zweckform_l4760: { naechstesFeld: 9, signaturSchrift: 12 } };

		await bogenstand.lade();

		expect([druckeinstellungen.startFeld, druckeinstellungen.signaturSchrift]).toEqual([5, 18]);
	});

	it('nach dem Druck steht das Startfeld auf dem Feld, das der Server festhielt', async () => {
		druckeinstellungen.startFeld = 5;
		amServer = { zweckform_l4760: { naechstesFeld: 7 } };

		await druckeinstellungen.drucke([{ barcode_id: 'B-1' }, { barcode_id: 'B-2' }]);

		expect(auftragAn('/api/print/labels')).toMatchObject({ startPosition: 5, merken: true });
		expect(druckeinstellungen.startFeld).toBe(7);
	});

	it('kommt der Stand nach dem Druck nicht, bleibt die Zahl, und die Meldung sagt es', async () => {
		druckeinstellungen.startFeld = 5;
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				async (/** @type {string} */ adresse) =>
					adresse === '/api/print/etikettenboegen'
						? Promise.reject(new Error('Netz weg'))
						: antwort(adresse)
			)
		);

		await druckeinstellungen.drucke([{ barcode_id: 'B-1' }]);

		expect(druckeinstellungen.startFeld).toBe(5);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			expect.stringContaining('Prüf die Startposition'),
			'warning'
		);
	});
});

describe('Schülerdatei: Etiketten auf denselben Bögen', () => {
	it('beginnt auf dem nächsten freien Feld und rückt nach dem Druck weiter', async () => {
		amServer = { herma_4610: { naechstesFeld: 12 } };
		const druck = erzeugeAusweisdruck();
		await stillhalten();
		expect(druck.startPosition).toBe(12);

		amServer = { herma_4610: { naechstesFeld: 13 } };
		await druck.drucke([{ id: 's1', barcode_id: 'A-00001' }]);

		expect(auftragAn('/api/print/schueler-etiketten')).toMatchObject({
			formatId: 'herma_4610',
			startPosition: 12
		});
		expect(druck.startPosition).toBe(13);
	});

	it('eine Zahl von Hand bleibt, auch wenn der Stand danach kommt', async () => {
		amServer = { herma_4610: { naechstesFeld: 12 } };
		const druck = erzeugeAusweisdruck();
		await stillhalten();

		druck.startPosition = 30;
		await bogenstand.lade();

		expect(druck.startPosition).toBe(30);
	});
});
