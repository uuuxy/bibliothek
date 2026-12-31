import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import DatenschutzKategorie from './DatenschutzKategorie.svelte';
import { speichereKategorie } from '../einstellungenSpeichern.js';

vi.mock('../einstellungenSpeichern.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	speichereKategorie: vi.fn()
}));

const anzeigen = () =>
	/** @type {HTMLInputElement} */ (screen.getByLabelText('Erledigte Anliegen anzeigen'));
const aufbewahren = () =>
	/** @type {HTMLInputElement} */ (screen.getByLabelText('Erledigte Anliegen aufbewahren'));

/** Was „speichern“ abschickt: der Stand beim Öffnen und die Zahlen der Maske, je Schlüssel. */
async function speichere() {
	await fireEvent.click(screen.getByRole('button', { name: 'Datenschutz & Sitzung speichern' }));
	const [{ geladen, zahlen }] = /** @type {any[]} */ (vi.mocked(speichereKategorie).mock.calls[0]);
	/** @type {Record<string, any>} */
	const maske = Object.fromEntries(zahlen.map((/** @type {any} */ z) => [z.schluessel, z.wert]));
	return { geladen, maske };
}

// Zwei Fristen für dasselbe Anliegen: Die eine blendet es in „Mein Portal“ aus, die andere löscht es.
describe('DatenschutzKategorie: erledigte Anliegen', () => {
	beforeEach(() => {
		vi.mocked(speichereKategorie).mockReset();
	});

	it('zeigt ab Werk 30 Tage an und 365 Tage Aufbewahrung', () => {
		render(DatenschutzKategorie, { daten: {} });
		expect([anzeigen().value, aufbewahren().value]).toEqual(['30', '365']);
	});

	it('speichert die Tage der Anzeige, ohne die Aufbewahrung zu ändern', async () => {
		render(DatenschutzKategorie, { daten: { anliegen_anzeige_tage: 14, anliegen_tage: 200 } });
		expect([anzeigen().value, aufbewahren().value]).toEqual(['14', '200']);
		await fireEvent.input(anzeigen(), { target: { value: '45' } });

		const { geladen, maske } = await speichere();
		expect(geladen).toMatchObject({ anliegen_anzeige_tage: 14, anliegen_tage: 200 });
		expect(maske).toMatchObject({ anliegen_anzeige_tage: 45, anliegen_tage: 200 });
	});

	it('nimmt die 0 an: Dann stehen sie, bis sie gelöscht sind', async () => {
		render(DatenschutzKategorie, { daten: { anliegen_anzeige_tage: 0 } });
		expect(anzeigen().value).toBe('0');
		const { maske } = await speichere();
		expect(maske.anliegen_anzeige_tage).toBe(0);
	});
});
