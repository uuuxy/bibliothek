import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, fireEvent, waitFor } from '@testing-library/svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import Anmeldung from './Anmeldung.svelte';

/** @param {HTMLElement} feld */
const beschreibung = (feld) =>
	document.getElementById(feld.getAttribute('aria-describedby') ?? '')?.textContent;

/** Ein echter Klick legt den Fokus auf den Knopf; fireEvent allein tut das nicht. @param {HTMLElement} knopf */
async function klicke(knopf) {
	knopf.focus();
	await fireEvent.click(knopf);
}

// „Anmelden" bleibt bei leerem Feld bedienbar: Der Klick nennt am Feld, was fehlt, führt dorthin
// und schickt nichts an den Server.
describe('Anmeldung: leeres Feld', () => {
	const fetchVorher = globalThis.fetch;

	beforeEach(() => {
		authStore.loginEmail = '';
		authStore.loginPassword = '';
		globalThis.fetch = vi.fn();
	});

	afterEach(() => {
		globalThis.fetch = fetchVorher;
	});

	it('nennt erst die fehlende E-Mail, dann das fehlende Passwort', async () => {
		const k = render(Anmeldung);
		const email = k.getByLabelText('E-Mail');
		const passwort = k.getByLabelText('Passwort');
		const anmelden = k.getByRole('button', { name: 'Anmelden' });
		// Die Seite legt den Fokus nach dem Aufbau selbst ins E-Mail-Feld; erst danach klicken.
		await waitFor(() => expect(document.activeElement).toBe(email));

		await klicke(anmelden);
		expect(email.getAttribute('aria-invalid')).toBe('true');
		expect(beschreibung(email)).toBe('Bitte deine Schul-E-Mail eintragen');
		expect(document.activeElement).toBe(email);

		await fireEvent.input(email, { target: { value: 'lehrkraft@example.org' } });
		await klicke(anmelden);
		expect(email.getAttribute('aria-invalid')).toBeNull();
		expect(passwort.getAttribute('aria-invalid')).toBe('true');
		expect(beschreibung(passwort)).toBe('Bitte dein Passwort eintragen');
		expect(document.activeElement).toBe(passwort);
		// Hinaus geht nur die Frage nach der Domain der Schule, keine Anmeldung.
		expect(vi.mocked(globalThis.fetch).mock.calls.map(([adresse]) => adresse)).toEqual([
			'/api/auth/domain'
		]);
	});
});

// Mit der Domain der Schule genügt der Name: Das Feld nimmt ihn an und sagt darunter, was der
// Server ergänzt. Der Fehler bei leerem Feld ersetzt diesen Hinweis.
describe('Anmeldung: Domain der Schule', () => {
	const fetchVorher = globalThis.fetch;

	/** @param {unknown} domain */
	function serverNennt(domain) {
		globalThis.fetch = vi.fn(async () => new Response(JSON.stringify(domain), { status: 200 }));
	}

	beforeEach(() => {
		authStore.loginEmail = '';
		authStore.loginPassword = '';
	});

	afterEach(() => {
		globalThis.fetch = fetchVorher;
	});

	it('nimmt den Namen an und nennt die Domain unter dem Feld', async () => {
		serverNennt({ domain: 'schule.example', ldap: false });
		const k = render(Anmeldung);
		const feld = await k.findByLabelText('Name oder E-Mail');
		expect(feld.getAttribute('type')).toBe('text');
		expect(feld.getAttribute('autocomplete')).toBe('username');
		expect(beschreibung(feld)).toBe(
			'Der Name vor dem @ genügt, @schule.example ergänzt das Programm'
		);

		await klicke(k.getByRole('button', { name: 'Anmelden' }));
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		expect(beschreibung(feld)).toBe('Bitte deinen Namen oder deine Schul-E-Mail eintragen');
	});

	// Die Antwort kommt, während jemand schon tippt. Der Wechsel des Feldtyps setzt den Cursor an den
	// Anfang; aus „anna“ würde „naan“.
	it('lässt den Cursor am Ende, wenn die Antwort beim Tippen kommt', async () => {
		/** @type {(antwort: Response) => void} */
		let antworte = () => {};
		globalThis.fetch = vi.fn(() => new Promise((fertig) => (antworte = fertig)));
		const k = render(Anmeldung);
		const feld = /** @type {HTMLInputElement} */ (k.getByLabelText('E-Mail'));
		await fireEvent.input(feld, { target: { value: 'an' } });
		antworte(new Response(JSON.stringify({ domain: 'schule.example', ldap: false })));
		await k.findByLabelText('Name oder E-Mail');
		expect(document.activeElement).toBe(feld);
		expect([feld.type, feld.selectionStart, feld.selectionEnd]).toEqual(['text', 2, 2]);
	});

	it('bleibt ohne Domain bei der vollen Adresse', async () => {
		serverNennt({ domain: '', ldap: false });
		const k = render(Anmeldung);
		await waitFor(() => expect(globalThis.fetch).toHaveBeenCalledWith('/api/auth/domain'));
		const feld = k.getByLabelText('E-Mail');
		expect(feld.getAttribute('type')).toBe('email');
		expect(beschreibung(feld) ?? '').toBe('');
	});

	// Mit LDAP tippt manche Person ihren Benutzernamen: Ein Feld vom Typ email ließe den Browser
	// ihn abweisen, bevor er den Server erreicht.
	// Viele Plätze öffnen die Anmeldung zugleich: Weist die Anfragebremse die Frage ab, kommt das
	// Feld für den Benutzernamen trotzdem, nach einer Sekunde.
	it('fragt nach einer Abweisung der Anfragebremse noch einmal', async () => {
		const antworten = [
			new Response('', { status: 429, headers: { 'Retry-After': '1' } }),
			new Response(JSON.stringify({ domain: '', ldap: true }), { status: 200 })
		];
		globalThis.fetch = vi.fn(async () => /** @type {Response} */ (antworten.shift()));
		const k = render(Anmeldung);
		const feld = await k.findByLabelText('E-Mail oder Benutzername', {}, { timeout: 3000 });
		expect(feld.getAttribute('type')).toBe('text');
		expect(globalThis.fetch).toHaveBeenCalledTimes(2);
	});

	it('nimmt mit LDAP auch einen Benutzernamen an', async () => {
		serverNennt({ domain: '', ldap: true });
		const k = render(Anmeldung);
		const feld = await k.findByLabelText('E-Mail oder Benutzername');
		expect(feld.getAttribute('type')).toBe('text');
		expect(feld.getAttribute('autocomplete')).toBe('username');
		expect(k.getByText('Mit den Zugangsdaten deiner Schule')).toBeTruthy();

		await klicke(k.getByRole('button', { name: 'Anmelden' }));
		expect(beschreibung(feld)).toBe('Bitte deine Schul-E-Mail oder deinen Benutzernamen eintragen');
	});
});

// Der Grund einer gescheiterten Anmeldung erscheint nach dem Klick, ohne dass der Fokus zu ihm
// wandert: Ohne Rolle liest ein Bildschirmleser nichts vor.
describe('Anmeldung: der Grund einer Ablehnung', () => {
	afterEach(() => {
		authStore.loginError = null;
	});

	it('wird als Meldung vorgelesen', async () => {
		const k = render(Anmeldung);
		authStore.loginError = 'E-Mail oder Passwort falsch.';
		expect((await k.findByRole('alert')).textContent).toContain('E-Mail oder Passwort falsch.');
	});
});

// Die Karte teilt sich das Personal mit den Schülern (AnmeldeKarte.svelte).
describe('Anmeldung: Karte', () => {
	afterEach(() => {
		authStore.isLoggingIn = false;
		authStore.abmeldeHinweis = null;
	});

	it('sagt dem Browser und der Handy-Tastatur, was in die Felder gehört', () => {
		const k = render(Anmeldung);
		const name = k.getByLabelText('E-Mail');
		expect(name.getAttribute('autocomplete')).toBe('email');
		expect(name.getAttribute('autocapitalize')).toBe('none');
		expect(name.getAttribute('spellcheck')).toBe('false');
		const passwort = k.getByLabelText('Passwort');
		expect(passwort.getAttribute('type')).toBe('password');
		expect(passwort.getAttribute('autocomplete')).toBe('current-password');
	});

	it('nimmt „Anmelden“ nicht noch einmal an, solange die Antwort aussteht', () => {
		authStore.isLoggingIn = true;
		const k = render(Anmeldung);
		expect(k.getByRole('button', { name: 'Anmelden …' })).toHaveProperty('disabled', true);
	});

	it('nennt eine Abmeldung, die der Server nicht bestätigt hat', () => {
		authStore.abmeldeHinweis = 'Die Abmeldung ist noch nicht bestätigt';
		const k = render(Anmeldung);
		const hinweise = k.getAllByRole('status').map((e) => e.textContent?.trim());
		expect(hinweise).toContain('Die Abmeldung ist noch nicht bestätigt');
	});
});

// Der Fokus steht sofort im E-Mail-Feld. Käme er erst nach einer Zeit, spränge er mitten in der
// Eingabe zurück, und das Passwort landete im E-Mail-Feld.
describe('Anmeldung: Fokus', () => {
	const fetchVorher = globalThis.fetch;

	beforeEach(() => {
		globalThis.fetch = vi.fn(() => new Promise(() => {}));
		vi.useFakeTimers();
	});

	afterEach(() => {
		vi.useRealTimers();
		globalThis.fetch = fetchVorher;
	});

	it('steht nach dem Aufbau im E-Mail-Feld und springt später nicht zurück', () => {
		const k = render(Anmeldung);
		const email = k.container.querySelector('#login-email');
		const passwort = /** @type {HTMLElement} */ (k.container.querySelector('#login-password'));
		expect(document.activeElement).toBe(email);
		passwort.focus();
		vi.advanceTimersByTime(1000);
		expect(document.activeElement).toBe(passwort);
	});
});
