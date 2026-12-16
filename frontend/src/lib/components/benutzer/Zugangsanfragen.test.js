import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, waitFor } from '@testing-library/svelte';
import Zugangsanfragen from './Zugangsanfragen.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';

// Die zweite Quelle der Warnung fragt den Server (Kandidatensuche des Zusammenführens).
// Ohne Mock antwortet niemand — die bestehenden Fälle unten haben keine leser_id und
// lösen deshalb gar keine Anfrage aus.
// importOriginal statt eines vollständigen Ersatzes: Seit die Komponente den authStore
// liest, hängt an diesem Modul auch dessen Sitzungs-Haken
// (registriereSitzungAbgelaufenHandler). Ein Mock, der nur apiFetch kennt, liesse ihn
// fehlen — die Datei bräche beim Laden, noch bevor ein Test läuft.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(async () => ({ ok: true, json: async () => [] })),
	leseApiFehler: vi.fn(async () => '')
}));

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	vi.mocked(apiFetch).mockResolvedValue(/** @type {any} */ ({ ok: true, json: async () => [] }));
	// Ohne Recht kein Knopf — die Fälle, die nur den Text prüfen, laufen ohne Anmeldung.
	authStore.currentUser = null;
});

// Ein Antrag aus der Selbstanmeldung (aktiv=false + zugang_beantragt_am) muss ÜBER der
// Tabelle stehen — ein bewusst deaktiviertes Konto (ohne Antragszeit) nicht.
describe('Zugangsanfragen', () => {
	const mitRecht = { rolle: 'mitarbeiter', permissions: ['merge_students'] };

	it('nennt offene Anträge mit Zahl und Namen, ignoriert deaktivierte Konten', () => {
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'e@x',
					aktiv: false,
					zugang_beantragt_am: '2026-08-26T10:00:00Z'
				},
				{
					vorname: 'Alt',
					nachname: 'Konto',
					email: 'a@x',
					aktiv: false,
					zugang_beantragt_am: null
				},
				{
					vorname: 'Aktiv',
					nachname: 'Schon',
					email: 's@x',
					aktiv: true,
					zugang_beantragt_am: '2026-08-01T10:00:00Z'
				}
			]
		});
		const status = screen.getByRole('status');
		expect(status.textContent).toContain('1 Zugangsanfrage aus der Selbstanmeldung wartet');
		expect(status.textContent).toContain('Erika Musterfrau');
		expect(status.textContent).not.toContain('Alt Konto');
	});

	// Eine aus der bisherigen Bibliothekssoftware übernommene Lehrkraft hat keine E-Mail, nur eine Platzhalter-Adresse
	// (internal/altsoftware: altsoftware-<id>@altsoftware.invalid). Meldet sie sich selbst an, findet die
	// Anmeldung sie nicht und legt einen zweiten Eintrag an — Ausweis und Ausleihen am ersten,
	// Anmeldung am zweiten. Verbunden wird bewusst nicht automatisch (gleicher Name heißt nicht
	// gleiche Person); die Freischaltung muss den Treffer aber zeigen.
	it('zeigt beim Antrag den gleichnamigen Eintrag aus der Übernahme', () => {
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'erika.musterfrau@schule.example',
					aktiv: false,
					zugang_beantragt_am: '2026-09-16T07:00:00Z'
				},
				{
					vorname: 'erika',
					nachname: 'Musterfrau ',
					email: 'altsoftware-1234@altsoftware.invalid',
					barcode_id: 'L-1234',
					leser_id: 'leser-altsoftware',
					aktiv: true,
					zugang_beantragt_am: null
				}
			]
		});
		const text = screen.getByRole('status').textContent ?? '';
		expect(text).toContain('Ausweis L-1234');
		expect(text).toContain('steht schon aus der Übernahme im Bestand');
	});

	it('zeigt keinen Treffer für eine gleichnamige Person mit eigener Adresse', () => {
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'erika.musterfrau@schule.example',
					aktiv: false,
					zugang_beantragt_am: '2026-09-16T07:00:00Z'
				},
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'e.musterfrau@schule.example',
					barcode_id: 'L-77',
					aktiv: true,
					zugang_beantragt_am: null
				}
			]
		});
		expect(screen.getByRole('status').textContent).not.toContain('im Bestand');
	});

	// Der Altbestand: ein Kollege, der vor der Schul-E-Mail-Pflicht von Hand eingetragen
	// wurde. Er hat eine Leserzeile, aber KEIN Konto — in `konten` steht er also nicht, und
	// die Warnung über die Platzhalter aus der bisherigen Bibliothekssoftware konnte ihn nicht sehen. Gefunden wird er
	// über die Kandidatensuche, von der Leserzeile des Antrags aus.
	it('zeigt den gleichnamigen Eintrag aus der Leserdatei, der noch kein Konto hat', async () => {
		authStore.currentUser = mitRecht;
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{ id: 'leser-alt', vorname: 'Erika', nachname: 'Musterfrau', barcode_id: 'A-4711' }
				]
			})
		);
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'erika.musterfrau@schule.example',
					leser_id: 'leser-neu',
					aktiv: false,
					zugang_beantragt_am: '2026-09-16T07:00:00Z'
				}
			]
		});
		await waitFor(() => {
			const text = screen.getByRole('status').textContent ?? '';
			expect(text).toContain('steht schon in der Leserdatei, bisher ohne Zugang');
			expect(text).toContain('Ausweis A-4711');
			expect(text).toContain('Beide Einträge gehören zusammen');
		});
		expect(vi.mocked(apiFetch).mock.calls[0][0]).toContain(
			'/api/schueler/leser-neu/zusammenfuehren-kandidaten?q=Musterfrau'
		);
	});

	it('nennt niemanden mit Konto „bisher ohne Zugang“ und die Lehrkraft aus der bisherigen Bibliothekssoftware nur einmal', async () => {
		authStore.currentUser = mitRecht;
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [
					{ id: 'leser-altsoftware', vorname: 'Erika', nachname: 'Musterfrau', barcode_id: 'L-1' },
					{ id: 'leser-konto', vorname: 'Erika', nachname: 'Musterfrau', barcode_id: 'A-2' }
				]
			})
		);
		const antrag = {
			vorname: 'Erika',
			nachname: 'Musterfrau',
			email: 'erika.musterfrau@schule.example',
			leser_id: 'leser-neu',
			aktiv: false,
			zugang_beantragt_am: '2026-09-16T07:00:00Z'
		};
		const altsoftware = {
			vorname: 'Erika',
			nachname: 'Musterfrau',
			email: 'altsoftware-1@altsoftware.invalid',
			leser_id: 'leser-altsoftware',
			aktiv: true
		};
		const mitKonto = {
			...altsoftware,
			email: 'e.musterfrau@schule.example',
			leser_id: 'leser-konto'
		};
		const screen = render(Zugangsanfragen, { konten: [antrag, altsoftware, mitKonto] });
		await waitFor(() => expect(vi.mocked(apiFetch)).toHaveBeenCalled());
		await new Promise((fertig) => setTimeout(fertig, 20));
		const text = screen.getByRole('status').textContent ?? '';
		expect(text).not.toContain('bisher ohne Zugang');
		expect(text.split('steht schon aus der Übernahme im Bestand').length - 1).toBe(1);
	});

	it('erkennt den aus der Adresse geratenen Namen ohne Umlaut', () => {
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Ruth',
					nachname: 'Oevermann',
					email: 'ruth.oevermann@schule.example',
					aktiv: false,
					zugang_beantragt_am: '2026-09-16T07:00:00Z'
				},
				{
					vorname: 'Ruth',
					nachname: 'Övermann',
					email: 'altsoftware-7@altsoftware.invalid',
					leser_id: 'leser-altsoftware',
					aktiv: true
				}
			]
		});
		expect(screen.getByRole('status').textContent).toContain('steht schon aus der Übernahme');
	});

	it('meldet einen anders heissenden Treffer nicht', async () => {
		authStore.currentUser = mitRecht;
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				json: async () => [{ id: 'x', vorname: 'Erik', nachname: 'Musterfrau', barcode_id: 'A-9' }]
			})
		);
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'erika.musterfrau@schule.example',
					leser_id: 'leser-neu',
					aktiv: false,
					zugang_beantragt_am: '2026-09-16T07:00:00Z'
				}
			]
		});
		await waitFor(() => expect(vi.mocked(apiFetch)).toHaveBeenCalled());
		expect(screen.getByRole('status').textContent).not.toContain('bisher ohne Zugang');
	});

	// Die Kandidatensuche verlangt merge_students, sonst antwortet der Server mit 403. Ohne das Recht
	// fragt die Zeile nicht; die Freischaltungs-Zeile steht trotzdem unverändert.
	it('fragt ohne das Recht zum Zusammenführen den Server nicht', async () => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['manage_users'] };
		const screen = render(Zugangsanfragen, {
			konten: [
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'erika.musterfrau@schule.example',
					leser_id: 'leser-neu',
					aktiv: false,
					zugang_beantragt_am: '2026-09-16T07:00:00Z'
				}
			]
		});
		await waitFor(() =>
			expect(screen.getByRole('status').textContent).toContain('1 Zugangsanfrage')
		);
		expect(screen.getByRole('status').textContent).not.toContain('bisher ohne Zugang');
		expect(vi.mocked(apiFetch)).not.toHaveBeenCalled();
	});

	it('zeigt nichts, wenn kein Antrag offen ist', () => {
		const screen = render(Zugangsanfragen, {
			konten: [
				{ vorname: 'Alt', nachname: 'Konto', email: 'a@x', aktiv: false, zugang_beantragt_am: null }
			]
		});
		expect(screen.queryByRole('status')).toBeNull();
	});
});

// „Das ist dieselbe Person" — der Knopf, der aus zwei Einträgen einen macht.
//
// Bis zum 16.09.2026 riet die Zeile, die Anfrage zu löschen und die Adresse am
// vorhandenen Eintrag nachzutragen. Das Löschen nimmt aber nur die KONTOZEILE mit; die
// Leserzeile, die der Wächter trg_benutzer_hat_leserzeile an jedes Konto ohne leser_id
// hängt, bleibt als Waise stehen — mit dem aus der Adresse geratenen Namen, ohne Ausweis,
// ohne Konto. Also genau der Doppeleintrag, vor dem die Zeile warnt.
describe('Zugangsanfrage zuordnen', () => {
	const anfrage = {
		id: 'konto-neu',
		vorname: 'Erika',
		nachname: 'Musterfrau',
		email: 'erika.musterfrau@schule.example',
		leser_id: 'leser-neu',
		aktiv: false,
		zugang_beantragt_am: '2026-09-16T07:00:00Z'
	};

	/** @param {any[]} kandidaten */
	const mitKandidaten = (kandidaten) =>
		vi.mocked(apiFetch).mockImplementation(
			/** @type {any} */ (
				async (/** @type {string} */ url) => {
					if (url.includes('zusammenfuehren-kandidaten')) {
						return { ok: true, json: async () => kandidaten };
					}
					return { ok: true, json: async () => ({ ziel_id: 'leser-alt' }) };
				}
			)
		);

	it('ordnet in der richtigen Richtung zu: der vorhandene Eintrag bleibt', async () => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['merge_students'] };
		mitKandidaten([
			{ id: 'leser-alt', vorname: 'Erika', nachname: 'Musterfrau', barcode_id: 'A-4711' }
		]);
		let neuGeladen = 0;
		const screen = render(Zugangsanfragen, {
			konten: [anfrage],
			onZugeordnet: () => {
				neuGeladen += 1;
			}
		});

		const knopf = await screen.findByRole('button', { name: 'Das ist dieselbe Person' });
		knopf.click();

		await waitFor(() => expect(neuGeladen).toBe(1));
		const aufruf = vi
			.mocked(apiFetch)
			.mock.calls.find(
				(c) => String(c[0]).includes('/zusammenfuehren') && !String(c[0]).includes('-kandidaten')
			);
		if (!aufruf) throw new Error('das Zuordnen hat den Server nie gerufen');
		// Die RICHTUNG ist der Kern: Ziel (in der Adresse) ist der vorhandene Eintrag, er
		// behält Ausweis und Bücher. Quelle ist die Zeile des Wächters, sie geht darin auf.
		// Verkehrt herum verschwände der vorhandene Eintrag, und der aus der Adresse
		// geratene Name bliebe übrig — still und nur über das Protokoll zu reparieren.
		expect(aufruf[0]).toBe('/api/schueler/leser-alt/zusammenfuehren');
		expect(JSON.parse(String(/** @type {any} */ (aufruf[1]).body))).toEqual({
			quelle_id: 'leser-neu'
		});
	});

	// Der Knopf hängt am Recht des Servers (merge_students, internal/api/routen_leser.go). Ohne
	// das Recht bliebe er stehen und lieferte 403 — die WARNUNG muss trotzdem bleiben,
	// sonst verschwindet die Dublette aus dem Blick, statt aufgelöst zu werden.
	it('zeigt ohne das Recht keinen Knopf, aber den Hinweis', async () => {
		authStore.currentUser = { rolle: 'mitarbeiter', permissions: ['manage_users'] };
		const screen = render(Zugangsanfragen, {
			konten: [
				anfrage,
				{
					vorname: 'Erika',
					nachname: 'Musterfrau',
					email: 'altsoftware-1234@altsoftware.invalid',
					barcode_id: 'L-1234',
					leser_id: 'leser-altsoftware',
					aktiv: true,
					zugang_beantragt_am: null
				}
			]
		});

		await waitFor(() => expect(screen.getByRole('status').textContent).toContain('Ausweis L-1234'));
		expect(screen.getByRole('status').textContent).toContain('Wer Einträge zusammenführen darf');
		expect(screen.queryByRole('button', { name: 'Das ist dieselbe Person' })).toBeNull();
	});
});
