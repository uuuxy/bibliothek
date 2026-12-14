import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import Konten from './Konten.svelte';
import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';

// importOriginal statt eines vollständigen Ersatzes: Am Modul hängt auch der Sitzungs-Haken
// des authStore (siehe Zugangsanfragen.test.js).
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	leseApiFehler: vi.fn(async () => 'Der Server meldet einen Fehler.')
}));

const KONTO = {
	id: 'u1',
	vorname: 'Kora',
	nachname: 'Muster',
	email: 'kora@test.local',
	barcode_id: 'A-11266',
	rolle: 'kollegium',
	aktiv: true,
	zugang_beantragt_am: null
};

const antwort = (/** @type {any} */ daten, ok = true, status = 200) =>
	/** @type {any} */ ({
		ok,
		status,
		json: async () => daten,
		text: async () => JSON.stringify(daten)
	});

/** Die Liste antwortet mit einem Konto; jede andere Anfrage mit `sonst`. */
function server(/** @type {any} */ sonst = antwort({})) {
	vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
		adresse === '/api/benutzer' && !optionen ? antwort([KONTO]) : sonst
	);
}

async function benutzerliste() {
	const screen = render(Konten);
	await screen.findByRole('table', { name: 'Benutzerkonten' });
	return screen;
}

const meldungen = () => snackbars.toasts.map((t) => [t.message, t.type]);

/** Über der Suche steht nur das Reiterband; Meldungen und Zeilen folgen ihr im Dokument. */
const stehtUnterDerSuche = (/** @type {Element} */ el) =>
	!!(
		/** @type {HTMLElement} */ (
			document.getElementById('benutzer-suchfeld')
		).compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING
	);

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
	server();
	authStore.currentUser = null;
	for (const t of [...snackbars.toasts]) snackbars.removeToast(t.id);
	bestaetigungStore.antworten(null);
});

/** Öffnet „Benutzer anlegen“, füllt die Pflichtfelder und sendet. */
async function legeAn(/** @type {any} */ screen, email = 'nele@test.local') {
	await fireEvent.click(screen.getByRole('button', { name: /Benutzer anlegen/ }));
	const dialog = screen.getByRole('dialog');
	for (const [feld, wert] of [
		['Vorname*', 'Nele'],
		['Nachname*', 'Neu'],
		['E-Mail Adresse*', email]
	])
		await fireEvent.input(within(dialog).getByLabelText(feld), { target: { value: wert } });
	await fireEvent.submit(/** @type {HTMLFormElement} */ (dialog.querySelector('form')));
	return dialog;
}

describe('Benutzerliste: Meldungen', () => {
	// Die Seite trug eine eigene Erfolgsmeldung unten rechts. Die Anwendung hat eine Stelle
	// für Meldungen; zwei Stellen sehen verschieden aus und stehen verschieden lang.
	it('meldet das Anlegen über die Meldungen der Anwendung', async () => {
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: /Benutzer anlegen/ }));

		const dialog = screen.getByRole('dialog');
		for (const [feld, wert] of [
			['Vorname*', 'Nele'],
			['Nachname*', 'Neu'],
			['E-Mail Adresse*', 'nele@test.local']
		])
			await fireEvent.input(within(dialog).getByLabelText(feld), { target: { value: wert } });
		await fireEvent.submit(/** @type {HTMLFormElement} */ (dialog.querySelector('form')));

		await waitFor(() =>
			expect(meldungen()).toEqual([['Benutzer erfolgreich angelegt', 'success']])
		);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('meldet das Löschen über die Meldungen der Anwendung', async () => {
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		await fireEvent.click(
			within(screen.getByRole('dialog')).getByRole('button', { name: 'Löschen' })
		);

		await waitFor(() =>
			expect(meldungen()).toEqual([['Benutzer erfolgreich gelöscht', 'success']])
		);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	// „Benutzer unwiderruflich löschen?" entfernt nur den Zugang. Trägt die Person einen Ausweis,
	// bleibt ihr Eintrag mit Namen in der Leserdatei, ohne Frist. Dialog und Meldung sagten das
	// nicht: Wer das Konto einer Lehrkraft löschte, die die Schule verlassen hat, hielt ihre
	// Daten für gelöscht.
	it('sagt vor dem Löschen, was bleibt, und danach, dass der Eintrag in der Leserdatei steht', async () => {
		const screen = await benutzerliste();
		server(antwort({ status: 'success', leser_bleibt: true }));
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		const dialog = screen.getByRole('dialog', { name: 'Benutzer unwiderruflich löschen?' });
		const text = (dialog.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain(
			'Gelöscht wird der Zugang von Kora Muster zum Programm. Trägt die Person einen Ausweis, bleibt ihr Eintrag in der Leserdatei stehen; dort lässt er sich löschen.'
		);
		expect(text).not.toContain('Sind Sie sicher');

		await fireEvent.click(within(dialog).getByRole('button', { name: 'Löschen' }));

		await waitFor(() =>
			expect(meldungen()).toEqual([
				[
					'Zugang gelöscht. Der Eintrag der Person in der Leserdatei bleibt; dort lässt er sich löschen.',
					'success'
				]
			])
		);
	});

	// Ein Konto mit offenen Ausleihen lässt sich nicht löschen; der Satz des Servers sagt, was zu
	// tun ist. M3, Dialogs: „General errors such as network issues preventing saving or submitting
	// should appear in a basic dialog when the confirming action fails.“ Die Rückfrage bleibt.
	it('nennt den Grund eines gescheiterten Löschens im Dialog „Nicht gelöscht“ und lässt die Rückfrage offen', async () => {
		server(antwort({}, false, 409));
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		const dialog = screen.getByRole('dialog');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Löschen' }));

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gelöscht'));
		expect(bestaetigungStore.anfrage?.text).toBe('Der Server meldet einen Fehler.');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(within(dialog).queryByRole('alert')).toBeNull();
		expect(meldungen()).toEqual([]);

		server();
		bestaetigungStore.antworten(true);
		await waitFor(() =>
			expect(meldungen()).toEqual([['Benutzer erfolgreich gelöscht', 'success']])
		);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	// M3, Dialogs: „Dismissive actions are never disabled." Die Anfrage lässt sich nicht
	// zurückholen; „Abbrechen" schließt den Dialog wie Escape, das Ergebnis steht auf der Seite.
	it('lässt „Abbrechen" bedienbar, solange gelöscht wird, und meldet das Ergebnis auf der Seite', async () => {
		/** @type {(antwort: any) => void} */
		let beantworte = () => {};
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen
				? antwort([KONTO])
				: new Promise((fertig) => (beantworte = fertig))
		);
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		const dialog = screen.getByRole('dialog');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Löschen' }));

		const knopf = (/** @type {string} */ name) =>
			/** @type {HTMLButtonElement} */ (within(dialog).getByRole('button', { name }));
		expect(knopf('Löschen').disabled).toBe(true);
		expect(knopf('Abbrechen').disabled).toBe(false);
		await fireEvent.click(knopf('Abbrechen'));
		expect(screen.queryByRole('dialog')).toBeNull();

		beantworte(antwort({}, false, 409));
		const meldung = await screen.findByRole('alert');
		expect(meldung.textContent).toContain('Der Server meldet einen Fehler.');

		await fireEvent.click(screen.getByRole('button', { name: 'Meldung schließen' }));
		expect(screen.queryByRole('alert')).toBeNull();
	});

	// FACHKONZEPT 12.2: Kommt die Antwort erst, wenn die Rückfrage zu ist oder ein anderes Konto
	// zeigt, schließt sie nichts.
	it('lässt die Rückfrage zu einem anderen Konto stehen, wenn die Löschung danach ankommt', async () => {
		const ZWEITES = {
			...KONTO,
			id: 'u2',
			vorname: 'Ben',
			nachname: 'Beispiel',
			email: 'b@test.local'
		};
		/** @type {(antwort: any) => void} */
		let beantworte = () => {};
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen
				? antwort([KONTO, ZWEITES])
				: new Promise((fertig) => (beantworte = fertig))
		);
		const screen = await benutzerliste();
		const imDialog = (/** @type {string} */ name) =>
			within(screen.getByRole('dialog')).getByRole('button', { name });
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		await fireEvent.click(imDialog('Löschen'));
		await fireEvent.click(imDialog('Abbrechen'));
		await fireEvent.click(screen.getByRole('button', { name: 'Ben Beispiel löschen' }));

		beantworte(antwort({}));
		await waitFor(() => expect(meldungen().some(([, typ]) => typ === 'success')).toBe(true));
		expect(screen.getByRole('dialog').textContent).toContain('Ben Beispiel');
	});

	// M3, Dialogs: „Buttons are aligned to the trailing edge of the dialog … The confirmation
	// button is always closest to the edge." So steht es auch in der Rückfrage des Hauses.
	it('stellt die Knöpfe der Lösch-Rückfrage an den rechten Rand, Löschen außen', async () => {
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		const dialog = screen.getByRole('dialog');

		const knoepfe = within(dialog).getAllByRole('button');
		expect(knoepfe.map((k) => k.textContent?.trim())).toEqual(['Abbrechen', 'Löschen']);
		const zeile = /** @type {HTMLElement} */ (knoepfe[0].parentElement);
		expect(knoepfe[1].parentElement).toBe(zeile);
		expect(zeile.className.split(/\s+/)).toContain('justify-end');
		expect(zeile.className).not.toMatch(/justify-center/);
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“ Das Formular bleibt mit den
	// Eingaben offen; „Erneut versuchen“ sendet es noch einmal.
	it('nennt einen allgemeinen Fehler im Dialog „Nicht gespeichert“ und sendet auf Wunsch noch einmal', async () => {
		server(antwort({ error: 'Der Server meldet einen Fehler.' }, false, 500));
		const screen = await benutzerliste();
		const dialog = await legeAn(screen);

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gespeichert'));
		expect(bestaetigungStore.anfrage?.text).toBe('Der Server meldet einen Fehler.');
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(within(dialog).queryByRole('alert')).toBeNull();

		bestaetigungStore.antworten(false);
		await tick();
		expect(screen.getByRole('dialog', { name: 'Benutzer anlegen' })).toBe(dialog);
		expect(within(dialog).getByLabelText('E-Mail Adresse*')).toHaveProperty(
			'value',
			'nele@test.local'
		);

		await fireEvent.submit(/** @type {HTMLFormElement} */ (dialog.querySelector('form')));
		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gespeichert'));
		server();
		bestaetigungStore.antworten(true);
		await waitFor(() =>
			expect(meldungen()).toEqual([['Benutzer erfolgreich angelegt', 'success']])
		);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	// M3, Dialogs: „Errors about the dialog fields should always appear inline where they occur.“
	it('stellt die Meldung zu einer Angabe an ihr Feld und setzt dort den Fokus', async () => {
		const satz = 'Ein Konto mit dieser E-Mail-Adresse gibt es bereits';
		server(antwort({ error: satz, feld: 'email' }, false, 400));
		const screen = await benutzerliste();
		const dialog = await legeAn(screen, KONTO.email);
		const email = within(dialog).getByLabelText('E-Mail Adresse*');

		await waitFor(() => expect(email.getAttribute('aria-invalid')).toBe('true'));
		const hinweis = document.getElementById(String(email.getAttribute('aria-describedby')));
		expect(hinweis?.textContent).toBe(satz);
		await waitFor(() => expect(document.activeElement).toBe(email));
		expect(bestaetigungStore.anfrage).toBeNull();
		expect(screen.getAllByText(satz)).toHaveLength(1);

		await fireEvent.input(email, { target: { value: 'nele@test.local' } });
		expect(screen.queryByText(satz)).toBeNull();
		expect(email.getAttribute('aria-invalid')).toBeNull();
	});

	// Nennt der Server ein Feld, das der Dialog nicht zeigt, stünde der Satz sonst nirgends.
	it('nennt die Meldung zu einem Feld, das der Dialog nicht zeigt, im Dialog „Nicht gespeichert“', async () => {
		const satz = 'Die LDAP-Kennung ist schon vergeben';
		server(antwort({ error: satz, feld: 'ldap_kennung' }, false, 400));
		const screen = await benutzerliste();
		await legeAn(screen);

		await waitFor(() => expect(bestaetigungStore.anfrage?.text).toBe(satz));
	});

	it('filtert die Liste nach dem Suchtext und sagt, wenn nichts passt', async () => {
		const screen = await benutzerliste();
		const suche = screen.getByRole('searchbox', { name: 'Benutzer suchen' });

		await fireEvent.input(suche, { target: { value: 'A-112' } });
		expect(screen.getByText('Kora Muster')).toBeTruthy();

		await fireEvent.input(suche, { target: { value: 'niemand' } });
		expect(screen.queryByText('Kora Muster')).toBeNull();
		expect(screen.getByText('Keine Benutzer gefunden')).toBeTruthy();
	});

	// Material 3: Die Suchleiste ist „a persistent and prominent search field at the top of the
	// screen". Eine wartende Anfrage schob sie 60 px nach unten.
	it('zeigt wartende Zugangsanfragen unter der Suche', async () => {
		const anfrage = {
			...KONTO,
			id: 'u2',
			vorname: 'Theo',
			nachname: 'Tafel',
			email: 'theo@test.local',
			aktiv: false,
			zugang_beantragt_am: '2026-12-05T10:00:00Z'
		};
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen ? antwort([KONTO, anfrage]) : antwort({})
		);
		const screen = await benutzerliste();
		expect(stehtUnterDerSuche(await screen.findByText(/1 Zugangsanfrage/))).toBe(true);
	});

	// Wie überall: Scheitert nur das Neuladen, ist die Liste von vorhin noch brauchbar. Der Grund
	// steht dann im Band unter der Suche, nicht als Kasten an ihrer Stelle.
	it('lässt die Liste stehen, wenn nur das Neuladen scheitert, und nennt den Grund unter der Suche', async () => {
		const screen = await benutzerliste();
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen ? antwort({}, false, 500) : antwort({})
		);
		await fireEvent.click(screen.getByRole('button', { name: /Benutzer anlegen/ }));
		const dialog = screen.getByRole('dialog');
		for (const [feld, wert] of [
			['Vorname*', 'Nele'],
			['Nachname*', 'Neu'],
			['E-Mail Adresse*', 'nele@test.local']
		])
			await fireEvent.input(within(dialog).getByLabelText(feld), { target: { value: wert } });
		await fireEvent.submit(/** @type {HTMLFormElement} */ (dialog.querySelector('form')));

		await waitFor(() =>
			expect(screen.getByRole('alert').textContent).toContain('Der Server meldet einen Fehler.')
		);
		expect(stehtUnterDerSuche(screen.getByRole('alert'))).toBe(true);
		expect(screen.getByText('Kora Muster')).toBeTruthy();
		expect(screen.queryByText('Benutzerkonten nicht geladen')).toBeNull();
	});

	// Darunter stand „Keine Benutzer gefunden": Es gäbe keine Konten, während nur der
	// Abruf scheiterte.
	it('nennt den Grund statt der leeren Liste, wenn die Konten nicht kommen, und lädt neu', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort({}, false, 500));
		const screen = render(Konten);

		await screen.findByText('Benutzerkonten nicht geladen');
		expect(screen.getAllByText('Der Server meldet einen Fehler.')).toHaveLength(1);
		expect(screen.queryByText('Keine Benutzer gefunden')).toBeNull();

		server();
		await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
		await screen.findByRole('table', { name: 'Benutzerkonten' });
		expect(screen.queryByText('Benutzerkonten nicht geladen')).toBeNull();
	});
});

// Wer während des Sendens „Abbrechen“ wählt und vielleicht schon ein anderes Konto öffnet, bekommt
// die Antwort zum gesendeten Konto: Sie schließt kein anderes Formular, setzt keinen Satz an dessen
// Felder und schickt beim zweiten Versuch, was gesendet war. Verloren geht sie nicht.
describe('Benutzerliste: späte Antwort beim Speichern', () => {
	const satz = 'Ein Konto mit dieser E-Mail-Adresse gibt es bereits';

	/** Legt Nele an, bricht ab, solange gesendet wird, und öffnet auf Wunsch Kora. */
	async function sendeUndBrichAb(oeffneKora = false) {
		/** @type {(antwort: any) => void} */
		let beantworte = () => {};
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen
				? antwort([KONTO])
				: new Promise((fertig) => (beantworte = fertig))
		);
		const screen = await benutzerliste();
		const dialog = await legeAn(screen);
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Abbrechen' }));
		if (oeffneKora) {
			await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster bearbeiten' }));
			await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Kora-Neu' } });
		}
		return { screen, beantworte: (/** @type {any} */ a) => beantworte(a) };
	}
	const gesendet = () => vi.mocked(apiFetch).mock.calls.filter(([, optionen]) => optionen?.method);

	it('nennt eine abgelehnte Angabe über der Liste, wenn das Formular schon zu ist', async () => {
		const { screen, beantworte } = await sendeUndBrichAb();
		beantworte(antwort({ error: satz, feld: 'email' }, false, 400));

		expect((await screen.findByRole('alert')).textContent).toContain(`Nele Neu: ${satz}`);
		expect(bestaetigungStore.anfrage).toBeNull();
	});

	it('lässt das andere Formular offen, wenn das erste Konto gespeichert ist', async () => {
		const { screen, beantworte } = await sendeUndBrichAb(true);
		beantworte(antwort({}));

		await waitFor(() =>
			expect(meldungen()).toEqual([['Benutzer erfolgreich angelegt', 'success']])
		);
		const kora = screen.getByRole('dialog', { name: 'Benutzer bearbeiten' });
		expect(within(kora).getByLabelText('Vorname*')).toHaveProperty('value', 'Kora-Neu');
	});

	it('setzt die Ablehnung nicht an das Feld des anderen Kontos, sondern nennt das gesendete', async () => {
		const { screen, beantworte } = await sendeUndBrichAb(true);
		beantworte(antwort({ error: satz, feld: 'email' }, false, 400));

		await waitFor(() => expect(bestaetigungStore.anfrage?.text).toBe(`Nele Neu: ${satz}`));
		expect(screen.getByLabelText('E-Mail Adresse*').getAttribute('aria-invalid')).not.toBe('true');
	});

	it('setzt die Ablehnung nicht an eine Angabe, die sich beim Senden schon geändert hat', async () => {
		/** @type {(antwort: any) => void} */
		let beantworte = () => {};
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen
				? antwort([KONTO])
				: new Promise((fertig) => (beantworte = fertig))
		);
		const screen = await benutzerliste();
		await legeAn(screen, 'vergeben@test.local');
		const email = screen.getByLabelText('E-Mail Adresse*');
		await fireEvent.input(email, { target: { value: 'frei@test.local' } });

		beantworte(antwort({ error: satz, feld: 'email' }, false, 400));

		await waitFor(() => expect(document.activeElement).toBe(email));
		expect(screen.queryByText(satz)).toBeNull();
	});

	it('schickt beim zweiten Versuch das gesendete Konto, nicht das offene', async () => {
		const { beantworte } = await sendeUndBrichAb(true);
		beantworte(antwort({ error: 'Der Server antwortet nicht' }, false, 503));
		await waitFor(() =>
			expect(bestaetigungStore.anfrage?.text).toBe('Nele Neu: Der Server antwortet nicht')
		);

		bestaetigungStore.antworten(true);

		await waitFor(() => expect(gesendet()).toHaveLength(2));
		const [adresse, optionen] = gesendet()[1];
		expect([adresse, optionen?.method]).toEqual(['/api/benutzer', 'POST']);
		expect(JSON.parse(String(optionen?.body))).toMatchObject({ vorname: 'Nele', nachname: 'Neu' });
	});
});

describe('Benutzerliste: Namen für Vorleseprogramme', () => {
	it('nennt den Knopf zum Anlegen ohne Sinnbild', async () => {
		const screen = await benutzerliste();
		expect(screen.getByRole('button', { name: 'Benutzer anlegen' })).toBeTruthy();
	});

	it('gibt jedem der drei Dialoge seine Überschrift als Namen', async () => {
		const screen = await benutzerliste();

		await fireEvent.click(screen.getByRole('button', { name: /Benutzer anlegen/ }));
		const anlegen = screen.getByRole('dialog', { name: 'Benutzer anlegen' });
		await fireEvent.click(within(anlegen).getByRole('button', { name: 'Abbrechen' }));

		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster bearbeiten' }));
		const bearbeiten = screen.getByRole('dialog', { name: 'Benutzer bearbeiten' });
		await fireEvent.click(within(bearbeiten).getByRole('button', { name: 'Abbrechen' }));

		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		expect(screen.getByRole('dialog', { name: 'Benutzer unwiderruflich löschen?' })).toBeTruthy();
	});
});

// Ging die Antwort verloren, hatte der Server schon gewirkt: Die Liste zeigte das gelöschte Konto
// weiter und das angelegte nicht, und der zweite Versuch meldete „Konto nicht gefunden" oder „gibt
// es bereits". In Chromium, Firefox und WebKit.
describe('Benutzerliste: nach einem Fehler neu laden', () => {
	const NEU = { ...KONTO, id: 'u2', vorname: 'Nele', nachname: 'Neu', email: 'nele@test.local' };

	/** Die Liste antwortet mit `listen[n]` beim n-ten Abruf; jeder Auftrag scheitert ohne Antwort. */
	function ohneAntwort(/** @type {any[][]} */ ...listen) {
		const abrufe = { n: 0 };
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) => {
			if (adresse === '/api/benutzer' && !optionen) return antwort(listen[abrufe.n++] ?? []);
			throw new Error('Keine Verbindung zum Server');
		});
		return abrufe;
	}

	it('lädt die Liste nach einem gescheiterten Anlegen neu und nennt den Grund im Dialog „Nicht gespeichert“', async () => {
		const abrufe = ohneAntwort([KONTO], [KONTO, NEU]);
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: /Benutzer anlegen/ }));
		const dialog = screen.getByRole('dialog');
		for (const [feld, wert] of [
			['Vorname*', NEU.vorname],
			['Nachname*', NEU.nachname],
			['E-Mail Adresse*', NEU.email]
		])
			await fireEvent.input(within(dialog).getByLabelText(feld), { target: { value: wert } });
		await fireEvent.submit(/** @type {HTMLFormElement} */ (dialog.querySelector('form')));

		await waitFor(() => expect(abrufe.n).toBe(2));
		expect(await screen.findByText(NEU.email)).toBeTruthy();
		expect(bestaetigungStore.anfrage?.text).toContain('Keine Verbindung zum Server');
		expect(screen.getByRole('dialog', { name: 'Benutzer anlegen' })).toBe(dialog);
	});

	it('lädt die Liste nach einem gescheiterten Löschen neu und nennt den Grund im Dialog „Nicht gelöscht“', async () => {
		const abrufe = ohneAntwort([KONTO], []);
		const screen = await benutzerliste();
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));
		const dialog = screen.getByRole('dialog');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Löschen' }));

		await waitFor(() => expect(abrufe.n).toBe(2));
		await waitFor(() => expect(screen.queryByText(KONTO.email)).toBeNull());
		expect(bestaetigungStore.anfrage?.titel).toBe('Nicht gelöscht');
		expect(bestaetigungStore.anfrage?.text).toContain('Keine Verbindung zum Server');
	});
});

// Die Liste bleibt beim Neuladen stehen, sonst begänne die Seite nach jedem Löschen wieder oben. Wer
// zwei Konten schnell nacheinander löscht, hat dann zwei Abrufe nebeneinander.
describe('Benutzerliste: zwei Abrufe zugleich', () => {
	const zweites = { ...KONTO, id: 'u2', vorname: 'Ole', nachname: 'Ohne' };

	it.each([
		['bringt die ältere Antwort ein gelöschtes Konto nicht zurück', antwort([zweites])],
		['bleibt der Fehler des älteren ungesagt', antwort({}, false, 500)]
	])('%s', async (_name, aeltere) => {
		/** @type {((res: any) => void)[]} */
		const abrufe = [];
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen
				? new Promise((fertig) => abrufe.push(fertig))
				: antwort({ message: 'Gelöscht' })
		);
		const screen = render(Konten);
		await waitFor(() => expect(abrufe).toHaveLength(1));
		abrufe[0](antwort([KONTO, zweites]));
		const tabelle = await screen.findByRole('table');

		for (const [i, name] of ['Kora Muster', 'Ole Ohne'].entries()) {
			await fireEvent.click(await screen.findByRole('button', { name: `${name} löschen` }));
			await fireEvent.click(
				within(screen.getByRole('dialog')).getByRole('button', { name: 'Löschen' })
			);
			await waitFor(() => expect(abrufe).toHaveLength(i + 2));
			expect(screen.getByRole('table')).toBe(tabelle);
		}
		abrufe[2](antwort([]));
		expect(await screen.findByText('Keine Benutzer gefunden')).toBeTruthy();
		abrufe[1](aeltere);
		await new Promise((r) => setTimeout(r));
		expect(screen.queryByText('Ole Ohne')).toBeNull();
		expect(screen.queryByText('Der Server meldet einen Fehler.')).toBeNull();
	});

	it('sagt nicht „Keine Benutzer gefunden“, solange der jüngere noch lädt', async () => {
		/** @type {((res: any) => void)[]} */
		const abrufe = [];
		vi.mocked(apiFetch).mockImplementation(async (adresse, optionen) =>
			adresse === '/api/benutzer' && !optionen
				? new Promise((fertig) => abrufe.push(fertig))
				: antwort({ id: 'u2' })
		);
		const screen = render(Konten);
		await legeAn(screen);
		await waitFor(() => expect(abrufe).toHaveLength(2));
		abrufe[0](antwort([]));
		await new Promise((r) => setTimeout(r));
		expect(screen.queryByText('Keine Benutzer gefunden')).toBeNull();
		abrufe[1](antwort([zweites]));
		expect(await screen.findByText('Ole Ohne')).toBeTruthy();
	});
});

// Vor der Antwort weiß niemand, ob es Benutzer gibt.
describe('Benutzerliste: solange sie lädt', () => {
	it('steht auch im ersten Bild nicht „Keine Benutzer gefunden“ da', () => {
		vi.mocked(apiFetch).mockImplementation(() => new Promise(() => {}));
		const beobachter = new MutationObserver(() => {});
		beobachter.observe(document.body, { childList: true, subtree: true });
		const screen = render(Konten);
		const wiederWeg = beobachter.takeRecords().flatMap((r) => [...r.removedNodes]);
		beobachter.disconnect();
		const gesehen = [screen.container, ...wiederWeg].map((n) => n.textContent ?? '');
		expect(gesehen.filter((text) => text.includes('Keine Benutzer gefunden'))).toEqual([]);
	});
});
