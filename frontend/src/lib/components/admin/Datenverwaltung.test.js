import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, cleanup } from '@testing-library/svelte';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

import { apiFetch } from '../../apiFetch.js';
import { authStore } from '../../stores/authStore.svelte.js';
import { serverAntwort } from '../../serverAntwort.js';
import { sichtbareKategorien } from '../einstellungen/kategorien.js';
import Datenverwaltung from './Datenverwaltung.svelte';

const ohneLauf = { laeuft: false, probelauf: false, schritt: '', ergebnis: null };
const belegt = { ...ohneLauf, leer: false };
const leer = { ...ohneLauf, leer: true };
const laeuft = { ...ohneLauf, laeuft: true, schritt: 'Leser', leer: false };
const uebernommen = {
	...belegt,
	ergebnis: { probelauf: false, beendet: '2026-11-28T20:15:00+01:00', meldung: '', titel: 2 }
};

const mitAltsoftware = /^Übernimmt die Daten aus der bisherigen Bibliothekssoftware/;
const nurTabelle = 'Legt neue Titel und Exemplare aus einer Tabelle an';

/** @param {string[]} rechte */
const melde = (rechte) =>
	(authStore.currentUser = /** @type {any} */ ({ rolle: 'probe', permissions: rechte }));

async function seite() {
	const screen = render(Datenverwaltung);
	await vi.advanceTimersByTimeAsync(0);
	return screen;
}

/** @param {any} screen */
const uebernahme = (screen) =>
	screen.queryByRole('heading', { name: 'Übernahme aus der bisherigen Bibliothekssoftware' });

beforeEach(() => {
	vi.useFakeTimers();
	melde(['import_export_books', 'manage_inventory', 'import_altsoftware']);
	vi.mocked(apiFetch).mockReset();
});

afterEach(() => {
	cleanup();
	vi.useRealTimers();
	authStore.currentUser = null;
});

describe('Datenverwaltung: Die Übernahme aus der bisherigen Bibliothekssoftware steht nur da, solange sie etwas zu tun hat', () => {
	it.each([
		['in einem leeren Programm', leer, true],
		['während eines Laufs', laeuft, true],
		['mit dem Ergebnis des Laufs', uebernommen, true],
		['in einem Programm mit Büchern', belegt, false]
	])('%s', async (_name, stand, steht) => {
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, stand));
		const screen = await seite();
		expect(!!uebernahme(screen)).toBe(steht);
		expect(!!screen.queryByText(mitAltsoftware)).toBe(steht);
		expect(!!screen.queryByText(nurTabelle)).toBe(!steht);
		expect(screen.getByText('Listenimport nach ISBN und Stückzahl')).toBeTruthy();
	});

	it('zeigt vor der Antwort nichts, damit nichts erscheint und wieder verschwindet', async () => {
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));
		expect(uebernahme(await seite())).toBeNull();
	});

	it('sagt, wenn der Stand nicht zu erfahren war, statt die Übernahme still wegzulassen', async () => {
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(500, { error: 'Fehler' }));
		const screen = await seite();
		expect(screen.getByRole('alert').textContent).toContain(
			'Ob die Übernahme aus der bisherigen Bibliothekssoftware möglich ist, ließ sich nicht prüfen'
		);
		expect(uebernahme(screen)).toBeNull();
		expect(screen.getByText(nurTabelle)).toBeTruthy();
	});

	it('fragt ohne das Recht der Übernahme nicht und zeigt sie nicht', async () => {
		melde(['import_export_books', 'manage_inventory']);
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, leer));
		const screen = await seite();
		expect(uebernahme(screen)).toBeNull();
		expect(apiFetch).not.toHaveBeenCalled();
	});

	it('zeigt keine leere Karte, wenn es nichts zu importieren gibt', async () => {
		melde(['manage_inventory', 'import_altsoftware', 'perform_actions']);
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, belegt));
		const screen = await seite();
		expect(screen.queryByText('Daten importieren')).toBeNull();
		expect(screen.queryByText('Daten exportieren')).toBeNull();
		expect(screen.getByText('Offline-Sicherungen einspielen')).toBeTruthy();
	});

	// Eingespieltes bucht der Abgleich unter dem nächsten Konto, das buchen darf. Wer die Seite nur für den
	// Katalog oder die Einrichtung öffnet, schöbe sonst Buchungen unter fremdem Namen unter.
	it('bietet die Offline-Sicherungen nur an, wer an der Theke buchen darf', async () => {
		melde(['manage_inventory', 'import_altsoftware', 'import_export_books']);
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, belegt));
		const screen = await seite();
		expect(screen.queryByText('Offline-Sicherungen einspielen')).toBeNull();
	});

	it('fragt nicht weiter, wenn die Seite gegangen ist', async () => {
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, laeuft));
		const screen = await seite();
		await vi.advanceTimersByTimeAsync(2100);
		const vorher = vi.mocked(apiFetch).mock.calls.length;
		expect(vorher).toBeGreaterThan(1);
		screen.unmount();
		await vi.advanceTimersByTimeAsync(10_000);
		expect(vi.mocked(apiFetch).mock.calls).toHaveLength(vorher);
	});

	it('fragt nicht weiter, wenn die Seite während einer Abfrage geht', async () => {
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, laeuft));
		const screen = await seite();
		/** @type {(antwort: any) => void} */
		let antworte = () => {};
		vi.mocked(apiFetch).mockReturnValueOnce(
			new Promise((resolve) => {
				antworte = resolve;
			})
		);
		await vi.advanceTimersByTimeAsync(2000);
		screen.unmount();
		antworte(serverAntwort(200, laeuft));
		const vorher = vi.mocked(apiFetch).mock.calls.length;
		await vi.advanceTimersByTimeAsync(10_000);
		expect(vi.mocked(apiFetch).mock.calls).toHaveLength(vorher);
	});
});

// Wer eines der Werkzeuge benutzen darf, erreicht die Seite, und der Satz der Karte nennt nur, was sie ihm
// anbietet.
describe('Datenverwaltung: Rechte', () => {
	it.each([
		[['import_altsoftware'], true],
		[['import_export_books'], true],
		[['export_books'], true],
		// Technik einstellen ist eine andere Aufgabe als Daten übernehmen.
		[['manage_settings'], false],
		// Bücher und Inventur öffnen die Seite nicht mehr: Listenimport und Export haben ein eigenes Recht.
		[['edit_books'], false],
		[['manage_inventory'], false],
		[['view_students'], false]
	])('%s öffnet die Kategorie: %s', (permissions, oeffnet) => {
		const ids = sichtbareKategorien({ rolle: 'probe', permissions }).map((k) => k.id);
		expect(ids.includes('daten')).toBe(oeffnet);
	});

	it.each([
		[
			'nur die Übernahme',
			['import_altsoftware'],
			leer,
			'Übernimmt die Daten aus der bisherigen Bibliothekssoftware'
		],
		[
			'nur die Übernahme, Stand unbekannt',
			['import_altsoftware'],
			null,
			'Übernimmt die Daten aus der bisherigen Bibliothekssoftware'
		],
		['nur die Tabelle', ['import_export_books'], leer, nurTabelle],
		[
			'beides',
			['import_altsoftware', 'import_export_books'],
			leer,
			'Übernimmt die Daten aus der bisherigen Bibliothekssoftware oder legt neue Titel und Exemplare aus einer Tabelle an'
		]
	])('%s', async (_name, rechte, stand, satz) => {
		melde(rechte);
		vi.mocked(apiFetch).mockImplementation(async () =>
			stand ? serverAntwort(200, stand) : serverAntwort(500, { error: 'Fehler' })
		);
		const screen = await seite();
		expect(screen.getByText(satz)).toBeTruthy();
	});

	// Hinein und hinaus sind zwei Rechte: Wer Listen einliest, nimmt den Katalog nicht als Datei mit.
	it('trennt den Listenimport vom Export', async () => {
		vi.mocked(apiFetch).mockImplementation(async () => serverAntwort(200, belegt));
		melde(['import_export_books']);
		const hinein = await seite();
		expect(hinein.getByText('Daten importieren')).toBeTruthy();
		expect(hinein.queryByText('Daten exportieren')).toBeNull();
		hinein.unmount();

		melde(['export_books']);
		const hinaus = await seite();
		expect(hinaus.queryByText('Daten importieren')).toBeNull();
		expect(hinaus.getByText('Katalog als CSV herunterladen')).toBeTruthy();
	});
});
