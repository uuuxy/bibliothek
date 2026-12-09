import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { readFileSync } from 'node:fs';
import {
	designFuerDruck,
	ladeAusweisDesign,
	meldeDesignNichtGeladen
} from './ausweisDesignLaden.js';
import { defaultFrontElements, idStore, PLATZHALTER_SCHULNAME } from './idDesignerStore.svelte.js';
import { vergissDesignLadezustand } from './designSitzung.js';
import { apiFetch } from '../apiFetch.js';
import { snackbars } from '../stores/snackbars.svelte.js';
import { authStore } from '../stores/authStore.svelte.js';
import { ohneKommentare, relPfad, sammleQuelldateien, srcRoot } from '../hygiene-quellen.js';
import { serverAntwort } from '../serverAntwort.js';

// leseApiFehler bleibt echt (ARCHITEKTUR.md 8.14).
vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

/** @param {any} daten */
const antwort = (daten) => /** @type {any} */ ({ ok: true, json: async () => daten });

beforeEach(() => {
	vi.clearAllMocks();
	vergissDesignLadezustand();
	idStore.printMode = 'card';
});

describe('ladeAusweisDesign', () => {
	it('zwei Bauteile derselben Seite teilen sich einen Abruf', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({ printMode: 'etikett' }));

		const ergebnisse = await Promise.all([ladeAusweisDesign(), ladeAusweisDesign()]);

		expect(ergebnisse).toEqual([true, true]);
		expect(apiFetch).toHaveBeenCalledTimes(1);
		expect(apiFetch).toHaveBeenCalledWith('/api/ausweis-layout', undefined);
		expect(idStore.printMode).toBe('etikett');
	});

	// Die Akte lädt auch an der Theke: Eine Meldung ginge dort bei jedem Leser auf.
	it('bleibt bei einem gescheiterten Abruf still und nennt das Ergebnis', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('Netz weg'));

		expect(await ladeAusweisDesign()).toBe(false);
		expect(snackbars.addToast).not.toHaveBeenCalled();
		expect(idStore.printMode).toBe('card');
	});

	it('wertet eine Antwort mit Fehlerstatus wie einen gescheiterten Abruf', async () => {
		vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: false, status: 500 }));

		expect(await ladeAusweisDesign()).toBe(false);
	});

	it('versucht es nach einem gescheiterten Abruf beim nächsten Aufruf erneut', async () => {
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('Netz weg'));
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort({ printMode: 'etikett' }));

		expect(await ladeAusweisDesign()).toBe(false);
		expect(await ladeAusweisDesign()).toBe(true);
		expect(apiFetch).toHaveBeenCalledTimes(2);
		expect(idStore.printMode).toBe('etikett');
	});

	it('lädt in derselben Sitzung kein zweites Mal', async () => {
		// Ein zweiter Abruf überschriebe Änderungen aus dem Designer, die noch nicht
		// gespeichert sind.
		vi.mocked(apiFetch).mockResolvedValue(antwort({ printMode: 'etikett' }));
		await ladeAusweisDesign();
		idStore.printMode = 'card';

		expect(await ladeAusweisDesign()).toBe(true);
		expect(apiFetch).toHaveBeenCalledTimes(1);
		expect(idStore.printMode).toBe('card');
	});
});

describe('designFuerDruck', () => {
	afterEach(() => document.body.replaceChildren());

	/** Eine Karte der Druckfläche mit einem Bild, dessen Laden der Test in der Hand hat. */
	function karteMitBild() {
		const karte = document.createElement('div');
		karte.className = 'print-card-box';
		const bild = document.createElement('img');
		/** @type {() => void} */
		let fertig = () => {};
		bild.decode = vi.fn(() => new Promise((ok) => (fertig = () => ok(undefined))));
		karte.append(bild);
		document.body.append(karte);
		return { bild, bildIstDa: () => fertig() };
	}

	// Die Seite bleibt tagelang offen; Design und Schule ändern sich an anderen Plätzen.
	it('holt das Design vor jedem Druck neu und nimmt, was der Server jetzt sagt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({ front: { elements: defaultFrontElements() } }));
		await ladeAusweisDesign();
		const kopf = () => idStore.front.elements.find((e) => e.id === 'header')?.content;
		expect(kopf()).toBe(PLATZHALTER_SCHULNAME);

		vi.mocked(apiFetch).mockResolvedValue(
			antwort({
				schule: { name: 'Erika-Muster-Schule', adresse: 'Schulstraße 1, 12347 Musterstadt' }
			})
		);
		expect(await designFuerDruck()).toBe(true);

		expect(apiFetch).toHaveBeenCalledTimes(2);
		expect(kopf()).toBe('Erika-Muster-Schule');
	});

	// Das Holen dauert: Ein zweiter Klick davor brächte nach dem ersten Druckdialog einen zweiten.
	it('gibt bei einem Doppelklick den Druck einmal frei', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort({ schule: { name: 'Schule', adresse: 'Weg 1' } })
		);

		expect(await Promise.all([designFuerDruck(), designFuerDruck()])).toEqual([true, false]);
		expect(snackbars.addToast).not.toHaveBeenCalled();
		expect(await designFuerDruck(), 'der nächste Druck').toBe(true);
	});

	// Hängt der Server, käme der Druckdialog sonst erst nach der langen Frist von apiFetch.
	it('wartet mit einem vorhandenen Stand nur kurz auf den Server', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort({ schule: { name: 'Schule', adresse: 'Weg 1' } })
		);
		await designFuerDruck();
		expect(vi.mocked(apiFetch).mock.lastCall?.[1]).toBeUndefined();

		await designFuerDruck();
		expect(vi.mocked(apiFetch).mock.lastCall?.[1]).toEqual({ timeoutMs: 3000 });
	});

	// An der Theke fällt das Netz aus; die Karte steht im Speicher und lässt sich trotzdem drucken.
	it('druckt ohne Antwort mit dem Stand, der schon da ist, und ohne Meldung', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort({ schule: { name: 'Erika-Muster-Schule', adresse: 'Schulstraße 1' } })
		);
		await ladeAusweisDesign();

		vi.mocked(apiFetch).mockRejectedValue(new Error('Keine Verbindung zum Server'));
		expect(await designFuerDruck()).toBe(true);
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	// Mit dem Grund: Ein fester Satz hieß bei jedem Fehlschlag gleich.
	it('druckt nicht mit den Standardwerten: Scheitert der Abruf, steht die Meldung mit dem Grund da', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('Keine Verbindung zum Server'));

		expect(await designFuerDruck()).toBe(false);
		expect(snackbars.addToast).toHaveBeenCalledTimes(1);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Nicht gedruckt, das Ausweis-Design ist nicht geladen: Keine Verbindung zum Server',
			'error'
		);
	});

	it('nennt den Grund, den der Server angibt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			serverAntwort(503, { error: 'Die Datenbank antwortet nicht' })
		);

		expect(await designFuerDruck()).toBe(false);
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Nicht gedruckt, das Ausweis-Design ist nicht geladen: Die Datenbank antwortet nicht',
			'error'
		);
	});

	it('lädt ein fehlendes Design vor dem Druck nach und wartet auf die Bilder der Karten', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort({ printMode: 'card', schule: { name: 'Schule', adresse: 'Weg 1' } })
		);
		const { bild, bildIstDa } = karteMitBild();
		let frei = false;

		const druck = designFuerDruck().then((ergebnis) => {
			frei = true;
			return ergebnis;
		});
		await vi.waitFor(() => expect(bild.decode).toHaveBeenCalledTimes(1));
		expect(frei).toBe(false);

		bildIstDa();
		expect(await druck).toBe(true);
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	it('wartet nicht ewig auf ein Bild, das sich nicht laden lässt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({ printMode: 'card' }));
		const karte = document.createElement('div');
		karte.className = 'print-card-box';
		const bild = document.createElement('img');
		bild.decode = vi.fn(() => Promise.reject(new Error('kein Bild')));
		karte.append(bild);
		document.body.append(karte);

		expect(await designFuerDruck()).toBe(true);
	});
});

// Ohne Namen in den Einstellungen bleibt der Platzhalter auf der Karte. Gedruckt wird trotzdem,
// aber nicht ohne ein Wort.
describe('designFuerDruck: Musterschule auf der Karte', () => {
	it('warnt, wenn die Schule in den Einstellungen fehlt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({ front: { elements: defaultFrontElements() } }));

		expect(await designFuerDruck()).toBe(true);

		expect(snackbars.addToast).toHaveBeenCalledWith(
			expect.stringContaining('Musterschule'),
			'warning'
		);
	});

	// Die Kategorie „Schule“ hat nur, wer manage_school_settings hat. Den anderen nennt die Meldung
	// das Recht statt eines Wegs, den ihr Menü nicht zeigt.
	it.each([
		[
			['view_students'],
			'Name und Anschrift einzutragen braucht das Recht „Schule und Ausleihregeln einstellen“.'
		],
		[
			['view_students', 'manage_school_settings'],
			'Name und Anschrift fehlen in den Einstellungen unter „Schule“.'
		]
	])('sagt mit %j: %s', async (permissions, satz) => {
		const vorher = authStore.currentUser;
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		try {
			vi.mocked(apiFetch).mockResolvedValue(
				antwort({ front: { elements: defaultFrontElements() } })
			);

			expect(await designFuerDruck()).toBe(true);

			expect(snackbars.addToast).toHaveBeenCalledWith(
				`Auf dem Ausweis steht noch die Musterschule. ${satz}`,
				'warning'
			);
		} finally {
			authStore.currentUser = vorher;
		}
	});

	it('schweigt, wenn die Schule eingetragen ist', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort({
				front: { elements: defaultFrontElements() },
				schule: { name: 'Erika-Muster-Schule', adresse: 'Schulstraße 1, 12347 Musterstadt' }
			})
		);

		expect(await designFuerDruck()).toBe(true);

		expect(snackbars.addToast).not.toHaveBeenCalled();
	});
});

describe('meldeDesignNichtGeladen', () => {
	it('sagt mit dem Grund, dass ohne das Design nicht gedruckt wird', async () => {
		vi.mocked(apiFetch).mockRejectedValue(new Error('Keine Verbindung zum Server'));
		await ladeAusweisDesign();

		meldeDesignNichtGeladen();

		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Ausweis-Design nicht geladen: Keine Verbindung zum Server. Ausweise lassen sich gerade nicht drucken.',
			'error'
		);
	});
});

// Ein Druckweg, der das Design selbst abruft, kennt weder den geteilten Abruf noch die
// Sperre des Drucks. Die Ablage des Designers lädt eigens: Sie zeigt den Fehler an der
// Leinwand und sperrt das Speichern.
const ABRUFER = [
	'src/lib/designer/ausweisDesignLaden.js',
	'src/lib/designer/idDesignPersistenz.svelte.js'
];
const MUSTER = /['"`]\/api\/ausweis-layout['"`]/;

describe('Abruf des Ausweis-Designs', () => {
	it('steht nur im Lader und in der Ablage des Designers', () => {
		const treffer = sammleQuelldateien(srcRoot)
			.filter((f) => MUSTER.test(ohneKommentare(readFileSync(f, 'utf8'))))
			.map(relPfad)
			.sort();
		expect(treffer).toEqual(ABRUFER);
	});

	it('Selbstprobe: der Detektor fasst die Aufrufformen und keine Erwähnung im Kommentar', () => {
		for (const form of [
			"apiFetch('/api/ausweis-layout')",
			'apiFetch("/api/ausweis-layout", { method: \'PUT\' })',
			'fetch(`/api/ausweis-layout`)'
		]) {
			expect(MUSTER.test(ohneKommentare(form)), form).toBe(true);
		}
		expect(MUSTER.test(ohneKommentare("// lädt über apiFetch('/api/ausweis-layout')"))).toBe(false);
	});
});
