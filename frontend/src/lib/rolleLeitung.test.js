import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { srcRoot, ohneKommentare } from './hygiene-quellen.js';
import { authStore } from './stores/authStore.svelte.js';
import { appState } from '../inventur/lib/store.svelte.js';
import { ROLLEN_AUSWAHL } from './components/benutzer/benutzerRollen.js';
import { AUSWAHLEN } from './components/benutzer/benutzerFormular.js';

// Die Rolle Leitung (Migration 121/122). Sie ist im Server vollständig, sobald der
// ENUM-Wert und die Rechte stehen — aber genau so war die Rolle Helfer monatelang
// „fertig" und trotzdem unerreichbar: Die Oberfläche bot sie nicht an. Diese Datei prüft
// die drei Stellen, an denen eine Rolle in der Oberfläche vorkommen MUSS, damit sie
// vergeben und gepflegt werden kann.
//
// Die Rollenliste steht in benutzerRollen.js und wird dort gelesen. Die Spalten der
// Rechte-Matrix sind Konstanten in den Komponenten und werden am Quelltext geprüft: Ein
// Render-Test würde dieselbe Konstante über drei Ebenen Svelte-Kompilat zurücklesen und
// dabei nur beweisen, dass Svelte funktioniert.
function quelle(pfad) {
	return readFileSync(join(srcRoot, pfad), 'utf8');
}

describe('Rolle Leitung in der Oberfläche', () => {
	it('die Benutzerverwaltung bietet die Rolle zur Auswahl an', () => {
		expect(ROLLEN_AUSWAHL).toContainEqual({ value: 'leitung', label: 'Leitung' });
		// Die Liste nützt nur, wenn der Dialog sie auch einsetzt: über die Auswahlfelder des Formulars.
		expect(AUSWAHLEN.find((a) => a.id === 'rolle')?.options).toBe(ROLLEN_AUSWAHL);
		expect(quelle('lib/components/benutzer/KontoBearbeitenDialog.svelte')).toMatch(
			/\{#each AUSWAHLEN as\b/
		);
	});

	it('Kollegium steht VOR den Rollen — es ist der Grundzustand, keine Rolle', () => {
		// Absprache vom 16.09.2026: „Die Selbstregistration ist in dem Sinn keine Rolle. Das sind
		// einfach alle, alle Lehrer. Nur einige werden anhand ihrer E-Mail zu höheren
		// Berufen." Steht Kollegium zwischen Mitarbeiter und Administrator, liest die
		// Liste sich als Rangfolge, in der das Kollegium eine Stufe wäre.
		const werte = ROLLEN_AUSWAHL.map((r) => r.value);
		const kollegium = werte.indexOf('kollegium');
		expect(kollegium).toBeGreaterThan(-1);
		expect(kollegium).toBeLessThan(werte.indexOf('leitung'));
		expect(kollegium).toBeLessThan(werte.indexOf('admin'));
	});

	it('die Rechte-Matrix hat eine Spalte für die Leitung', () => {
		// Ohne die Spalte wäre die Rolle nur über die Vorgabe im Seed steuerbar — genau
		// der Audit-Befund vom 01.08.2026 zur Rolle Helfer.
		const src = quelle('lib/components/benutzer/RechteMatrix.svelte');
		expect(src).toContain("'LEITUNG', 'leitung'");
	});

	it('die Matrix belegt die Spalte vor, damit sie auch ohne Server-Zeile erscheint', () => {
		const src = quelle('lib/components/benutzer/BenutzerUndRechte.svelte');
		expect(src).toMatch(/const newState = \{[^;]*\bleitung:/);
	});

	// Die Gegenrichtung zum Test darüber, und der Grund, warum beide hier stehen:
	// Absprache vom 16.09.2026, beim Blick auf die Matrix — „was soll der Scheiss dass wir auf
	// einmal jetzt Kollegium bei Rollen haben? das braucht doch niemand!"
	//
	// Die Spalte war nicht neu (sie stand dort seit dem 10.08.2026, als die Rolle
	// „lehrer" in „kollegium" umbenannt wurde, 15d2806e), aber sie widersprach dem
	// Modell: Kollegium ist der Grundzustand jeder Lehrkraft, keine Rolle neben Leitung
	// und Mitarbeiter. Seine Rechte stehen fest in internal/db/rechte_vorgabe.go und sind eine
	// Produktentscheidung, kein Schalter je Schule.
	//
	// ohneKommentare ist hier Pflicht und keine Sorgfalt: In RechteMatrix.svelte
	// steht ein Kommentar, der die entfernte Spalte beim Namen nennt und begründet. Ohne
	// das Strippen prüfte dieser Test die Begründung statt des Bauteils und bliebe
	// für immer rot — dieselbe Falle wie bei einer Ratsche, die einen Kommentar liest.
	it('die Rechte-Matrix hat KEINE Spalte für das Kollegium', () => {
		const src = ohneKommentare(quelle('lib/components/benutzer/RechteMatrix.svelte'));
		expect(src).not.toContain('KOLLEGIUM');
		expect(src).not.toContain("'kollegium'");
	});
});

describe('Login-Weiche', () => {
	beforeEach(() => {
		authStore.handleLogout();
		vi.clearAllMocks();
		// @ts-expect-error  Test-Double: Stub statt vollständiger EventSource
		globalThis.EventSource = vi.fn(function () {
			return { addEventListener: vi.fn(), close: vi.fn() };
		});
	});

	afterEach(() => {
		// Ohne den Abbau laufen SSE-Verbindung und Sitzungs-Auffrischung weiter und
		// melden nach dem Ende der Testdatei einen Unhandled Error (siehe
		// docs/sweeps.md: „Timer überlebt den Abbau").
		authStore.handleLogout();
	});

	// Die Rechte kommen im Login mit (internal/auth/anmelden.go lädt sie aus role_permissions) —
	// ohne sie prüfte der Test eine Weiche, die es so nie sieht.
	async function meldeAn(rolle, permissions) {
		// @ts-expect-error  Test-Double: Teilobjekt statt vollständiger Response
		globalThis.fetch = vi.fn(async () => ({
			ok: true,
			json: async () => ({
				id: 'u-1',
				rolle,
				vorname: 'Test',
				nachname: 'Person',
				permissions
			}),
			text: async () => ''
		}));
		authStore.loginEmail = 'test@example.com';
		authStore.loginPassword = 'geheim';
		await authStore.handleLogin(null);
	}

	it('eine Leitung kommt in die Verwaltung, nicht ins Portal', async () => {
		// Rechte einer Leitung ab Werk: alles außer manage_users/manage_settings.
		await meldeAn('leitung', ['perform_actions', 'view_students', 'view_books']);
		expect(appState.adminAuthenticated).toBe(true);
	});

	it('das Kollegium bekommt weiter nur sein Portal', async () => {
		// Rechte des Kollegiums ab Werk: nur create_reservations (internal/db/rechte_vorgabe.go).
		await meldeAn('kollegium', ['create_reservations']);
		expect(appState.adminAuthenticated).toBe(false);
	});

	it('die Weiche kennt keine Rollennamen mehr — die nächste Rolle braucht sie nicht', () => {
		// Der Kern: Die Weiche fragt, ob jemand KEIN Kollegium ist, statt drei
		// Rollennamen aufzuzählen. Sonst ist beim Bau jeder weiteren Rolle wieder
		// genau diese Stelle zu pflegen, und wer sie vergisst, schickt die neue Rolle
		// still ins Portal.
		// OHNE Kommentare: Der Umbau erklärt sich an Ort und Stelle und ZITIERT dabei den
		// alten Vergleich. Ein Detektor, der die Begründung für die Sache hält, ist selbst
		// eine lügende Ratsche (Bugklasse in docs/sweeps.md) — hier wäre er rot geblieben,
		// obwohl der Code sauber ist, und wer ihn dann „reparierte", hätte am Kommentar
		// gemessen statt am Code.
		const code = ohneKommentare(quelle('lib/stores/authStore.svelte.js'));
		expect(code).not.toMatch(/rolle\s*===\s*'mitarbeiter'/);
		expect(code).not.toMatch(/rolle\s*===\s*'admin'/);
	});
});
