import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';

// importOriginal: Die Ablehnung des Servers liest das echte leseApiFehlerMitDaten.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiClient: { post: vi.fn() },
	apiFetch: vi.fn()
}));

import { apiClient } from '../../apiFetch.js';
import { bestaetigungStore } from '../../stores/bestaetigung.svelte.js';
import LeserAnlegenDialog from './LeserAnlegenDialog.svelte';

// „Neuen Leser anlegen" fragt zuerst nach der Art, und an ihr hängt, WAS hinausgeht.
//
// Ginge bei einer Lehrkraft eine Klasse oder ein Geburtsdatum mit, stünde sie in den
// Klassenlisten und im LUSD-Abgleich — ein Import, der sie nicht kennt, machte sie zur
// Abgängerin und anonymisierte nach der Karenz ihren Namen (Migration 123).
/**
 * Wählt die Art in der Auswahlliste „Art des Lesers" (seit dem 30.09.2026 eine Liste mit
 * sieben Arten statt drei Knöpfen).
 * @param {any} screen
 * @param {string} wort
 */
async function waehleArt(screen, wort) {
	await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
	await fireEvent.click(screen.getByRole('option', { name: wort }));
}

/** Eine Ablehnung des Servers, wie apierrors sie schreibt. @param {number} status @param {object} rumpf */
const ablehnung = (status, rumpf) =>
	/** @type {any} */ ({ ok: false, status, text: async () => JSON.stringify(rumpf) });

/** Der Satz unter einem Feld. @param {HTMLElement} feld */
const satzAm = (feld) =>
	document.getElementById(String(feld.getAttribute('aria-describedby')))?.textContent;

describe('Neuen Leser anlegen', () => {
	beforeEach(() => {
		bestaetigungStore.antworten(null);
		vi.mocked(apiClient.post).mockReset();
		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ status: 'success' }) })
		);
	});

	/** @param {string} art */
	async function anlegen(art, vorname = 'Katrin', nachname = 'Wendland') {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: ['07A'],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		if (art !== 'schueler') {
			await waehleArt(screen, art === 'liv' ? 'LiV' : 'Lehrkraft');
		}
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: vorname } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: nachname } });
		// Die Schul-E-Mail ist seit dem 16.09.2026 Pflicht — ohne sie kommt das Formular
		// nicht bis zum Server, und der Test prüfte nur noch seine eigene Vorprüfung.
		if (art !== 'schueler') {
			await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
				target: { value: `${vorname}.${nachname}@schule.invalid`.toLowerCase() }
			});
		}
		await fireEvent.click(screen.getByText('Speichern'));
		return screen;
	}

	it('schickt für eine Lehrkraft die Art — und weder Klasse noch Geburtsdatum', async () => {
		await anlegen('lehrkraft');

		expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(1);
		const [pfad, koerper] = vi.mocked(apiClient.post).mock.calls[0];
		expect(pfad).toBe('/api/schueler');
		expect(/** @type {any} */ (koerper).art).toBe('lehrkraft');
		expect(
			/** @type {any} */ (koerper).klasse,
			'mit einer Klasse stünde die Lehrkraft in den Klassenlisten und im LUSD-Abgleich'
		).toBe('');
		expect(/** @type {any} */ (koerper).geburtsdatum).toBeNull();
	});

	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den
	// Bindestrich als ß (FACHKONZEPT §1): Gespeichert wird, was die Theke beim Scan nachschlägt.
	it('schickt eine gescannte Ausweisnummer so, wie die Theke sie liest', async () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: ['07A'],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Lehrkraft');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Katrin' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Wendland' } });
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
			target: { value: 'katrin.wendland@schule.invalid' }
		});
		await fireEvent.input(screen.getByLabelText('Ausweisnummer'), {
			target: { value: 'Aß10007' }
		});
		await fireEvent.click(screen.getByText('Speichern'));

		const [, koerper] = vi.mocked(apiClient.post).mock.calls[0];
		expect(/** @type {any} */ (koerper).barcode_id).toBe('A-10007');
	});

	it('nennt die LiV als eigene Art', async () => {
		await anlegen('liv');
		expect(/** @type {any} */ (vi.mocked(apiClient.post).mock.calls[0][1]).art).toBe('liv');
	});

	it('schickt die Schul-E-Mail einer Lehrkraft mit', async () => {
		await anlegen('lehrkraft');
		const koerper = /** @type {any} */ (vi.mocked(apiClient.post).mock.calls[0][1]);
		expect(koerper.email).toBe('katrin.wendland@schule.invalid');
	});

	// Die Gegenrichtung — dass beim Schüler KEINE Adresse mitgeht — steht bewusst nicht
	// hier, sondern im Server-Test (internal/api/leser/leser_kollegium_konto_pg_test.go). Hier wäre sie
	// teuer zu bekommen: Ein Schüler braucht zusätzlich Klasse und Geburtsdatum, sonst
	// kommt das Formular gar nicht erst los. Und sie ist dort auch besser aufgehoben — der
	// Server weist eine Adresse an einem Schüler ausdrücklich ab, das Formular schickt sie
	// nur nicht mit.

	// Ohne Geburtsdatum erkennt der LUSD-Import den Schüler nicht wieder und legt ihn doppelt an.
	it('verlangt bei einem Schüler das Geburtsdatum und schickt es dann mit', async () => {
		const screen = await anlegen('schueler');
		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();

		// M3, Dialogs: „Show all errors on the page at once so people can fix everything before
		// trying again.“
		expect(screen.container.textContent ?? '').toContain('Bitte eine Klasse wählen');
		expect(screen.container.textContent ?? '').toContain('Geburtsdatum fehlt');

		await fireEvent.click(screen.getByRole('combobox', { name: 'Klasse' }));
		await fireEvent.click(screen.getByRole('option', { name: '07A' }));
		expect(screen.container.textContent ?? '').not.toContain('Bitte eine Klasse wählen');
		await fireEvent.click(screen.getByText('Speichern'));
		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();
		expect(screen.container.textContent ?? '').toContain('Geburtsdatum fehlt');

		await fireEvent.input(screen.getByLabelText('Geburtsdatum*'), {
			target: { value: '2012-05-06' }
		});
		await fireEvent.click(screen.getByText('Speichern'));
		expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(1);
		expect(/** @type {any} */ (vi.mocked(apiClient.post).mock.calls[0][1]).geburtsdatum).toBe(
			'2012-05-06'
		);
	});

	/** Eine Lehrkraft bis „Speichern“, mit eigenen Rückrufen. @param {Promise<any>} [antwort] */
	async function lehrkraftSpeichern(antwort) {
		if (antwort) vi.mocked(apiClient.post).mockReturnValueOnce(antwort);
		const onclose = vi.fn();
		const onsuccess = vi.fn();
		const screen = render(LeserAnlegenDialog, { open: true, klassen: [], onclose, onsuccess });
		await waehleArt(screen, 'Lehrkraft');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Anna' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Beispiel' } });
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
			target: { value: 'anna.beispiel@schule.invalid' }
		});
		await fireEvent.click(screen.getByText('Speichern'));
		return { screen, onclose, onsuccess };
	}

	it('schließt nach dem Anlegen und lädt die Liste neu', async () => {
		const { onclose, onsuccess } = await lehrkraftSpeichern();
		await waitFor(() => expect(onsuccess).toHaveBeenCalledTimes(1));
		expect(onclose).toHaveBeenCalledTimes(1);
	});

	// Nach „Abbrechen“ steht der Dialog vielleicht schon für den nächsten Leser offen: Die späte
	// Antwort zum ersten lädt die Liste neu, schließt ihn aber nicht.
	it('schließt nach einer späten Antwort nicht den wieder geöffneten Dialog', async () => {
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		const { screen, onclose, onsuccess } = await lehrkraftSpeichern(
			new Promise((r) => (antworte = r))
		);
		await screen.rerender({ open: false });
		await screen.rerender({ open: true });
		antworte({ ok: true, json: async () => ({ status: 'success' }) });
		await waitFor(() => expect(onsuccess).toHaveBeenCalledTimes(1));
		expect(onclose).not.toHaveBeenCalled();
	});

	it('lässt eine Lehrkraft ohne Schul-E-Mail gar nicht erst los', async () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Lehrkraft');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Ohne' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Mail' } });
		await fireEvent.click(screen.getByText('Speichern'));

		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();
		expect(screen.container.textContent ?? '').toContain('Schul-E-Mail-Adresse fehlt');
	});

	// M3, Text fields: „replace supporting text with error text“. Der Satz steht am leeren Feld,
	// und der Fokus geht dorthin.
	it('lässt niemanden ohne Nachnamen los, auch wenn der Vorname dasteht', async () => {
		const screen = await anlegen('lehrkraft', 'Katrin', '');
		const nachname = screen.getByLabelText('Nachname*');

		expect(vi.mocked(apiClient.post)).not.toHaveBeenCalled();
		expect(nachname.getAttribute('aria-invalid')).toBe('true');
		expect(satzAm(nachname)).toBe('Bitte einen Nachnamen eintragen');
		expect(screen.getByLabelText('Vorname*').getAttribute('aria-invalid')).toBeNull();
		await waitFor(() => expect(document.activeElement).toBe(nachname));
	});

	// M3, Dialogs: „Errors about the dialog fields should always appear inline where they occur.“
	it('stellt eine Ablehnung des Servers an ihr Feld, bis sich die Angabe ändert', async () => {
		const satz = 'Die Ausweisnummer L-7 trägt bereits eine andere Person';
		vi.mocked(apiClient.post).mockResolvedValue(
			ablehnung(409, { error: satz, feld: 'barcode_id' })
		);
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Lehrkraft');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Katrin' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Wendland' } });
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
			target: { value: 'katrin.wendland@schule.invalid' }
		});
		const ausweis = screen.getByLabelText('Ausweisnummer');
		await fireEvent.input(ausweis, { target: { value: 'L-7' } });
		await fireEvent.click(screen.getByText('Speichern'));

		await waitFor(() => expect(ausweis.getAttribute('aria-invalid')).toBe('true'));
		expect(satzAm(ausweis)).toBe(satz);
		await waitFor(() => expect(document.activeElement).toBe(ausweis));
		expect(bestaetigungStore.anfrage).toBeNull();

		await fireEvent.input(ausweis, { target: { value: 'L-8' } });
		expect(screen.queryByText(satz)).toBeNull();
		expect(ausweis.getAttribute('aria-invalid')).toBeNull();
	});

	// M3, Dialogs: „General errors such as network issues preventing saving or submitting should
	// appear in a basic dialog when the confirming action fails.“ Ein Doppeleintrag betrifft
	// mehrere Felder, keins allein.
	it('nennt einen Doppeleintrag im Dialog „Nicht angelegt“ und sendet auf Wunsch noch einmal', async () => {
		const satz = 'Achtung: Unter diesem Namen steht bereits ein Leser in der Leserdatei.';
		vi.mocked(apiClient.post).mockResolvedValue(ablehnung(409, { error: satz }));
		const screen = await anlegen('lehrkraft');

		await waitFor(() => expect(bestaetigungStore.anfrage?.titel).toBe('Nicht angelegt'));
		expect(bestaetigungStore.anfrage?.text).toBe(satz);
		expect(bestaetigungStore.anfrage?.aktion).toBe('Erneut versuchen');
		expect(screen.queryByRole('alert')).toBeNull();
		expect(screen.getByLabelText('Nachname*')).toHaveProperty('value', 'Wendland');

		vi.mocked(apiClient.post).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ status: 'success' }) })
		);
		bestaetigungStore.antworten(true);
		await waitFor(() => expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(2));
	});

	// UMGEKEHRT seit dem 16.09.2026 : Aus der Schul-E-Mail entsteht der Zugang gleich
	// mit. Vorher stand hier ausdrücklich „kein Zugang zum Programm" — das war richtig,
	// solange die Adresse fehlte, und führte genau zu dem Doppeleintrag, den die Pflicht
	// jetzt abschafft. Was der Dialog NICHT vergibt, ist eine Rolle.
	it('sagt einer Lehrkraft, dass hier ihr Zugang entsteht — aber keine Rolle', async () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Lehrkraft');
		const text = screen.container.textContent ?? '';
		expect(text).toContain('Zugang zu „Mein Portal');
		expect(text, 'eine Rolle vergibt der Administrator eigens').toContain('Rolle');
	});

	// Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal" (30.09.2026). Bis dahin
	// ließ sich ein Praktikant ohne Schuladresse gar nicht anlegen: Die Adresse war für jeden
	// Kollegen Pflicht.
	it('legt ein Praktikum ohne Schul-E-Mail an und schickt keine mit', async () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Praktikum');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Paul' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Praktikant' } });
		expect(
			/** @type {HTMLInputElement} */ (screen.getByLabelText('Schul-E-Mail')).disabled,
			'die Adresse ist beim Praktikum verschlossen'
		).toBe(true);
		expect(screen.container.textContent ?? '').toContain('keinen Zugang zu „Mein Portal“');
		await fireEvent.click(screen.getByText('Speichern'));

		expect(vi.mocked(apiClient.post)).toHaveBeenCalledTimes(1);
		const koerper = /** @type {any} */ (vi.mocked(apiClient.post).mock.calls[0][1]);
		expect(koerper.art).toBe('praktikum');
		expect(koerper.email).toBe('');
	});

	// Eine vorher getippte Adresse geht nicht mit, wenn die Art danach auf Fachbereich wechselt:
	// Der Server wiese sie ab.
	it('schickt beim Fachbereich auch eine vorher getippte Adresse nicht mit', async () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Lehrkraft');
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
			target: { value: 'erdkunde@schule.invalid' }
		});
		await waehleArt(screen, 'Fachbereich');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Fachbereich' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Erdkunde' } });
		await fireEvent.click(screen.getByText('Speichern'));

		const koerper = /** @type {any} */ (vi.mocked(apiClient.post).mock.calls[0][1]);
		expect(koerper.art).toBe('fachbereich');
		expect(koerper.email).toBe('');
	});

	// Eine Ablehnung des Servers steht an ihrem Feld (FACHKONZEPT 12.3). Ein gesperrtes Feld
	// geht nicht mit, also gilt dort auch keine Ablehnung.
	it('nimmt die Ablehnung der Schul-E-Mail vom Feld, solange die Art keinen Zugang bekommt', async () => {
		const satz = 'Unter kai@schule.invalid steht bereits ein Zugang';
		vi.mocked(apiClient.post).mockResolvedValue(ablehnung(409, { error: satz, feld: 'email' }));
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		await waehleArt(screen, 'Lehrkraft');
		await fireEvent.input(screen.getByLabelText('Vorname*'), { target: { value: 'Kai' } });
		await fireEvent.input(screen.getByLabelText('Nachname*'), { target: { value: 'Muster' } });
		await fireEvent.input(screen.getByLabelText('Schul-E-Mail*'), {
			target: { value: 'kai@schule.invalid' }
		});
		await fireEvent.click(screen.getByText('Speichern'));
		await waitFor(() => expect(satzAm(screen.getByLabelText('Schul-E-Mail*'))).toBe(satz));

		await waehleArt(screen, 'Praktikum');
		const gesperrt = screen.getByLabelText('Schul-E-Mail');
		expect(gesperrt.getAttribute('aria-invalid')).toBeNull();
		expect(satzAm(gesperrt)).toContain('bekommen keinen Zugang');

		await waehleArt(screen, 'Lehrkraft');
		expect(satzAm(screen.getByLabelText('Schul-E-Mail*'))).toBe(satz);
	});

	it('verlangt vom Schüler weiterhin Klasse und Geburtsdatum', async () => {
		const screen = await anlegen('schueler', 'Lena', 'Hoffmann');

		expect(
			vi.mocked(apiClient.post),
			'ein Schüler ohne Klasse darf gar nicht erst abgeschickt werden'
		).not.toHaveBeenCalled();
		expect(screen.container.textContent ?? '').toContain('Klasse');
	});

	// Seit dem 30.09.2026 wird die Klasse nur gewählt. Ließen sich die Klassen nicht laden,
	// ist die Eingabe gesperrt — und der Dialog sagte dann „Die Klassen kommen mit dem
	// LUSD-Abgleich", ein falscher Grund, der zum Warten auf einen Abgleich schickt.
	it('sagt, dass die Klassen nicht geladen sind, statt auf den LUSD-Abgleich zu warten', () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			klassenFehler: 'Datenbank nicht erreichbar',
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		const text = screen.baseElement.textContent ?? '';

		expect(text).toMatch(
			/Die Klassen ließen sich nicht laden: Datenbank nicht erreichbar\. Bitte neu öffnen\./
		);
		expect(text).toMatch(/Klassen nicht geladen/);
		expect(text).not.toMatch(/LUSD-Abgleich/);
		expect(text).not.toMatch(/Keine Klassen/);
	});

	it('verweist auf den LUSD-Abgleich, wenn die Schule noch keine Klassen hat', () => {
		const screen = render(LeserAnlegenDialog, {
			open: true,
			klassen: [],
			onclose: vi.fn(),
			onsuccess: vi.fn()
		});
		const text = screen.baseElement.textContent ?? '';

		expect(text).toMatch(/Die Klassen kommen mit dem LUSD-Abgleich/);
		expect(text).toMatch(/Keine Klassen/);
		expect(text).not.toMatch(/ließen sich nicht laden/);
	});
});
