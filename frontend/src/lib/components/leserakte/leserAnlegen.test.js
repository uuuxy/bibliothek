import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehlerMitDaten.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn(), patch: vi.fn() },
	apiFetch: vi.fn()
}));

import { apiClient, apiFetch } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import { snackbars } from '../../stores/snackbars.svelte.js';
import LeserBearbeiten from './LeserBearbeiten.svelte';

// „Leser anlegen“ ist die Seite „Stammdaten bearbeiten“ ohne Leser. An der Art hängt, WAS
// hinausgeht: Ginge bei einer Lehrkraft eine Klasse oder ein Geburtsdatum mit, stünde sie in den
// Klassenlisten und im LUSD-Abgleich, und ein Import, der sie nicht kennt, machte sie zur
// Abgängerin (Migration 123).

/** Eine Ablehnung des Servers, wie apierrors sie schreibt. @param {number} status @param {object} rumpf */
const ablehnung = (status, rumpf) =>
	/** @type {any} */ ({ ok: false, status, text: async () => JSON.stringify(rumpf) });

/** Der Satz unter einem Feld. @param {HTMLElement} feld */
const satzAm = (feld) =>
	document.getElementById(String(feld.getAttribute('aria-describedby')))?.textContent;

/** Was zuletzt hinausging. @returns {any} */
const gesendet = () => vi.mocked(apiClient.post).mock.calls.at(-1)?.[1];

/** @param {string[] | Response} [klassen] die Antwort auf GET /api/klassen */
function seite(klassen = ['07A']) {
	vi.mocked(apiFetch).mockResolvedValue(
		klassen instanceof Response ? klassen : Response.json(klassen)
	);
	const onSave = vi.fn();
	const onClose = vi.fn();
	const screen = render(LeserBearbeiten, { leser: null, onSave, onClose });
	/** @param {string} etikett @param {string} wert */
	const tippe = (etikett, wert) =>
		fireEvent.input(screen.getByLabelText(etikett), { target: { value: wert } });
	/** @param {string} wort */
	const waehleArt = async (wort) => {
		await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
		await fireEvent.click(screen.getByRole('option', { name: wort }));
	};
	const speichere = () => fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
	return { screen, onSave, onClose, tippe, waehleArt, speichere };
}

/** Ein Kollege mit Namen und, wo ein Zugang dazugehört, Schul-E-Mail, bis „Speichern“. */
async function kollegeAnlegen(art = 'Lehrkraft', vorname = 'Katrin', nachname = 'Wendland') {
	const s = seite();
	await s.waehleArt(art);
	await s.tippe('Vorname*', vorname);
	await s.tippe('Nachname*', nachname);
	if (art === 'Lehrkraft' || art === 'LiV')
		await s.tippe('Schul-E-Mail*', `${vorname}.${nachname}@schule.invalid`.toLowerCase());
	await s.speichere();
	return s;
}

beforeEach(() => {
	vi.mocked(apiClient.post).mockResolvedValue(
		/** @type {any} */ ({ ok: true, json: async () => ({ status: 'success', id: 'neu-1' }) })
	);
});

afterEach(() => {
	for (const toast of [...snackbars.toasts]) snackbars.removeToast(toast.id);
	bestaetigungStore.antworten(null);
	vi.clearAllMocks();
});

describe('Leser anlegen: die Seite', () => {
	it('heißt nach der gewählten Art, ohne Namenszeile, und jede Art ist wählbar', async () => {
		const { screen, waehleArt } = seite();
		expect(screen.getByRole('heading', { name: 'Schüler anlegen' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
		const gesperrt = screen
			.getAllByRole('option')
			.filter((o) => o.getAttribute('aria-disabled') === 'true');
		expect(gesperrt, 'beim Anlegen ist noch nichts entschieden').toEqual([]);
		await fireEvent.click(screen.getByRole('option', { name: 'Lehrkraft' }));
		expect(screen.getByRole('heading', { name: 'Lehrkraft anlegen' })).toBeTruthy();
		await waehleArt('Schüler');
		expect(screen.container.textContent).not.toContain('bleibt Schüler');
	});

	// Das Abgangsjahr rechnet der Server aus der Klasse (repository.AbgaengerJahr), die LUSD-ID wird
	// nachgetragen; die Ausweisnummer vergibt er, wenn sie leer bleibt.
	it('sperrt Abgangsjahr und LUSD-ID und sagt an der Ausweisnummer, dass sie leer bleiben darf', () => {
		const { screen } = seite();
		const jahr = /** @type {HTMLInputElement} */ (screen.getByLabelText('Abgangsjahr'));
		const lusd = /** @type {HTMLInputElement} */ (screen.getByLabelText('LUSD-ID'));
		const ausweis = screen.getByLabelText('Ausweisnummer');
		expect([jahr.disabled, lusd.disabled]).toEqual([true, true]);
		expect(satzAm(jahr)).toBe('Ergibt sich aus der Klasse');
		expect(satzAm(lusd)).toBe('Nach dem Anlegen nachtragbar');
		expect(ausweis.getAttribute('aria-required')).toBeNull();
		expect(satzAm(ausweis)).toBe('Wird automatisch vergeben, wenn leer');
	});

	it('übergibt nach dem Anlegen die Kennung des neuen Lesers und meldet ihn', async () => {
		const { onSave } = await kollegeAnlegen();
		await waitFor(() => expect(onSave).toHaveBeenCalledWith('neu-1', true));
		expect(snackbars.toasts.map((t) => t.message)).toEqual(['Katrin Wendland ist angelegt']);
	});
});

describe('Leser anlegen: was hinausgeht', () => {
	it('schickt für eine Lehrkraft die Art und die Schul-E-Mail, aber keine Klasse', async () => {
		await kollegeAnlegen();
		expect(vi.mocked(apiClient.post).mock.calls[0][0]).toBe('/api/schueler');
		const koerper = gesendet();
		expect(koerper.art).toBe('lehrkraft');
		expect(koerper.email).toBe('katrin.wendland@schule.invalid');
		expect('klasse' in koerper, 'mit einer Klasse stünde sie in den Klassenlisten').toBe(false);
		expect(koerper.geburtsdatum).toBe('');
	});

	it('nennt die LiV als eigene Art', async () => {
		await kollegeAnlegen('LiV');
		expect(gesendet().art).toBe('liv');
	});

	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den
	// Bindestrich als ß (FACHKONZEPT §1): Gespeichert wird, was die Theke beim Scan nachschlägt.
	it('schickt eine gescannte Ausweisnummer so, wie die Theke sie liest', async () => {
		const s = seite();
		await s.waehleArt('Praktikum');
		await s.tippe('Vorname*', 'Paul');
		await s.tippe('Nachname*', 'Praktikant');
		await s.tippe('Ausweisnummer', 'Aß10007');
		await s.speichere();
		expect(gesendet().barcode_id).toBe('A-10007');
	});

	// Ohne Geburtsdatum erkennt der LUSD-Import den Schüler nicht wieder und legt ihn doppelt an.
	// M3, Text fields: Alle Fehler stehen auf einmal da.
	it('verlangt vom Schüler Klasse und Geburtsdatum und schickt dann Anschrift und Elternkontakt mit', async () => {
		const s = seite();
		await s.tippe('Vorname*', 'Lena');
		await s.tippe('Nachname*', 'Hoffmann');
		await s.speichere();
		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();
		const text = () => s.screen.container.textContent ?? '';
		expect(text()).toContain('Bitte eine Klasse wählen');
		expect(text()).toContain('Geburtsdatum fehlt');

		await fireEvent.click(s.screen.getByRole('combobox', { name: 'Klasse' }));
		await fireEvent.click(s.screen.getByRole('option', { name: '07A' }));
		await s.tippe('Geburtsdatum*', '2012-05-06');
		await s.tippe('Straße', 'Musterweg');
		await s.tippe('Eltern E-Mail', 'eltern@schule.invalid');
		await s.speichere();

		const koerper = gesendet();
		expect(koerper).toMatchObject({
			art: 'schueler',
			klasse: '07A',
			geburtsdatum: '2012-05-06',
			strasse: 'Musterweg',
			eltern_email: 'eltern@schule.invalid'
		});
		// Leere Kontaktfelder gehen nicht mit; LUSD-ID und Abgangsjahr folgen nach dem Anlegen.
		for (const feld of ['plz', 'ort', 'telefon', 'lusd_id', 'abgaenger_jahr', 'email'])
			expect(feld in koerper, feld).toBe(false);
	});

	// Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal“; eine vorher getippte
	// Adresse geht nicht mit, der Server wiese sie ab.
	it('schickt beim Fachbereich auch eine vorher getippte Schul-E-Mail nicht mit', async () => {
		const s = seite();
		await s.waehleArt('Lehrkraft');
		await s.tippe('Schul-E-Mail*', 'erdkunde@schule.invalid');
		await s.waehleArt('Fachbereich');
		expect(s.screen.queryByLabelText(/Schul-E-Mail/)).toBeNull();
		await s.tippe('Vorname*', 'Fachbereich');
		await s.tippe('Nachname*', 'Erdkunde');
		await s.speichere();
		expect(gesendet()).toMatchObject({ art: 'fachbereich', email: '' });
	});
});

describe('Leser anlegen: was fehlt und was der Server ablehnt', () => {
	it('lässt eine Lehrkraft ohne Schul-E-Mail nicht los', async () => {
		const s = seite();
		await s.waehleArt('Lehrkraft');
		await s.tippe('Vorname*', 'Ohne');
		await s.tippe('Nachname*', 'Mail');
		await s.speichere();
		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();
		expect(satzAm(s.screen.getByLabelText('Schul-E-Mail*'))).toContain('E-Mail-Adresse fehlt');
	});

	// M3, Text fields: „replace supporting text with error text“; der Fokus geht zum Feld.
	it('lässt niemanden ohne Nachnamen los und setzt den Fokus dorthin', async () => {
		const { screen } = await kollegeAnlegen('Praktikum', 'Katrin', '');
		const nachname = screen.getByLabelText('Nachname*');
		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();
		expect(nachname.getAttribute('aria-invalid')).toBe('true');
		expect(satzAm(nachname)).toBe('Bitte einen Nachnamen eintragen');
		expect(screen.getByLabelText('Vorname*').getAttribute('aria-invalid')).toBeNull();
		await waitFor(() => expect(document.activeElement).toBe(nachname));
	});

	it('stellt eine Ablehnung des Servers an ihr Feld, bis sich die Angabe ändert', async () => {
		const satz = 'Die Ausweisnummer L-7 trägt bereits eine andere Person';
		vi.mocked(apiClient.post).mockResolvedValue(
			ablehnung(409, { error: satz, feld: 'barcode_id' })
		);
		const s = seite();
		await s.waehleArt('Praktikum');
		await s.tippe('Vorname*', 'Paul');
		await s.tippe('Nachname*', 'Praktikant');
		const ausweis = s.screen.getByLabelText('Ausweisnummer');
		await s.tippe('Ausweisnummer', 'L-7');
		await s.speichere();

		await waitFor(() => expect(ausweis.getAttribute('aria-invalid')).toBe('true'));
		expect(satzAm(ausweis)).toBe(satz);
		await waitFor(() => expect(document.activeElement).toBe(ausweis));
		expect(bestaetigungStore.anfrage).toBeNull();

		await s.tippe('Ausweisnummer', 'L-8');
		expect(ausweis.getAttribute('aria-invalid')).toBeNull();
		expect(satzAm(ausweis)).toBe('Wird automatisch vergeben, wenn leer');
	});

	// Ein Feld, das fehlt, geht nicht mit, also gilt dort auch keine Ablehnung; mit der Art kommt
	// sie zurück.
	it('nimmt die Schul-E-Mail samt Ablehnung weg, solange die Art keinen Zugang bekommt', async () => {
		const satz = 'Unter kai@schule.invalid steht bereits ein Zugang';
		vi.mocked(apiClient.post).mockResolvedValue(ablehnung(409, { error: satz, feld: 'email' }));
		const s = await kollegeAnlegen('Lehrkraft', 'Kai', 'Muster');
		await waitFor(() => expect(satzAm(s.screen.getByLabelText('Schul-E-Mail*'))).toBe(satz));

		await s.waehleArt('Praktikum');
		expect(s.screen.queryByLabelText(/Schul-E-Mail/)).toBeNull();

		await s.waehleArt('Lehrkraft');
		expect(satzAm(s.screen.getByLabelText('Schul-E-Mail*'))).toBe(satz);
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“ Ein Doppeleintrag betrifft
	// mehrere Felder, keins allein; ein Satz an einem Feld ohne Fehleranzeige ebenso.
	it.each([
		['Doppeleintrag', { error: 'Achtung: Ein Schüler mit diesem Namen existiert bereits.' }],
		['Feld ohne Anzeige', { error: 'Unbekannte Art', feld: 'art' }]
	])(
		'nennt einen %s im Dialog „Nicht angelegt“ und sendet auf Wunsch noch einmal',
		async (_, rumpf) => {
			vi.mocked(apiClient.post).mockResolvedValueOnce(ablehnung(409, rumpf));
			const { screen, onSave } = await kollegeAnlegen();

			await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht angelegt'));
			expect(bestaetigungStore.anfrage?.text).toBe(rumpf.error);
			expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
			expect(screen.getByLabelText('Nachname*')).toHaveProperty('value', 'Wendland');

			bestaetigungStore.antworten(true);
			await waitFor(() => expect(onSave).toHaveBeenCalledWith('neu-1', true));
			expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(2);
		}
	);

	// Ließen sich die Klassen nicht laden, ist der Grund ein anderer als „noch kein Abgleich“.
	it('sagt, dass die Klassen nicht geladen sind, statt auf den LUSD-Abgleich zu warten', async () => {
		const { screen } = seite(
			Response.json({ error: 'Datenbank nicht erreichbar' }, { status: 503 })
		);
		const text = () => screen.container.textContent ?? '';
		await waitFor(() =>
			expect(text()).toContain(
				'Die Klassen ließen sich nicht laden: Datenbank nicht erreichbar. Bitte neu öffnen.'
			)
		);
		expect(text()).toContain('Klassen nicht geladen');
		expect(text()).not.toContain('LUSD-Abgleich');
	});

	it('verweist auf den LUSD-Abgleich, wenn die Schule noch keine Klassen hat', async () => {
		const { screen } = seite([]);
		const text = () => screen.container.textContent ?? '';
		await waitFor(() => expect(text()).toContain('Die Klassen kommen mit dem LUSD-Abgleich'));
		expect(text()).toContain('Keine Klassen');
	});
});

// Die LDAP-Kennung macht das Konto zu einem LDAP-Konto: Die Person meldet sich gleich mit ihrem
// Kürzel an, ohne den zweiten Schritt in Benutzer & Rechte (ARCHITEKTUR A30).
describe('Leser anlegen: die LDAP-Kennung', () => {
	it('geht bei einer Lehrkraft mit, leer gar nicht', async () => {
		const s = seite();
		await s.waehleArt('Lehrkraft');
		await s.tippe('Vorname*', 'Katrin');
		await s.tippe('Nachname*', 'Wendland');
		await s.tippe('Schul-E-Mail*', 'katrin.wendland@schule.invalid');
		const kennung = s.screen.getByLabelText('LDAP-Kennung');
		expect(kennung.hasAttribute('disabled')).toBe(false);
		expect(satzAm(kennung)).toBe('Der Name, mit dem sich die Person anmeldet, etwa ihr Kürzel');
		await s.speichere();
		await waitFor(() => expect(apiClient.post).toHaveBeenCalledTimes(1));
		expect('ldap_kennung' in gesendet()).toBe(false);

		await s.tippe('LDAP-Kennung', 'WeK');
		await s.speichere();
		await waitFor(() => expect(apiClient.post).toHaveBeenCalledTimes(2));
		expect(gesendet().ldap_kennung).toBe('WeK');
	});

	// U-plus bekommt einen Zugang, meldet sich aber mit der Schul-E-Mail am Mailserver an.
	it('fehlt bei Schüler, Praktikum und U-plus und geht dort nicht mit', async () => {
		const s = seite();
		expect(s.screen.queryByLabelText('LDAP-Kennung')).toBeNull();
		expect(s.screen.queryByLabelText(/Schul-E-Mail/)).toBeNull();

		await s.waehleArt('Lehrkraft');
		await s.tippe('LDAP-Kennung', 'WeK');
		await s.waehleArt('Praktikum');
		expect(s.screen.queryByLabelText('LDAP-Kennung')).toBeNull();
		await s.waehleArt('U-plus');
		expect(s.screen.queryByLabelText('LDAP-Kennung')).toBeNull();
		await s.tippe('Vorname*', 'Uwe');
		await s.tippe('Nachname*', 'Umfeld');
		await s.tippe('Schul-E-Mail*', 'uwe.umfeld@schule.invalid');
		await s.speichere();
		await waitFor(() => expect(apiClient.post).toHaveBeenCalledTimes(1));
		expect(gesendet()).toMatchObject({ art: 'uplus', email: 'uwe.umfeld@schule.invalid' });
		expect('ldap_kennung' in gesendet()).toBe(false);
	});

	it('stellt die Ablehnung des Servers an das Feld', async () => {
		const satz = 'Diese LDAP-Kennung gehört schon zu einem anderen Konto';
		vi.mocked(apiClient.post).mockResolvedValue(
			ablehnung(400, { error: satz, feld: 'ldap_kennung' })
		);
		const s = seite();
		await s.waehleArt('Lehrkraft');
		await s.tippe('Vorname*', 'Katrin');
		await s.tippe('Nachname*', 'Wendland');
		await s.tippe('Schul-E-Mail*', 'katrin.wendland@schule.invalid');
		await s.tippe('LDAP-Kennung', 'WeK');
		await s.speichere();
		const kennung = s.screen.getByLabelText('LDAP-Kennung');
		await waitFor(() => expect(kennung.getAttribute('aria-invalid')).toBe('true'));
		expect(satzAm(kennung)).toBe(satz);
		expect(bestaetigungStore.anfrage).toBeNull();
	});
});
