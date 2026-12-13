import { describe, it, expect, vi, beforeEach } from 'vitest';

vi.mock('../../apiFetch.js', () => ({
	apiClient: { patch: vi.fn() }
}));

import { apiClient } from '../../apiFetch.js';
import { useLeserakteFormular } from './useLeserakteFormular.svelte.js';

const patchMock = vi.mocked(apiClient.patch);

/**
 * Ein geräumtes Feld muss den Server als LEERER STRING erreichen, nicht als null.
 *
 * Der Hintergrund steht im Backend (internal/api/leser/leser_aendern.go): Die Stammdatenfelder sind
 * dort *string, und JSON-null bedeutet nil — "nicht mitgeschickt, Spalte in Ruhe
 * lassen". Bis zum 23.08.2026 baute dieses Formular seine Nutzlast als
 * `strasse: formData.strasse || null`; wer eine Adresse oder die Eltern-Mail löschte,
 * bekam "Änderungen gespeichert" zu sehen, während in der Datenbank der alte Wert
 * stehen blieb. Betroffen war genau das, dessen Entfernung jemand verlangen kann.
 *
 * Der Test steht hier und nicht nur als PG-Test im Backend, weil der Rückfall auf
 * dieser Seite passiert: Ein `|| null` ist eine Zeile, die beim nächsten Refactoring
 * harmlos aussieht. Das Gegenstück (Pflichtfelder lassen sich nicht leeren) sichert
 * internal/api/leser/schueler_feld_leeren_pg_test.go ab.
 */
describe('useLeserakteFormular.save', () => {
	beforeEach(() => vi.clearAllMocks());

	const schueler = {
		id: 'abc',
		vorname: 'Mia',
		nachname: 'Muster',
		geburtsdatum: '2012-04-05',
		klasse: '7a',
		abgaenger_jahr: 2031,
		barcode_id: 'S-1',
		strasse: 'Hauptstr',
		hausnummer: '12',
		plz: '60311',
		ort: 'Frankfurt',
		eltern_email: 'eltern@example.org',
		telefon: '06000 1234',
		bemerkung: 'Laptop ausgeliehen'
	};

	function baueFormular() {
		const hook = useLeserakteFormular({
			getStudent: () => schueler,
			onSave: () => {},
			showSnackbar: () => {}
		});
		hook.uebernimmLeser();
		return hook;
	}

	it('schickt geräumte Stammdatenfelder als leeren String, nicht als null', async () => {
		patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
		const hook = baueFormular();

		const geraeumt = [
			'strasse',
			'hausnummer',
			'plz',
			'ort',
			'eltern_email',
			'telefon',
			'bemerkung'
		];
		for (const feld of geraeumt) {
			hook.eingaben[feld] = '';
		}
		await hook.speichere();

		const [, payload] = patchMock.mock.calls[0];
		for (const feld of geraeumt) {
			expect(payload[feld], `${feld} muss als '' rausgehen — null hiesse "nicht anfassen"`).toBe(
				''
			);
		}
	});

	// Ein Klassenwechsel rechnet das Abgangsjahr neu — das tut der Server, sobald eine
	// Klasse OHNE Abgangsjahr ankommt (repository.AbgaengerJahr). Bis zum 17.09.2026 kam
	// nie eine an: Dieses Formular schickte immer den geladenen Wert mit. Ein Kind, das
	// von der 7 in die 10 wechselt, behielt das Abgangsjahr des alten Jahrgangs — und
	// daran hängen die Abgängerliste, die Versetzung und die Löschuhr.
	describe('Abgangsjahr beim Klassenwechsel', () => {
		it('lässt das Abgangsjahr weg, wenn die Klasse wechselt und niemand es angefasst hat', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.klasse = '10a';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload.klasse).toBe('10a');
			expect(
				'abgaenger_jahr' in payload,
				'der Server leitet das Jahr nur ab, wenn keines mitkommt'
			).toBe(false);
		});

		it('schickt ein von Hand gesetztes Abgangsjahr mit — auch beim Klassenwechsel', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.klasse = '10a';
			hook.eingaben.abgaenger_jahr = '2033';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload.abgaenger_jahr, 'wer beides setzt, meint beides').toBe(2033);
		});

		it('lässt Klasse und Abgangsjahr weg, solange niemand sie anfasst', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.vorname = 'Mira';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ vorname: 'Mira' });
		});

		it('schickt ein von Hand geändertes Abgangsjahr allein mit', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.abgaenger_jahr = '2032';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ abgaenger_jahr: 2032 });
		});
	});

	it('schickt geleerte Pflichtfelder ebenfalls als leeren String — der Server lehnt sie ab', async () => {
		patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
		const hook = baueFormular();

		hook.eingaben.vorname = '';
		hook.eingaben.klasse = '';
		await hook.speichere();

		const [, payload] = patchMock.mock.calls[0];
		expect(payload.vorname).toBe('');
		expect(payload.klasse).toBe('');
	});

	// ── Ein Kollege ist kein Schüler mit leeren Feldern ──────────────────────────
	//
	// Bis zum 16.09.2026 baute save() die Nutzlast für JEDEN gleich: klasse, lusd_id,
	// abgaenger_jahr und eltern_email standen immer drin. Bei einem Kollegen waren sie
	// leer — und der leere String heisst bei den Pflichtfeldern "räum das weg", was der
	// Server mit 400 „Bitte das Feld „Klasse“ ausfüllen" beantwortet. Der Befund war
	// deshalb kein fehlendes Feld, sondern ein Formular, das gar nicht speichern KONNTE:
	// „ich kann dort aber keine adressedaten etc nachtragen."
	//
	// Der Test prüft die PAARUNG, nicht den Wert — dieselbe Bugklasse wie bei der
	// LUSD-Klasse am 14.09.2026. „Fehlt im Payload" und „steht als '' im Payload" sehen
	// im Code fast gleich aus und bedeuten im Backend das Gegenteil.
	describe('Kollege (Lehrkraft/LiV)', () => {
		const kollege = {
			id: 'k1',
			vorname: 'Katrin',
			nachname: 'Wendlandt',
			art: 'lehrkraft',
			klasse: null,
			barcode_id: null,
			abgaenger_jahr: null,
			lusd_id: null,
			geburtsdatum: null,
			strasse: null,
			hausnummer: null,
			plz: null,
			ort: null,
			eltern_email: null
		};

		function baueKollegenFormular() {
			const hook = useLeserakteFormular({
				getStudent: () => kollege,
				onSave: () => {},
				showSnackbar: () => {}
			});
			hook.uebernimmLeser();
			return hook;
		}

		// Ein Kollege braucht kein Geburtsdatum: Ein eingetragenes lässt sich wieder löschen.
		it('schickt ein geleertes Geburtsdatum beim Kollegen als leeren String', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = useLeserakteFormular({
				getStudent: () => ({ ...kollege, geburtsdatum: '1980-01-02' }),
				onSave: () => {},
				showSnackbar: () => {}
			});
			hook.uebernimmLeser();

			hook.eingaben.geburtsdatum = '';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ geburtsdatum: '' });
		});

		it('lässt die Schülerfelder ganz weg, statt sie leer mitzuschicken', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueKollegenFormular();

			hook.eingaben.nachname = 'Wendlandt-Neu';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			for (const feld of ['klasse', 'abgaenger_jahr', 'lusd_id']) {
				expect(
					Object.hasOwn(payload, feld),
					`${feld} ist beim Kollegen verschlossen — leer mitgeschickt wäre es eine 400`
				).toBe(false);
			}
			// Hinaus geht, was eingetragen wurde, und sonst nichts.
			expect(payload).toEqual({ nachname: 'Wendlandt-Neu' });
		});

		// Anschrift und Eltern-Adresse führt das Programm für das Kollegium nicht
		// (chk_leser_anschrift_nur_schueler); die Felder sind verschlossen. Was dort dennoch
		// steht, geht nicht hinaus, sonst käme die Akte mit 400 zurück.
		it('schickt Anschrift und Eltern-Adresse beim Kollegen nicht mit', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueKollegenFormular();
			hook.eingaben.strasse = 'Kleegartenstr.';
			hook.eingaben.hausnummer = '8';
			hook.eingaben.plz = '12345';
			hook.eingaben.ort = 'Beispielhausen';
			hook.eingaben.eltern_email = 'privat@example.org';
			hook.eingaben.vorname = 'Katja';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ vorname: 'Katja' });
		});

		// Telefon und Bemerkung gehören jedem Leser, auch dem Kollegen.
		it('schickt Telefon und Bemerkung auch beim Kollegen mit', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueKollegenFormular();
			hook.eingaben.telefon = '06000 1234';
			hook.eingaben.bemerkung = 'Hat den Schlüssel zum Regal 4';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({
				telefon: '06000 1234',
				bemerkung: 'Hat den Schlüssel zum Regal 4'
			});
		});

		// UMGEKEHRT am 16.09.2026 (abends), nach der Blick auf die fertige Maske: Bis
		// dahin liess das Formular die leere Ausweisnummer WEG, weil der Server jedes leere
		// Pflichtfeld mit 400 abwies. Der Preis war ein stilles No-op — wer beim Kollegen
		// eine falsch eingetragene Nummer räumte, bekam „Änderungen gespeichert" und fand
		// sie beim nächsten Öffnen wieder vor. Der Hinweis unter dem Feld („Leer lassen,
		// solange kein Ausweis gedruckt ist") war damit eine Zusage, die die Maske nicht
		// hielt. Seit die Pflicht im Server an die ART gepaart ist (pruefeAusweisLeerung,
		// internal/api/leser/leser_schul_email.go — TestAusweisnummerLeeren belegt beide Seiten), geht
		// das leere Feld mit und leert die Spalte wirklich.
		it('schickt die geleerte Ausweisnummer beim Kollegen MIT — sonst wäre das Leeren ein stilles No-op', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = useLeserakteFormular({
				getStudent: () => ({ ...kollege, barcode_id: 'L-0007' }),
				onSave: () => {},
				showSnackbar: () => {}
			});
			hook.uebernimmLeser();
			hook.eingaben.barcode_id = '';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ barcode_id: '' });
		});

		// Die Schul-Adresse ist das Gegenstück: Sie gehört dem KONTO, nicht der Leserzeile,
		// und geht nur beim Kollegium mit. Beim Schüler wäre schon der leere String eine
		// Aussage, die der Server mit 400 abweist („Ein Schüler bekommt kein Konto").
		it('schickt die Schul-Adresse beim Kollegen mit', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueKollegenFormular();
			hook.eingaben.email = 'neu.kollegin@schule.example';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload.email).toBe('neu.kollegin@schule.example');
		});

		it('schickt eine eingetragene Ausweisnummer sehr wohl mit', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueKollegenFormular();
			hook.eingaben.barcode_id = 'L-0007';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload.barcode_id).toBe('L-0007');
		});

		it('schickt beim Schüler die geänderten Schülerfelder mit, die Schul-Adresse nie', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();
			hook.eingaben.klasse = '7b';
			hook.eingaben.eltern_email = 'neu@example.org';
			// Ein Schüler hat kein Konto: Schon der leere String wäre eine Aussage, die der
			// Server mit 400 abweist. Auch eine getippte Adresse geht nicht mit.
			hook.eingaben.email = 'kind@schule.example';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ klasse: '7b', eltern_email: 'neu@example.org' });
		});
	});

	// Der Server schreibt jedes Feld, das der Rumpf nennt. Schickte die Maske alle Felder mit
	// dem Stand vom Laden der Akte, schriebe sie zurück, was die Versetzung, der LUSD-Import
	// oder ein anderer Platz inzwischen geändert hat — mit der Meldung „gespeichert".
	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den
	// Bindestrich als ß (FACHKONZEPT §1): Gespeichert wird, was die Theke beim Scan nachschlägt.
	describe('Ausweisnummer vom Handscanner', () => {
		it('liest ein ß hinter der Vorsilbe als Bindestrich', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.barcode_id = 'Sß10007';
			await hook.speichere();

			expect(patchMock).toHaveBeenCalledWith('/api/schueler/abc', { barcode_id: 'S-10007' });
		});

		it('schickt eine unberührte Nummer nicht mit, auch wenn sie anders geschrieben ist', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const alt = { ...schueler, barcode_id: 's-1' };
			const hook = useLeserakteFormular({
				getStudent: () => alt,
				onSave: () => {},
				showSnackbar: () => {}
			});
			hook.uebernimmLeser();

			hook.eingaben.ort = 'Offenbach';
			await hook.speichere();

			expect(patchMock).toHaveBeenCalledWith('/api/schueler/abc', { ort: 'Offenbach' });
		});
	});

	describe('nur die geänderten Felder', () => {
		it('nennt nach einer Änderung an der Eltern-Adresse kein anderes Feld', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.eltern_email = 'neu@example.org';
			await hook.speichere();

			expect(patchMock).toHaveBeenCalledWith('/api/schueler/abc', {
				eltern_email: 'neu@example.org'
			});
		});

		it('schickt ohne Änderung nichts und schließt wie nach dem Speichern', async () => {
			const onSave = vi.fn();
			const showSnackbar = vi.fn();
			const hook = useLeserakteFormular({ getStudent: () => schueler, onSave, showSnackbar });
			hook.uebernimmLeser();

			await hook.speichere();

			expect(patchMock).not.toHaveBeenCalled();
			expect(onSave).toHaveBeenCalledTimes(1);
			expect(showSnackbar).toHaveBeenCalledWith('Änderungen gespeichert', 'success');
		});

		it('schickt ein Feld nicht, das getippt und wieder zurückgestellt wurde', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			const hook = baueFormular();

			hook.eingaben.ort = 'Offenbach';
			hook.eingaben.ort = 'Frankfurt';
			hook.eingaben.plz = '63065';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ plz: '63065' });
		});

		// Die Rückfrage vor dem Verwerfen hängt daran (LeserBearbeiten).
		it('meldet Ungespeichertes genau dann, wenn „Speichern" etwas schicken würde', () => {
			const hook = baueFormular();
			expect(hook.hatUngespeichertes(), 'frisch geladen').toBe(false);

			hook.eingaben.ort = 'Offenbach';
			expect(hook.hatUngespeichertes()).toBe(true);

			hook.eingaben.ort = 'Frankfurt';
			expect(hook.hatUngespeichertes(), 'zurückgestellt').toBe(false);
		});

		it('misst nach dem Neufüllen am neuen Stand', async () => {
			patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
			let leser = { ...schueler };
			const hook = useLeserakteFormular({
				getStudent: () => leser,
				onSave: () => {},
				showSnackbar: () => {}
			});
			hook.uebernimmLeser();
			// Die Akte lädt neu, die Versetzung hat die Klasse inzwischen geändert.
			leser = { ...schueler, klasse: '8a', abgaenger_jahr: 2031 };
			hook.uebernimmLeser();

			hook.eingaben.strasse = 'Nebenstr';
			await hook.speichere();

			const [, payload] = patchMock.mock.calls[0];
			expect(payload).toEqual({ strasse: 'Nebenstr' });
		});
	});

	// Geburtsdatum und Abgangsjahr eines Schülers lassen sich nicht leeren. Als null hieße die Angabe
	// „nicht mitgeschickt“: Die Maske meldete „Änderungen gespeichert“, und der alte Wert stünde da.
	it('schickt ein geleertes Geburtsdatum und Abgangsjahr so, dass der Server es ablehnt', async () => {
		patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
		const hook = baueFormular();

		hook.eingaben.geburtsdatum = '';
		hook.eingaben.abgaenger_jahr = null;
		await hook.speichere();

		const [, payload] = patchMock.mock.calls[0];
		expect(payload).toEqual({ geburtsdatum: '', abgaenger_jahr: 0 });
	});

	it('schickt ein nie gesetztes Geburtsdatum nicht mit (Altdaten bleiben speicherbar)', async () => {
		patchMock.mockResolvedValueOnce(/** @type {any} */ ({ ok: true }));
		const hook = useLeserakteFormular({
			getStudent: () => ({ ...schueler, geburtsdatum: null }),
			onSave: () => {},
			showSnackbar: () => {}
		});
		hook.uebernimmLeser();

		hook.eingaben.strasse = 'Nebenstr';
		await hook.speichere();

		const [, payload] = patchMock.mock.calls[0];
		expect(payload).toEqual({ strasse: 'Nebenstr' });
	});
});
