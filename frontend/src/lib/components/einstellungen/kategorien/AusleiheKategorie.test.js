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

	const feld = (/** @type {string} */ name) =>
		/** @type {HTMLInputElement} */ (screen.getByLabelText(name));
	const speichere = () =>
		fireEvent.click(screen.getByRole('button', { name: 'Ausleihe & Fristen speichern' }));
	const zahlen = () =>
		Object.fromEntries(
			/** @type {any[]} */ (vi.mocked(speichereKategorie).mock.calls[0])[0].zahlen.map(
				(/** @type {any} */ z) => [z.schluessel, z.wert]
			)
		);

	it('zeigt nur eingeschaltet, wie oft und um wie viele Tage Schüler verlängern', async () => {
		mitVerzeichnisdienst(true);
		render(AusleiheKategorie, { daten: {} });
		expect(screen.queryByLabelText('Max. Verlängerungen')).toBeNull();
		expect(screen.queryByLabelText('Verlängerung um')).toBeNull();
		await fireEvent.click(schalter());
		expect([feld('Max. Verlängerungen').value, feld('Verlängerung um').value]).toEqual(['2', '21']);
		expect(screen.getByText('0 = nur an der Theke')).toBeTruthy();

		await fireEvent.input(feld('Max. Verlängerungen'), { target: { value: '0' } });
		await fireEvent.input(feld('Verlängerung um'), { target: { value: '14' } });
		await speichere();
		expect(zahlen()).toMatchObject({
			max_verlaengerungen_schueler: 0,
			frist_verlaengerung_tage: 14
		});
		// Die Null ist erlaubt: Sonst hielte das Speichern mit „mindestens 1“ an.
		const [auftrag] = /** @type {any[]} */ (vi.mocked(speichereKategorie).mock.calls[0]);
		expect(auftrag.zahlen).toContainEqual(
			expect.objectContaining({ schluessel: 'max_verlaengerungen_schueler', min: 0 })
		);
	});

	it('hält das Speichern nicht mit einem Feld auf, das niemand sieht', async () => {
		mitVerzeichnisdienst(true);
		render(AusleiheKategorie, {
			daten: {
				schuelerkonto_aktiv: true,
				max_verlaengerungen_schueler: 4,
				frist_verlaengerung_tage: 7
			}
		});
		expect([feld('Max. Verlängerungen').value, feld('Verlängerung um').value]).toEqual(['4', '7']);
		await fireEvent.input(feld('Verlängerung um'), { target: { value: '' } });
		await fireEvent.click(schalter());
		await speichere();
		expect(Object.keys(zahlen())).not.toContain('frist_verlaengerung_tage');
		expect(Object.keys(zahlen())).toContain('max_ausleihen_schueler');
	});
});
