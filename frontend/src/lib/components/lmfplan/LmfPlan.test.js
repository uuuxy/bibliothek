import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import { tick } from 'svelte';
import LmfPlan from './LmfPlan.svelte';
import { apiFetch } from '../../apiFetch.js';
import { VORSCHAU_ENTPRELLUNG_MS } from './lmfplanDienst.js';
import { melde } from '../../../inventur/lib/store.svelte.js';
import { authStore } from '../../stores/authStore.svelte.js';

// Scheitert das Laden, darf der Planer NICHT erscheinen.
//
// Sonst böte der Planer nach einem Netzfehler die Regel-Reihenfolge an — und ein Klick auf
// „Plan speichern" ersetzte den echten Plan des
// Schuljahres durch diesen Entwurf und stellte die Fristen aller Klassen auf den
// Stichtag zurück. Dieselbe Klasse wie an den Einstellungen am 31.08.2026; das Bauteil
// dafür gab es schon (ui/LadeFehler.svelte), nur hier nicht.
//
// Gemockt wird apiFetch, nicht der Dienst: So läuft der echte Lesepfad (lmfplanDienst)
// mit, und der Fehler entsteht dort, wo er im Betrieb entsteht.
vi.mock('../../apiFetch.js', async (importOriginal) => ({
	.../** @type {any} */ (await importOriginal()),
	apiFetch: vi.fn()
}));
vi.mock('../../../inventur/lib/store.svelte.js', () => ({ melde: vi.fn() }));

// Zwei Fälle setzen das Konto für den Hinweis zu den Sommerferien; die übrigen laufen ohne.
const vorherKonto = authStore.currentUser;
afterEach(() => {
	authStore.currentUser = vorherKonto;
});

const STAND = {
	plan: null,
	zeilen: [],
	ausgelassen: [],
	vorbei: false,
	vorschlag: { quelle: 'regel', zeilen: [{ klassen: ['09H1'], vermerk: '' }], ausgelassen: [] },
	klassen: ['09H1'],
	eingangsjahrgaenge: [5, 7],
	sommerferien: { jahr: 2027, von: '2027-06-28', bis: '2027-08-06', bekannt: true }
};
// Der Rahmen, mit dem ein neuer Büchertausch beginnt (Migration 101): Donnerstag vor den
// Sommerferien, 4. Stunde — vom Server aus der Ferientabelle.
const RAHMEN = {
	erster_tag: '',
	startstunde: 1,
	letzter_tag: '2027-06-24',
	letzte_stunde: 4,
	stunden_je_tag: 6
};

// Ein gespeicherter Plan ohne Stempel ist ein Entwurf (Migration 100): „Veröffentlichen"
// steht bereit, der Hinweis sagt „nicht im Portal". Mit Stempel verschwindet der Knopf.
const PLAN = {
	id: 'p1',
	art: 'rueckgabe',
	erster_tag: '2027-06-28',
	startstunde: 1,
	letzter_tag: '2027-06-28',
	letzte_stunde: 1,
	stunden_je_tag: 6,
	freie_tage: [],
	veroeffentlicht_am: null
};
const ZEILEN = [
	{ position: 1, datum: '2027-06-28', stunde: 1, fest: false, klassen: ['09H1'], vermerk: '' }
];

describe('LmfPlan: gescheitertes Laden', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	it('zeigt den Fehler statt eines leeren Plans — und keinen Speichern-Knopf', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: false, status: 500, json: async () => ({}) })
		);
		render(LmfPlan);
		expect(await screen.findByText('Plan nicht geladen')).toBeTruthy();
		expect(screen.queryByText(/noch nicht gespeichert/)).toBeNull();
		expect(screen.queryByRole('button', { name: 'Plan speichern' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Erneut versuchen' })).toBeTruthy();
		// Der Satz des Dienstes für eine Antwort ohne Grund, nicht ein Fehler der Attrappe.
		expect(melde).toHaveBeenCalledWith('LMF-Plan konnte nicht geladen werden', 'error');
	});

	it('zeigt den Planer, wenn das Laden gelingt (Gegenprobe)', async () => {
		vi.mocked(apiFetch).mockResolvedValue(
			/** @type {any} */ ({ ok: true, json: async () => STAND })
		);
		render(LmfPlan);
		expect(await screen.findByRole('button', { name: 'Plan speichern' })).toBeTruthy();
		expect(screen.queryByText('Plan nicht geladen')).toBeNull();
	});
});

describe('LmfPlan: Entwurf und Veröffentlichung', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	/** @param {any} stand */
	function antworte(stand) {
		vi.mocked(apiFetch).mockImplementation(async (url, init) => {
			if (init?.method === 'PUT')
				return new Response(JSON.stringify({ zeilen: [], ausfaelle: [] }), { status: 200 });
			return new Response(JSON.stringify(stand), { status: 200 });
		});
	}

	it('bietet „Veröffentlichen“ für einen Entwurf an und nennt ihn Entwurf', async () => {
		antworte({ ...STAND, plan: PLAN, zeilen: ZEILEN, vorschlag: undefined });
		render(LmfPlan);
		// Umrandet: In der Werkzeugzeile trägt nur „Plan speichern“ Gewicht (docs/sweeps.md, Toolbars).
		expect((await screen.findByRole('button', { name: 'Veröffentlichen' })).className).toContain(
			'border-outline-variant'
		);
		// Ohne Datum: oben stünde der gespeicherte Beginn, unter „Zeitraum" der gerechnete.
		expect(screen.getByTestId('lmf-plan-hinweis').textContent.trim()).toBe(
			'Entwurf, noch nicht veröffentlicht'
		);
		expect(screen.getByTestId('lmf-plan-hinweis').textContent).toContain(
			'noch nicht veröffentlicht'
		);
		// Die Markierung aus dem Stand: 09H1 hat Schüler.
		expect(screen.queryByText('ohne Schüler')).toBeNull();
	});

	it('zeigt bei einem veröffentlichten Plan keinen Veröffentlichen-Knopf mehr (Gegenprobe)', async () => {
		antworte({
			...STAND,
			plan: { ...PLAN, veroeffentlicht_am: '2027-05-20T10:00:00+02:00' },
			zeilen: ZEILEN,
			klassen: [],
			vorschlag: undefined
		});
		render(LmfPlan);
		// Erst wenn der Hinweis da ist, ist der Stand geladen — die Knöpfe stehen schon vorher.
		expect(await screen.findByTestId('lmf-plan-hinweis')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Plan speichern' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Veröffentlichen' })).toBeNull();
		expect(screen.getByTestId('lmf-plan-hinweis').textContent.trim()).toBe(
			'Veröffentlicht am 20.05.2027'
		);
		// Ohne Schüler in 09H1 (klassen leer): die Zeile sagt es.
		expect(screen.getByText('ohne Schüler')).toBeTruthy();
	});

	// Der Satz sagt, ob das Kollegium einen gespeicherten Plan sieht. Beim Vorschlag ist nichts
	// gespeichert, und woher seine Reihenfolge stammt, braucht dort niemand.
	it('zeigt beim Vorschlag nach der Regel keinen Satz', async () => {
		antworte(STAND);
		render(LmfPlan);
		expect(await screen.findByRole('button', { name: 'Plan speichern' })).toBeTruthy();
		expect(screen.queryByTestId('lmf-plan-hinweis')).toBeNull();
	});

	it('zeigt beim Vorschlag aus dem vergangenen Plan keinen Satz', async () => {
		antworte({ ...STAND, plan: PLAN, zeilen: ZEILEN, vorbei: true });
		render(LmfPlan);
		expect(await screen.findByRole('button', { name: 'Plan speichern' })).toBeTruthy();
		expect(screen.queryByTestId('lmf-plan-hinweis')).toBeNull();
	});
});

// Der Anker des Büchertauschs (Absprache vom 06.09.2026: „es endet immer am gleichen Tag —
// Donnerstags vor den Ferien zur vierten Stunde"): Ein neuer Plan kommt mit dem
// vorbelegten letzten Tag aus der Ferientabelle, die Vorschau schickt ihn als
// letzter_tag, und der Satz unter dem Rahmen nennt Ferien und gerechneten Beginn. Fehlt
// das Jahr in der Tabelle, sagt der Satz das und das Feld bleibt leer.
// Umschalten der Art: Der Ladepfad braucht dieselbe Sequenznummer wie die Vorschau
// (Rasterdurchgang 06.09.2026, Frage 6). Ohne sie gewann die zuletzt eintreffende
// Antwort — und das konnte die ÄLTERE sein: Der Kopf zeigte „Bücherausgabe", die Tabelle
// die Büchertausch-Zeilen, und „Plan speichern" schrieb sie nach ausgabe.
describe('LmfPlan: Art umschalten', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	/** Antwortet je Art — die Rückgabe erst, wenn `loesen()` gerufen wird. */
	function antworteVerzoegert() {
		/** @type {() => void} */
		let loesen = () => {};
		const rueckgabeKam = new Promise((r) => (loesen = /** @type {any} */ (r)));
		vi.mocked(apiFetch).mockImplementation(async (url, init) => {
			if (init?.method === 'PUT')
				return new Response(JSON.stringify({ zeilen: [], ausfaelle: [] }), { status: 200 });
			if (String(url).endsWith('/rueckgabe')) {
				await rueckgabeKam;
				return new Response(
					JSON.stringify({ ...STAND, plan: PLAN, zeilen: ZEILEN, vorschlag: undefined }),
					{ status: 200 }
				);
			}
			return new Response(JSON.stringify({ ...STAND, vorbei: false }), { status: 200 });
		});
		return () => loesen();
	}

	it('lässt die überholte Antwort nicht gewinnen', async () => {
		const loesen = antworteVerzoegert();
		render(LmfPlan);
		// Der Büchertausch lädt noch: keine Aktionen, kein Stand.
		expect(screen.queryByRole('button', { name: 'Plan speichern' })).toBeNull();
		await fireEvent.click(
			screen.getByRole('button', { name: 'Bücherausgabe nach den Sommerferien' })
		);
		expect(await screen.findByRole('button', { name: 'Plan speichern' })).toBeTruthy();
		// Jetzt trifft die alte Antwort ein — sie darf den Planer nicht mehr umschreiben.
		// Ausgespült wird großzügig: Die Antwort läuft durch mehrere Mikrotasks (await im
		// Mock, res.json(), der Effekt der Vorschau). Zu wenige Runden, und der Test sähe
		// die späte Schreibung gar nicht — grün, ohne etwas zu belegen.
		loesen();
		for (let i = 0; i < 20; i++) {
			await Promise.resolve();
			await tick();
		}
		// Die Ausgabe zeigt ihren Vorschlag ohne Satz; gewönne die alte Antwort, stünde dort
		// „Entwurf, noch nicht veröffentlicht.“
		expect(screen.getByRole('button', { name: 'Plan speichern' })).toBeTruthy();
		expect(screen.queryByTestId('lmf-plan-hinweis')).toBeNull();
	});
});

describe('LmfPlan: Anker am Ende des Büchertauschs', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	/** @param {any} stand @returns {any[]} die Körper der Vorschau-Aufrufe */
	function antworte(stand) {
		/** @type {any[]} */
		const gesendet = [];
		vi.mocked(apiFetch).mockImplementation(async (url, init) => {
			if (init?.method === 'PUT') {
				gesendet.push(JSON.parse(String(init.body)));
				return new Response(
					JSON.stringify({
						plan: { erster_tag: '2027-06-24', startstunde: 4 },
						zeilen: [{ datum: '2027-06-24', stunde: 4 }],
						ausfaelle: []
					}),
					{ status: 200 }
				);
			}
			return new Response(JSON.stringify(stand), { status: 200 });
		});
		return gesendet;
	}

	it('belegt den letzten Tag vor, schickt ihn als letzter_tag; den Beginn zeigt die erste Zeile', async () => {
		const gesendet = antworte({ ...STAND, vorschlag: { ...STAND.vorschlag, rahmen: RAHMEN } });
		render(LmfPlan);
		const feld = /** @type {HTMLInputElement} */ (await screen.findByLabelText(/^Letzter Tag/));
		expect(feld.value).toBe('24.06.2027');
		expect(screen.getByText('Ende am letzten Tag')).toBeTruthy();
		expect(screen.queryByLabelText(/^Erster Tag/)).toBeNull();
		await vi.waitFor(() => expect(gesendet.length).toBeGreaterThan(0));
		expect(gesendet[0].letzter_tag).toBe('2027-06-24');
		expect(gesendet[0].letzte_stunde).toBe(4);
		expect(gesendet[0].vorschau).toBe(true);
		// Jede Angabe einmal: Den Beginn zeigt die erste Zeile der Reihenfolge; über dem Raster
		// des Zeitraums steht kein Satz, solange die Sommerferien bekannt sind.
		const erste = () => screen.getByTestId('lmf-reihenfolge').querySelector('tbody tr');
		await vi.waitFor(() => expect(erste()?.textContent).toContain('24.06.2027'));
		expect(erste()?.textContent).toContain('4. Std.');
		expect(screen.queryByTestId('lmf-zeitraum-hinweis')).toBeNull();
	});

	it('nennt das fehlende Ferienjahr und lässt den Tag leer (Gegenprobe)', async () => {
		const gesendet = antworte({
			...STAND,
			sommerferien: { jahr: 2031, von: '', bis: '', bekannt: false },
			vorschlag: { ...STAND.vorschlag, rahmen: { ...RAHMEN, letzter_tag: '' } }
		});
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['edit_lmf_plan', 'manage_school_settings']
		});
		render(LmfPlan);
		const feld = /** @type {HTMLInputElement} */ (await screen.findByLabelText(/^Letzter Tag/));
		expect(feld.value).toBe('');
		// Der Satz zeigt auf die EINSTELLUNG, nicht auf ein Programm-Update: Genau das hat
		// Absprache vom 06.09.2026 an der Selbstprüfung beanstandet („eine Warnung, die nur ein
		// Entwickler beheben kann, ist für den Betreiber keine Abhilfe"). Der Planer sagte
		// bis zum Rasterdurchgang desselben Tages noch das Alte — und dieser Test hielt es
		// fest.
		const hinweis = screen.getByTestId('lmf-zeitraum-hinweis').textContent ?? '';
		expect(hinweis).toContain('Sommerferien 2031 sind noch nicht hinterlegt');
		expect(hinweis).toContain('Einstellungen → LUSD & Versetzung → Sommerferien');
		// Ohne Anker keine Vorschau und kein Speichern. Gewartet wird nach der einen Zahl
		// aus dem Dienst plus Luft — eine eigene Zahl hier hielte nach einer Änderung der
		// Entprellung nur noch zufällig, was dieser Test zu prüfen behauptet.
		await new Promise((r) => setTimeout(r, VORSCHAU_ENTPRELLUNG_MS + 150));
		expect(gesendet).toHaveLength(0);
		// Speichern bleibt bedienbar: Der Klick nennt den fehlenden Tag am Feld, führt dorthin und
		// schickt nichts (ARCHITEKTUR, „Felder und Eingabe“).
		await fireEvent.click(screen.getByRole('button', { name: 'Plan speichern' }));
		expect(screen.getByText('Bitte den letzten Tag eintragen')).toBeTruthy();
		expect(feld.getAttribute('aria-invalid')).toBe('true');
		await vi.waitFor(() => expect(document.activeElement).toBe(feld));
		expect(gesendet).toHaveLength(0);
	});

	// Wer die Einstellung nicht hat, liest statt des Wegs dorthin das Recht, das ihn öffnet; den
	// Tag von Hand setzen kann er weiter.
	it('nennt ohne das Recht der Einstellung das Recht statt des Wegs', async () => {
		antworte({
			...STAND,
			sommerferien: { jahr: 2031, von: '', bis: '', bekannt: false },
			vorschlag: { ...STAND.vorschlag, rahmen: { ...RAHMEN, letzter_tag: '' } }
		});
		authStore.currentUser = /** @type {any} */ ({
			rolle: 'mitarbeiter',
			permissions: ['edit_lmf_plan']
		});
		render(LmfPlan);
		await screen.findByLabelText(/^Letzter Tag/);
		const hinweis = screen.getByTestId('lmf-zeitraum-hinweis').textContent ?? '';
		expect(hinweis).toContain('Sommerferien 2031 sind noch nicht hinterlegt');
		expect(hinweis).toContain('Den letzten Tag hier von Hand setzen');
		expect(hinweis).toContain('braucht das Recht „Schule und Ausleihregeln einstellen“');
		expect(hinweis).not.toContain('Einstellungen →');
	});
});

// Wer eine Klasse aus dem Plan nimmt, findet sie unter „Noch nicht im Plan" wieder und
// speichert sie als ausgelassen. Die Reihenfolge meldete die Klasse früher, bevor sie aus der
// Zeile ging; der Planer sah sie dann noch im Plan, merkte nichts, und sie war aus beiden
// Listen verschwunden. Geprüft an der ganzen Seite, weil der Fehler zwischen Reihenfolge und
// Planer lag: Die Tests der Reihenfolge allein ersetzen den Planer durch eine Attrappe.
// Neue Klassen setzt der Planer beim Öffnen selbst ein; die Oberstufe holt ein Klick.
describe('LmfPlan: Klasse aus dem Plan nehmen und einplanen', () => {
	beforeEach(() => {
		vi.mocked(apiFetch).mockReset();
	});

	/** @param {string[][]} klassenJeZeile @param {string[]} [weitere] Klassen ohne Zeile
	 *  @param {string[]} [regel] davon die, die die Regel auslässt (beim Büchertausch die Oberstufe) */
	function zeigePlan(klassenJeZeile, weitere = [], regel = []) {
		const zeilen = klassenJeZeile.map((klassen, n) => ({
			position: n + 1,
			datum: '2027-06-28',
			stunde: n + 1,
			fest: false,
			klassen,
			vermerk: ''
		}));
		const stand = {
			...STAND,
			plan: PLAN,
			zeilen,
			klassen: [...klassenJeZeile.flat(), ...weitere],
			ausgelassen_regel: regel,
			vorschlag: undefined
		};
		vi.mocked(apiFetch).mockImplementation(async (url, init) => {
			if (init?.method === 'PUT')
				return new Response(JSON.stringify({ zeilen: [], ausfaelle: [] }), { status: 200 });
			return new Response(JSON.stringify(stand), { status: 200 });
		});
		render(LmfPlan);
	}

	const vorrat = () => screen.getByTestId('lmf-vorrat').textContent ?? '';

	it('über das Zeilenmenü: Die Klasse steht danach unter „Noch nicht im Plan"', async () => {
		zeigePlan([['09H1'], ['09H2']]);
		await fireEvent.click(await screen.findByLabelText('Aktionen Zeile 1'));
		await fireEvent.click(screen.getByRole('menuitem', { name: 'Klasse aus dem Plan nehmen' }));
		expect(vorrat()).toContain('09H1');
		expect(vorrat()).not.toContain('09H2');
	});

	it('über das × am Chip einer geteilten Stunde', async () => {
		zeigePlan([['09H1', '09H2']]);
		await fireEvent.click(await screen.findByRole('button', { name: '09H2 aus dem Plan nehmen' }));
		expect(vorrat()).toContain('09H2');
		expect(vorrat()).not.toContain('09H1');
	});

	it('über „Zeile entfernen": beide Klassen der Stunde', async () => {
		zeigePlan([['09H1', '09H2'], ['10R1']]);
		await fireEvent.click(await screen.findByLabelText('Aktionen Zeile 1'));
		await fireEvent.click(screen.getByRole('menuitem', { name: 'Zeile entfernen' }));
		expect(vorrat()).toContain('09H1');
		expect(vorrat()).toContain('09H2');
		expect(vorrat()).not.toContain('10R1');
	});

	// Nach dem LUSD-Import fehlten dem Plan Dutzende Klassen, und jede brauchte einen Klick. Der
	// Planer setzt sie selbst an ihren Platz; der Kopf sagt, dass sie noch nicht gespeichert sind.
	it('setzt neue Klassen beim Öffnen ein und sagt im Kopf, dass sie nicht gespeichert sind', async () => {
		zeigePlan([['09H1']], ['05G2', '07R1']);
		expect(await screen.findByLabelText('Aktionen Zeile 3')).toBeTruthy();
		expect(vorrat()).not.toContain('05G2');
		expect(vorrat()).not.toContain('07R1');
		expect(screen.getByTestId('lmf-plan-hinweis').textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'Entwurf, noch nicht veröffentlicht · 2 Klassen neu eingeplant, noch nicht gespeichert'
		);
	});

	it('lässt die Oberstufe draußen, bis „Oberstufe einplanen“ sie holt', async () => {
		zeigePlan([['09H1']], ['12A1'], ['12A1']);
		const knopf = await screen.findByRole('button', { name: 'Oberstufe einplanen' });
		expect(screen.queryByLabelText('Aktionen Zeile 2')).toBeNull();
		await fireEvent.click(knopf);
		expect(screen.getByLabelText('Aktionen Zeile 2')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Oberstufe einplanen' })).toBeNull();
		expect(screen.getByTestId('lmf-plan-hinweis').textContent).toContain(
			'Eine Klasse neu eingeplant'
		);
	});
});
