import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

import { apiFetch } from '../../apiFetch.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import { druckBogen, druckeBogen } from './etikettenDruck.js';
import { PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
import { serverAntwort } from '../../serverAntwort.js';

const BOGEN = {
	formatId: 'zweckform_l4760',
	startFeld: 1,
	alsQR: false,
	alsSignatur: false,
	mitSignatur: false,
	signaturSchrift: 14
};
const ETIKETTEN = [
	{ barcode_id: 'B-10001', titel: 'Natur und Technik', autor: '' },
	{ barcode_id: 'B-10002', titel: 'Natur und Technik', autor: '' }
];

/** @param {number} status @param {any} [koerper] @returns {any} */
const antwort = (status, koerper = {}) => ({
	ok: status < 400,
	status,
	json: async () => koerper,
	blob: async () => new Blob(['%PDF'])
});
/** Die Aufrufe einer Adresse mit ihrem Rumpf. @param {string} adresse */
const rumpfe = (adresse) =>
	vi
		.mocked(apiFetch)
		.mock.calls.filter(([url]) => url === adresse)
		.map(([, optionen]) => JSON.parse(String(optionen?.body)));
/** @param {any} rumpf */
const nummernIm = (rumpf) => rumpf.items.map((/** @type {any} */ i) => i.BarcodeID);

/** @type {{ closed: boolean, close: any, location: { replace: any } } | null} */
let fenster;
beforeEach(() => {
	vi.clearAllMocks();
	fenster = { closed: false, close: vi.fn(), location: { replace: vi.fn() } };
	vi.stubGlobal(
		'open',
		vi.fn(() => fenster)
	);
	URL.createObjectURL = vi.fn(() => 'blob:probe');
});
afterEach(() => {
	vi.unstubAllGlobals();
});

describe('druckeBogen', () => {
	it('druckt den Bogen und vermerkt die Etiketten als gedruckt', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(200)).mockResolvedValueOnce(antwort(200));

		await druckeBogen(BOGEN, ETIKETTEN);

		expect(rumpfe('/api/print/labels').map(nummernIm)).toEqual([['B-10001', 'B-10002']]);
		expect(rumpfe('/api/exemplare/etiketten-gedruckt')[0].barcode_ids).toEqual([
			'B-10001',
			'B-10002'
		]);
		expect(fenster?.location.replace).toHaveBeenCalledWith('blob:probe');
	});

	// Von selbst holt die Seite die Zahl an „Fehlende Etiketten“ nur alle zwei Minuten.
	it('holt nach dem Vermerk die Zahl der fehlenden Etiketten neu', async () => {
		uiStore.offeneEtiketten = 2;
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(antwort(200))
			.mockResolvedValueOnce(antwort(200))
			.mockResolvedValueOnce(antwort(200, { anzahl: 0 }));

		await druckeBogen(BOGEN, ETIKETTEN);

		await vi.waitFor(() => expect(uiStore.offeneEtiketten).toBe(0));
	});

	// Das Signaturetikett trägt keinen Strichcode: Das Exemplar bleibt unter „Fehlende Etiketten",
	// bis sein Etikett mit dem Strichcode gedruckt ist.
	it('vermerkt nach dem Signaturetikett nichts als gedruckt', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(200));

		await druckeBogen({ ...BOGEN, formatId: 'herma_4610', alsSignatur: true }, ETIKETTEN);

		expect(rumpfe('/api/print/labels').map((r) => [r.formatId, r.alsSignatur])).toEqual([
			['herma_4610', true]
		]);
		expect(rumpfe('/api/exemplare/etiketten-gedruckt')).toHaveLength(0);
		expect(fenster?.location.replace).toHaveBeenCalledWith('blob:probe');
	});

	it('meldet einen gescheiterten Druck, schließt den Tab und vermerkt nichts', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(serverAntwort(502));

		await druckeBogen(BOGEN, ETIKETTEN);

		expect(snackbars.addToast).toHaveBeenCalledWith('Fehler beim Erstellen des PDFs', 'error');
		expect(rumpfe('/api/exemplare/etiketten-gedruckt')).toHaveLength(0);
		expect(fenster?.close).toHaveBeenCalledOnce();
	});

	it('nennt beim gescheiterten Druck den Grund, den der Server angibt', async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(
			serverAntwort(403, { error: 'Keine Berechtigung für diese Aktion' })
		);

		await druckeBogen(BOGEN, ETIKETTEN);

		expect(snackbars.addToast).toHaveBeenCalledWith('Keine Berechtigung für diese Aktion', 'error');
		expect(rumpfe('/api/exemplare/etiketten-gedruckt')).toHaveLength(0);
	});

	// Scheiterte der Vermerk nach dem Druck, stand das nur in der Konsole: Die Etiketten blieben
	// unter „Fehlende Etiketten" und wurden womöglich ein zweites Mal gedruckt.
	it.each([
		[
			'bei einer Ablehnung',
			async () => serverAntwort(503, { error: 'Die Datenbank antwortet nicht' })
		],
		['ohne Antwort', () => Promise.reject(new Error('Keine Verbindung zum Server'))]
	])('warnt %s des Vermerks, dass die Etiketten als fehlend gelten', async (_, vermerk) => {
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(antwort(200))
			.mockImplementationOnce(/** @type {any} */ (vermerk));

		await druckeBogen(BOGEN, ETIKETTEN);

		expect(fenster?.location.replace).toHaveBeenCalledWith('blob:probe');
		expect(snackbars.addToast).toHaveBeenCalledWith(
			expect.stringMatching(
				/^Nicht als gedruckt vermerkt: (Die Datenbank antwortet nicht|Keine Verbindung zum Server)\. Die Etiketten stehen weiter unter „Fehlende Etiketten“\.$/
			),
			'warning'
		);
	});

	// Ohne offenes PDF ist nichts gedruckt. Ein Vermerk nähme die Etiketten von der Liste, und
	// niemand druckte sie nach.
	it('vermerkt nichts, wenn der Browser den Tab blockiert', async () => {
		fenster = null;

		await druckeBogen(BOGEN, ETIKETTEN);

		expect(apiFetch).not.toHaveBeenCalled();
		expect(snackbars.addToast).toHaveBeenCalledWith(PDF_BLOCKIERT, 'warning');
	});
});

describe('druckBogen', () => {
	// Die Signatur steht auf jedem Bogen; das große Lernmittel-Etikett ist kein Bogen und trägt
	// immer den Strichcode, auch wenn vorher bei einem Bogen „Signatur“ gewählt war.
	it('druckt die Signatur auf jedem Bogen, nie auf dem großen Lernmittel-Etikett', () => {
		for (const formatId of ['zweckform_l4760', 'standard_52', 'herma_4610']) {
			expect(druckBogen({ formatId, startFeld: 3, aufdruck: 'signatur' })).toEqual({
				formatId,
				startFeld: 3,
				alsQR: false,
				alsSignatur: true,
				mitSignatur: false,
				signaturSchrift: 14
			});
		}
		expect(
			druckBogen({ formatId: 'lernmittel_gross', startFeld: 1, aufdruck: 'signatur' }).alsSignatur
		).toBe(false);
		expect(druckBogen({ formatId: 'herma_4610', startFeld: 1, aufdruck: 'qr' })).toMatchObject({
			alsQR: true,
			alsSignatur: false
		});
	});

	// Hinter dem Code die Signatur: auf jedem Bogen mit Strichcode oder QR-Code, nie auf dem großen
	// Lernmittel-Etikett; dort steht wie immer nur der Strichcode.
	it('setzt hinter den Code die Signatur, nur auf einem Bogen', () => {
		expect(
			druckBogen({ formatId: 'herma_4610', startFeld: 1, aufdruck: 'code39+signatur' })
		).toMatchObject({
			alsQR: false,
			alsSignatur: false,
			mitSignatur: true
		});
		expect(
			druckBogen({ formatId: 'herma_4610', startFeld: 1, aufdruck: 'qr+signatur' })
		).toMatchObject({
			alsQR: true,
			mitSignatur: true
		});
		expect(
			druckBogen({ formatId: 'lernmittel_gross', startFeld: 1, aufdruck: 'code39+signatur' })
				.mitSignatur
		).toBe(false);
	});

	// Wie die Startposition: Was das Feld außerhalb des Rahmens annimmt, druckt mit der Grenze.
	it('hält die Schriftgröße zwischen 8 und 48 pt', () => {
		const groesse = (/** @type {any} */ signaturSchrift) =>
			druckBogen({ formatId: 'herma_4610', startFeld: 1, aufdruck: 'signatur', signaturSchrift })
				.signaturSchrift;
		expect([groesse(20), groesse(3), groesse(60), groesse(null), groesse(undefined)]).toEqual([
			20, 8, 48, 14, 14
		]);
	});
});
