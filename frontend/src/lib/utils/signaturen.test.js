import { describe, it, expect, vi, beforeEach } from 'vitest';
import {
	ladeCoverZurSignatur,
	neueRegaladresse,
	regaladresseVon,
	kuerzelDesBuchs,
	signaturMitKuerzel,
	signaturZu
} from './signaturen.js';
import { apiFetch } from '../apiFetch.js';

vi.mock('../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));

beforeEach(() => {
	vi.mocked(apiFetch).mockReset();
});

// Geteilt wird am ersten Trenner wie am Server (repository.sqlSignaturRegaladresse); ein
// Schrägstrich ohne Leerzeichen gehört zur Regaladresse.
describe('Regaladresse einer Aufschrift', () => {
	it.each([
		['Kri / Bie', 'Kri'],
		['  LMF Deu 7 / Bie ', 'LMF Deu 7'],
		['Film/Dok / Mus', 'Film/Dok'],
		['Kri / Bie / 2', 'Kri'],
		['Kri', 'Kri'],
		['', ''],
		[null, '']
	])('%s gehört zu %s', (aufschrift, regaladresse) => {
		expect(regaladresseVon(aufschrift)).toBe(regaladresse);
	});

	it('findet die Signatur der Liste, Groß und Klein zählen nicht', () => {
		const liste = [{ signatur: 'Kri', name: 'Krimi', titel: 1, exemplare: 1 }];
		expect(signaturZu('KRI', liste)?.name).toBe('Krimi');
		expect(signaturZu('Kri 2', liste)).toBeUndefined();
		expect(neueRegaladresse('kri / Bie', liste)).toBe('');
		expect(neueRegaladresse('Klima / Bie', liste)).toBe('Klima');
		expect(neueRegaladresse('Klima', [])).toBe('');
	});
});

// Die bisherige Bibliothekssoftware bildet die zweite Zeile der Signatur in der Vorgabe aus den ersten drei Buchstaben
// des Nachnamens; Namenszusätze wie Mc, De, Le stehen ohne Leerzeichen am Namen (Handbuch,
// „Generierung der Signatur").
describe('signaturMitKuerzel', () => {
	it.each([
		['LMF Deu 7', 'Bieber, Hans', 'LMF Deu 7 / Bie'],
		['Sk', 'Bär, Anna', 'Sk / Bär'],
		['Sk', 'McCourt, Frank', 'Sk / McC'],
		['Sk', 'Le Corbusier, Charles', 'Sk / LeC'],
		['Sk', 'Knigge-Tesche, Renate', 'Sk / Kni'],
		['Sk', 'Fahlbusch, Erwin (Hg.)', 'Sk / Fah'],
		['Sk', 'Li, Wei', 'Sk / Li']
	])('%s mit %s ergibt %s', (regal, autor, erwartet) => {
		expect(signaturMitKuerzel(regal, autor, '')).toBe(erwartet);
	});

	// Ohne „Nachname, Vorname" ist nicht zu erkennen, welches Wort der Nachname ist. Der Titel
	// springt nicht ein: Das Buch hat einen Autor.
	it.each([['Hans Bieber'], ['hrsg. von Peter Wicke'], [', Hans'], ['1, 2']])(
		'lässt die Regaladresse bei %s allein',
		(autor) => {
			expect(signaturMitKuerzel('Sk', autor, 'Faust')).toBe('Sk');
		}
	);

	// Ein Buch ohne Autor bekommt die ersten drei Buchstaben oder Ziffern des Titels, ohne Artikel
	// am Anfang, der erste groß; so steht es an den Büchern aus der bisherigen Bibliothekssoftware.
	it.each([
		['Musteratlas der Welt', 'Mus'],
		['Der kleine Garten', 'Kle'],
		['Das Wetterbuch', 'Wet'],
		['des Kaisers Bart', 'Kai'],
		['The Example Dictionary', 'Exa'],
		['A Sample Story', 'Sam'],
		['L’Exemple', 'LEx'],
		['beispiel plus', 'Bei'],
		['öde Zeiten', 'Öde'],
		['¡Hola! ¡Ejemplo!', 'Hol'],
		['2001', '200'],
		['7. Beispiel', '7Be'],
		['Derby', 'Der'],
		['Die', 'Die'],
		['Die …', 'Die'],
		['Er', 'Er']
	])('nimmt ohne Autor den Titel: „%s“ ergibt „%s“', (titel, kuerzel) => {
		expect(signaturMitKuerzel('Mag', '', titel)).toBe(`Mag / ${kuerzel}`);
		expect(signaturMitKuerzel('Mag', '  ', `  ${titel}`)).toBe(`Mag / ${kuerzel}`);
		expect(signaturMitKuerzel('Mag', null, titel)).toBe(`Mag / ${kuerzel}`);
	});

	it.each([[''], ['…'], [null], [undefined]])(
		'lässt die Regaladresse ohne Autor und bei Titel „%s“ allein',
		(titel) => {
			expect(signaturMitKuerzel('Mag', '', titel)).toBe('Mag');
		}
	);
});

const titel = { titel_id: 't1', titel: 'Emil', isbn: '978', cover_url: '/uploads/emil.webp' };

// Die Vorschau am Vorschlagsmenü der Signatur zeigt zwei Cover. Sie fragt die Regalansicht mit
// kleiner Grenze und nur nach Titeln mit Cover; ohne beides holte sie bis zu 500 Zeilen und
// zeigte leere Plätze.
describe('ladeCoverZurSignatur', () => {
	it('fragt höchstens zwei Titel mit Cover ab und liefert sie', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ buecher: [titel] }) })
		);

		await expect(ladeCoverZurSignatur('LMF Deu 7')).resolves.toEqual([titel]);
		expect(apiFetch).toHaveBeenCalledWith(
			'/api/signaturen/buecher?signatur=LMF+Deu+7&limit=2&nur_mit_cover=true'
		);
	});

	// Ein Titel kommt zweimal, wenn Exemplare unter einer zweiten Signatur derselben Adresse stehen.
	it('zeigt einen Titel nur einmal', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ buecher: [titel, titel] }) })
		);

		await expect(ladeCoverZurSignatur('Pa')).resolves.toEqual([titel]);
	});

	it('fragt je Signatur nur einmal, auch wenn der Zeiger zurückkehrt', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => ({ buecher: [titel] }) })
		);

		await ladeCoverZurSignatur('Sd');
		await ladeCoverZurSignatur('Sd');
		expect(apiFetch).toHaveBeenCalledTimes(1);
	});

	it('fragt nach einer Minute neu, damit ein neues Cover nicht bis zum Neuladen fehlt', async () => {
		vi.useFakeTimers();
		try {
			vi.mocked(apiFetch).mockResolvedValue(
				/** @type {any} */ ({ ok: true, json: async () => ({ buecher: [titel] }) })
			);
			await ladeCoverZurSignatur('Zeit');
			vi.advanceTimersByTime(59_000);
			await ladeCoverZurSignatur('Zeit');
			expect(apiFetch).toHaveBeenCalledTimes(1);

			vi.advanceTimersByTime(2_000);
			await ladeCoverZurSignatur('Zeit');
			expect(apiFetch).toHaveBeenCalledTimes(2);
		} finally {
			vi.useRealTimers();
		}
	});

	it('liefert ohne Antwort eine leere Liste und fragt beim nächsten Mal neu', async () => {
		// Mit Rumpf wie vom Server: Ohne die Prüfung auf ok käme er als leere Liste in den Speicher.
		vi.mocked(apiFetch).mockResolvedValueOnce(
			/** @type {any} */ ({ ok: false, status: 500, json: async () => ({ error: 'kaputt' }) })
		);
		await expect(ladeCoverZurSignatur('Pg')).resolves.toEqual([]);

		vi.mocked(apiFetch).mockRejectedValueOnce(new Error('offline'));
		await expect(ladeCoverZurSignatur('Pg')).resolves.toEqual([]);

		expect(apiFetch).toHaveBeenCalledTimes(2);
	});
});

// Wechseln Bücher verschiedener Titel zusammen das Regal, bleibt an jedem, was nach dem Schrägstrich
// auf seinem Etikett steht, auch wenn es jemand von Hand gewählt hat.
describe('kuerzelDesBuchs', () => {
	it.each([
		['Tie / Bei', 'Beispiel, Jan', 'Bei'],
		['Tie / XYZ', 'Beispiel, Jan', 'XYZ'],
		['Kri / Bie / 2', 'Bieber, Hans', 'Bie / 2'],
		['Tie', 'Beispiel, Jan', 'Bei'],
		['', 'Beispiel, Jan', 'Bei'],
		['', '', 'Wal'],
		['Tie', 'Jan Beispiel', '']
	])('„%s“ von „%s“ behält „%s“', (signatur, autor, erwartet) => {
		expect(kuerzelDesBuchs({ signatur, autor, titel: 'Der Wald im Winter' })).toBe(erwartet);
	});
});
