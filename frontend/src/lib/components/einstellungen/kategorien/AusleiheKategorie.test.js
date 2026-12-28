import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import AusleiheKategorie from './AusleiheKategorie.svelte';
import { speichereKategorie } from '../einstellungenSpeichern.js';

vi.mock('../einstellungenSpeichern.js', () => ({ speichereKategorie: vi.fn() }));

/** @param {boolean} ldap */
const mitVerzeichnisdienst = (ldap) =>
	vi.stubGlobal(
		'fetch',
		vi.fn(async () => new Response(JSON.stringify({ domain: '', ldap })))
	);
const FEHLT = 'Dafür braucht der Server den Verzeichnisdienst der Schule (LDAP)';

const schalter = () =>
	/** @type {HTMLButtonElement} */ (
		screen.getByRole('switch', { name: 'Schülerkonto im Katalog umschalten' })
	);

describe('AusleiheKategorie: Schülerkonto im Katalog', () => {
	beforeEach(() => {
		vi.mocked(speichereKategorie).mockReset();
	});
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('ist aus, solange es niemand einschaltet, und speichert die Wahl', async () => {
		mitVerzeichnisdienst(true);
		render(AusleiheKategorie, { daten: {} });
		expect(schalter().ariaChecked).toBe('false');
		await fireEvent.click(schalter());
		await fireEvent.click(screen.getByRole('button', { name: 'Ausleihe & Fristen speichern' }));

		const [auftrag] = /** @type {any[]} */ (vi.mocked(speichereKategorie).mock.calls[0]);
		expect(auftrag.geladen.schuelerkonto_aktiv).toBe(false);
		expect(auftrag.felder.schuelerkonto_aktiv).toBe(true);
	});

	it('lässt sich ohne Verzeichnisdienst nicht einschalten und nennt den Grund', async () => {
		mitVerzeichnisdienst(false);
		render(AusleiheKategorie, { daten: {} });
		await screen.findByText(FEHLT);
		expect(schalter().disabled).toBe(true);
	});

	it('lässt sich ohne Verzeichnisdienst ausschalten', async () => {
		mitVerzeichnisdienst(false);
		render(AusleiheKategorie, { daten: { schuelerkonto_aktiv: true } });
		await screen.findByText(FEHLT);
		expect(schalter().disabled).toBe(false);
		await fireEvent.click(schalter());
		await waitFor(() => expect(schalter().disabled).toBe(true));
	});
});
