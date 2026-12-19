import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import EhemaligeListe from './EhemaligeListe.svelte';
import { apiFetch } from '../../apiFetch.js';

vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn(),
	// Die echte Auspack-Logik steht in apiFetch.test.js; hier genügt die Form
	// {"error": …}, die das Backend einheitlich liefert (apierrors.schreibeFehlerJSON).
	leseApiFehler: vi.fn(async (/** @type {any} */ res) => JSON.parse(await res.text()).error)
}));

// Der Reiter „Ehemalige" muss die WEGGEGANGENEN laden (status=ehemalige) —
// nicht die Abgängerliste, die er bis zum 05.09.2026 eingebettet hatte und die seitdem
// die Abschlussklassen meint. Geprüft wird die Tür, durch die er geht, und was er zeigt.
const ehemalige = [
	{
		id: 'e1',
		vorname: 'Wera',
		nachname: 'Weggegangen',
		barcode_id: 'S-EHEM-1',
		abgaenger_jahr: 2026,
		ausgeliehen_count: 1,
		ueberfaellig_count: 1,
		ist_gesperrt: true
	}
];

/** Antwort wie apiFetch sie liefert — nur das, was die Komponente liest.
 *  @param {any[]} daten @param {number} [grenze] was der Server im Kopf X-Grenze nennt
 *  @returns {any} */
const antwort = (daten, grenze = 0) => ({
	ok: true,
	headers: new Headers(grenze ? { 'X-Grenze': String(grenze) } : {}),
	json: async () => daten
});

describe('EhemaligeListe', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('lädt über /api/schueler?status=ehemalige und zeigt Abgang, Name, offene Ausleihen', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort(ehemalige));
		const { findByRole, getByText } = render(EhemaligeListe, { onSelect: () => {} });

		// Die Tastatur öffnet das Profil über den Namen, wie bei „Aktive Leser“.
		expect(
			await findByRole('button', { name: 'Profil von Wera Weggegangen anzeigen' })
		).toBeTruthy();
		expect(vi.mocked(apiFetch).mock.calls[0][0]).toBe('/api/schueler?status=ehemalige');
		expect(getByText('2026')).toBeTruthy();
		expect(getByText(/1 überfällig/)).toBeTruthy();
		expect(getByText('Sperre aktiv')).toBeTruthy();
		// Die Zahl zählt auch verliehene Geräte, darum heißt sie Ausleihen.
		expect(getByText('Offene Ausleihen')).toBeTruthy();
		expect(getByText(/1 Ausleihe\b/)).toBeTruthy();
	});

	// Kollegen stehen mit in der Liste. Die Spalte „Art“ hält sie auseinander, und der Satz darüber
	// sagt, wer von selbst verschwindet und wer nicht.
	it('nennt die Art jedes Ehemaligen und was danach mit ihm geschieht', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([
				{ ...ehemalige[0], art: 'schueler' },
				{ ...ehemalige[0], id: 'e2', vorname: 'Kora', nachname: 'Kern', art: 'lehrkraft' }
			])
		);
		const { findAllByRole, getAllByRole, getByText } = render(EhemaligeListe, {
			onSelect: () => {}
		});
		const [, wera, kora] = await findAllByRole('row');
		const spalte = getAllByRole('columnheader').findIndex((kopf) => kopf.textContent === 'Art');
		expect([wera, kora].map((zeile) => zeile.children[spalte]?.textContent)).toEqual([
			'Schüler',
			'Lehrkraft'
		]);
		expect(getByText(/Kollegen bleiben, bis jemand sie löscht/)).toBeTruthy();
	});

	// Die Sperre von Hand hält an der Theke wie die des Programms (sperrStatus.ausleiheGesperrt).
	it('vermerkt auch die Sperre von Hand', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			antwort([{ ...ehemalige[0], ist_gesperrt: false, is_manually_blocked: true }])
		);
		const { findByText } = render(EhemaligeListe, { onSelect: () => {} });

		expect(await findByText('Sperre aktiv')).toBeTruthy();
	});

	// Ohne Suchwort kappt der Server die Liste und nennt die Grenze. Ohne den Satz sähen 500
	// Ehemalige aus wie alle, und wer jemanden dahinter sucht, hielte ihn für nicht da.
	it('sagt, dass die Liste gekappt ist, und schweigt bei vollständiger Liste', async () => {
		const drei = Array.from({ length: 3 }, (_, i) => ({ ...ehemalige[0], id: `g${i}` }));
		vi.mocked(apiFetch).mockResolvedValueOnce(antwort(drei, 3)).mockResolvedValue(antwort(drei));
		const { findByText, getByRole, queryByText } = render(EhemaligeListe, { onSelect: () => {} });

		expect(
			await findByText(/^Die ersten 3 Ehemaligen\. Suche nach Name oder Ausweisnummer/)
		).toBeTruthy();

		// Mit Suchwort nennt der Server keine Grenze: Die Liste ist vollständig, der Satz geht.
		await fireEvent.input(getByRole('searchbox', { name: 'Ehemalige suchen' }), {
			target: { value: 'Wera' }
		});
		await vi.waitFor(() => expect(vi.mocked(apiFetch)).toHaveBeenCalledTimes(2), { timeout: 2000 });
		await vi.waitFor(() => expect(queryByText(/^Die ersten \d+ Ehemaligen/)).toBeNull());
	});

	it('Klick auf die Zeile öffnet das Profil', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort(ehemalige));
		const onSelect = vi.fn();
		const { findByRole } = render(EhemaligeListe, { onSelect });
		await fireEvent.click(await findByRole('button', { name: /Wera Weggegangen/ }));
		expect(onSelect).toHaveBeenCalledWith(ehemalige[0]);
	});

	it('Suche läuft auf dem Server mit demselben Status', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		const { getByRole, findByText } = render(EhemaligeListe, { onSelect: () => {} });
		await findByText('Keine Ehemaligen im Archiv');

		await fireEvent.input(getByRole('searchbox', { name: 'Ehemalige suchen' }), {
			target: { value: 'Wera' }
		});
		await findByText('Keine Ehemaligen gefunden');
		// Die Suche ist entprellt (250 ms) — auf den Aufruf warten, nicht auf den Text.
		await vi.waitFor(() => {
			const urls = vi.mocked(apiFetch).mock.calls.map((c) => c[0]);
			expect(urls).toContain('/api/schueler?status=ehemalige&q=Wera');
		});
	});

	// Ein Handscanner mit amerikanischer Tastatur tippt an einem deutschen Rechner den
	// Bindestrich als ß (FACHKONZEPT §1).
	it('liest in einer gescannten Nummer ein ß hinter der Vorsilbe als Bindestrich', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		const { getByRole, findByText } = render(EhemaligeListe, { onSelect: () => {} });
		await findByText('Keine Ehemaligen im Archiv');

		await fireEvent.input(getByRole('searchbox', { name: 'Ehemalige suchen' }), {
			target: { value: 'Sß10001' }
		});
		await vi.waitFor(() => {
			const urls = vi.mocked(apiFetch).mock.calls.map((c) => c[0]);
			expect(urls).toContain('/api/schueler?status=ehemalige&q=S-10001');
		});
	});

	// Ein gescheiterter Abruf ist KEINE Trefferliste. Bis zum 12.09.2026 schrieb `if
	// (res.ok && nr === ladeNr)` die Liste nur im Erfolgsfall — scheiterte die Suche,
	// blieben die Treffer der VORIGEN Suche stehen, unter dem neuen Suchtext. Genau die
	// Form, mit der der Sweep „verschluckte Fehlantwort" angefangen hat (die Theke zeigte
	// unter dem neuen Text die Schüler des alten); der Detektor sah sie nur nicht, weil
	// die Bedingung ein zweites Glied trägt.
	it('zeigt nach einem gescheiterten Suchlauf nicht die Treffer von vorher', async () => {
		vi.mocked(apiFetch).mockResolvedValue(antwort(ehemalige));
		const { getByRole, findByRole, findByText } = render(EhemaligeListe, { onSelect: () => {} });
		await findByRole('button', { name: /Wera Weggegangen/ });

		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({
				ok: false,
				status: 500,
				text: async () => JSON.stringify({ error: 'Datenbank nicht erreichbar' })
			})
		);
		await fireEvent.input(getByRole('searchbox', { name: 'Ehemalige suchen' }), {
			target: { value: 'Xaver' }
		});

		expect(await findByText('Datenbank nicht erreichbar')).toBeTruthy();
		expect(document.body.textContent).not.toContain('Wera Weggegangen');
	});

	// Auch das Lesen des Rumpfs dauert: Die erste Antwort kann schon da sein, während ihr Rumpf
	// erst nach der Antwort auf die Suche gelesen ist.
	it('zeigt nicht die Liste einer überholten Antwort, deren Rumpf zuletzt gelesen ist', async () => {
		/** @type {(daten: unknown) => void} */
		let gibErste = () => {};
		const liesErste = vi.fn(() => new Promise((ja) => (gibErste = ja)));
		vi.mocked(apiFetch)
			.mockResolvedValueOnce(
				/** @type {any} */ ({ ok: true, headers: new Headers(), json: liesErste })
			)
			.mockResolvedValue(antwort([{ ...ehemalige[0], id: 'e2', vorname: 'Xaver' }]));
		const { getByRole, findByRole } = render(EhemaligeListe, { onSelect: () => {} });
		await vi.waitFor(() => expect(liesErste).toHaveBeenCalled());

		await fireEvent.input(getByRole('searchbox', { name: 'Ehemalige suchen' }), {
			target: { value: 'Xaver' }
		});
		await findByRole('button', { name: /Xaver Weggegangen/ });
		gibErste(ehemalige);
		await new Promise((fertig) => setTimeout(fertig, 20));

		expect(document.body.textContent, 'die Liste der überholten Antwort steht da').not.toContain(
			'Wera Weggegangen'
		);
	});

	// Ankreuzen und löschen darf, wer Leser löschen darf.
	describe('Auswahl', () => {
		const zwei = [
			...ehemalige,
			{ id: 'e2', vorname: 'Olga', nachname: 'Ohne', barcode_id: 'S-EHEM-2', ausgeliehen_count: 0 }
		];

		it('hat ohne das Recht „Leser löschen“ keine Kästchen', async () => {
			vi.mocked(apiFetch).mockResolvedValue(antwort(zwei));
			const seite = render(EhemaligeListe, { onSelect: () => {}, rechte: /** @type {any} */ ({}) });
			await seite.findByRole('button', { name: 'Profil von Olga Ohne anzeigen' });
			expect(seite.queryAllByRole('checkbox')).toHaveLength(0);
		});

		it('kreuzt an, nennt die Zahl in der Leiste und öffnet beim Ankreuzen kein Profil', async () => {
			vi.mocked(apiFetch).mockResolvedValue(antwort(zwei));
			const onSelect = vi.fn();
			const seite = render(EhemaligeListe, {
				onSelect,
				rechte: /** @type {any} */ ({ loeschen: true })
			});
			await fireEvent.click(await seite.findByRole('checkbox', { name: 'Olga Ohne auswählen' }));
			expect(
				seite.getByRole('region', { name: 'Aktionen für die ausgewählten Ehemaligen' }).textContent
			).toContain('1 ausgewählt');
			expect(seite.getByRole('button', { name: 'Löschen' })).toBeTruthy();
			expect(onSelect).not.toHaveBeenCalled();

			await fireEvent.click(
				seite.getByRole('checkbox', { name: 'Alle angezeigten Ehemaligen auswählen' })
			);
			expect(seite.getByText('2 ausgewählt')).toBeTruthy();
		});

		it('öffnet das Profil mit einem Klick irgendwo in der Zeile', async () => {
			vi.mocked(apiFetch).mockResolvedValue(antwort(zwei));
			const onSelect = vi.fn();
			const seite = render(EhemaligeListe, {
				onSelect,
				rechte: /** @type {any} */ ({ loeschen: true })
			});
			await fireEvent.click(await seite.findByText('S-EHEM-2'));
			expect(onSelect).toHaveBeenCalledWith(zwei[1]);
		});

		it('leert die Markierung mit einer neuen Suche', async () => {
			vi.mocked(apiFetch).mockResolvedValue(antwort(zwei));
			const seite = render(EhemaligeListe, {
				onSelect: () => {},
				rechte: /** @type {any} */ ({ loeschen: true })
			});
			await fireEvent.click(await seite.findByRole('checkbox', { name: 'Olga Ohne auswählen' }));
			await fireEvent.input(seite.getByRole('searchbox', { name: 'Ehemalige suchen' }), {
				target: { value: 'O' }
			});
			expect(
				seite.queryByRole('region', { name: 'Aktionen für die ausgewählten Ehemaligen' })
			).toBeNull();
		});
	});
});

// Zwischen Tippen und Anfrage liegen 250 ms. Der Satz der Suche davor stünde sonst zum neuen Wort da.
describe('EhemaligeListe: „Keine Ehemaligen gefunden“', () => {
	it('gilt der Suche davor und geht mit dem nächsten Tastendruck', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(antwort([]));
		const seite = render(EhemaligeListe, { onSelect: () => {} });
		await seite.findByText('Keine Ehemaligen im Archiv');

		await fireEvent.input(seite.getByRole('searchbox'), { target: { value: 'Xyz' } });
		expect(seite.queryByText(/Keine Ehemaligen/)).toBeNull();
		expect(await seite.findByText('Keine Ehemaligen gefunden')).toBeTruthy();
	});
});

// Ohne Suchwort ist die Liste gekappt: Geordnet wird am Server, wie in der Leserdatei. Der Kopf
// „Ausweisnummer“ ordnet nicht, die Nummer sucht man über das Suchfeld.
describe('EhemaligeListe: Sortieren', () => {
	it('schickt die Spalte an den Server, ein zweiter Klick dreht um', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(antwort(ehemalige));
		const seite = render(EhemaligeListe, { onSelect: () => {} });
		const zuletzt = () => vi.mocked(apiFetch).mock.lastCall?.[0];

		// Ohne Klick steht der Pfeil schon bei „Abgang“: Der erste Klick dreht die Vorgabe um.
		await fireEvent.click(
			await seite.findByRole('button', { name: 'Nach Abgang aufsteigend sortieren' })
		);
		expect(zuletzt()).toBe('/api/schueler?status=ehemalige&sortierung=abgang&richtung=auf');
		await fireEvent.click(
			await seite.findByRole('button', { name: 'Nach Abgang absteigend sortieren' })
		);
		expect(zuletzt()).toBe('/api/schueler?status=ehemalige&sortierung=abgang&richtung=ab');
		await fireEvent.click(
			await seite.findByRole('button', { name: 'Nach Sperr-Status sortieren' })
		);
		expect(zuletzt()).toBe('/api/schueler?status=ehemalige&sortierung=sperre&richtung=auf');
		for (const spalte of ['Name', 'Offene Ausleihen']) {
			expect(await seite.findByRole('button', { name: `Nach ${spalte} sortieren` })).toBeTruthy();
		}
		expect(seite.queryByRole('button', { name: /Nach Ausweisnummer/ })).toBeNull();
	});

	// Material 2, Data tables: „To indicate which column is sorted by default, place a downward or
	// upward arrow icon next to the column header’s name.“ Mit Suchwort ordnet der Server nach Treffern.
	it('zeigt die Vorgabe am Pfeil bei „Abgang“, mit Suchwort keinen Pfeil', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(antwort(ehemalige));
		const abgang = async (/** @type {any} */ seite) =>
			(await seite.findByRole('columnheader', { name: /Abgang/ })).getAttribute('aria-sort');

		const ohne = render(EhemaligeListe, { onSelect: () => {} });
		expect(await abgang(ohne)).toBe('descending');
		expect(vi.mocked(apiFetch).mock.lastCall?.[0]).toBe('/api/schueler?status=ehemalige');
		ohne.unmount();

		const mitSuchwort = render(EhemaligeListe, { onSelect: () => {}, suche: 'Wera' });
		expect(await abgang(mitSuchwort)).toBe('none');
	});

	// Ein Klick, der die Tabelle dem Ladekreis überlässt, nimmt dem Kopf den Fokus (docs/sweeps.md).
	it('lässt die Tabelle beim Sortieren stehen, der Fokus bleibt am Kopf', async () => {
		vi.mocked(apiFetch).mockReset();
		vi.mocked(apiFetch).mockResolvedValue(antwort(ehemalige));
		const seite = render(EhemaligeListe, { onSelect: () => {} });
		const kopf = await seite.findByRole('button', { name: 'Nach Name sortieren' });
		vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}));

		kopf.focus();
		await fireEvent.click(kopf);
		expect(seite.getByText(/Weggegangen/)).toBeTruthy();
		expect(document.activeElement?.closest('th')?.textContent).toContain('Name');
	});
});
