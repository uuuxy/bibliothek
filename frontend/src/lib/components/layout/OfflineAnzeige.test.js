import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render } from '@testing-library/svelte';

// Der Offline-Hinweis ist ein BAND und darf die Theke nicht anhalten.
//
// Anlass: der Stufe-1-Nachweis am echten Chrome (16.09.2026, OFFEN.md Abschnitt 2).
// Befund: „der balken ist so gross, dass ich nichts buchen kann". Der Block trug
// Riesenschrift und grosse Knoepfe und rief auch dann „bitte Sicherung speichern", wenn
// es gar nichts zu sichern gab — „0 Vorgaenge nur auf diesem Rechner".
//
// Bis dahin gab es zu dieser Datei KEINEN Test; keine Zusage war gegen ihre Form
// abgesichert. Die drei Lautstaerken stehen hier, weil sonst der naechste, der die
// Bedingung anfasst, wieder eine einzige daraus macht.

const sync = {
	wartendeAnzahl: 0,
	ohneNetz: false,
	gleichtAb: false,
	warteschlangeFehler: false,
	/** @type {{ status: number, grund: string } | null} */
	abgelehnt: null,
	exportiereWarteschlange: vi.fn(),
	importiereWarteschlange: vi.fn()
};

// Die Meldungen aus dem Nachbuchen haengen am selben Band (Schritt C, 16.09.2026).
const meldungen = {
	offen: 0,
	liste: [],
	laeuft: false,
	fehler: '',
	geoeffnet: false,
	auchQuittierte: false,
	oeffne: vi.fn(),
	schliesse: vi.fn(),
	lade: vi.fn(),
	quittiere: vi.fn()
};
// `buchen` steht für perform_actions, `wert` für jedes andere Recht.
const recht = { wert: true, buchen: true };
const anmeldung = { currentUser: { rolle: 'admin' }, isLoggedIn: true };
const sperre = { gesperrt: false };

vi.mock('../../stores/offlineSync.svelte.js', () => ({ offlineSync: sync }));
vi.mock('../../stores/nachbuchMeldungen.svelte.js', () => ({ nachbuchMeldungen: meldungen }));
vi.mock('../../menue.js', () => ({
	hatRecht: (/** @type {any} */ _, /** @type {string} */ r) =>
		r === 'perform_actions' ? recht.buchen : recht.wert
}));
vi.mock('../../stores/authStore.svelte.js', () => ({ authStore: anmeldung }));
vi.mock('../../stores/leerlaufSperre.svelte.js', () => ({ leerlaufSperre: sperre }));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

const { default: OfflineAnzeige } = await import('./OfflineAnzeige.svelte');
const { snackbars } = await import('../../stores/snackbars.svelte.js');

describe('Offline-Band', () => {
	beforeEach(() => {
		sync.wartendeAnzahl = 0;
		sync.ohneNetz = false;
		sync.gleichtAb = false;
		sync.warteschlangeFehler = false;
		sync.abgelehnt = null;
		meldungen.offen = 0;
		meldungen.geoeffnet = false;
		recht.wert = true;
		recht.buchen = true;
		anmeldung.isLoggedIn = true;
		sperre.gesperrt = false;
		vi.clearAllMocks();
	});

	it('ist kein Vollbild und liegt nicht über der Seite — es schiebt sie hinunter', () => {
		sync.ohneNetz = true;
		const screen = render(OfflineAnzeige, {});
		const band = screen.container.querySelector('div');
		expect(band).not.toBeNull();
		// `inset-0` waere ein Vollbild; `h-screen`/`min-h-screen` ebenso. `fixed` laege über dem
		// Scanfeld; das Band steht in der Spalte über der Anwendung (App.svelte) und schiebt sie.
		const klassen = band?.className ?? '';
		expect(klassen).not.toMatch(/inset-0|h-screen|min-h-screen|\bfixed\b/);
		expect(klassen).toContain('shrink-0');
	});

	it('ohne Netz und ohne offene Vorgaenge bleibt es leise', () => {
		sync.ohneNetz = true;
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('Scannen geht weiter');
		// Nichts zu sichern, also auch keine Aufforderung dazu und kein Knopf dafuer.
		expect(text).not.toContain('Sicherung speichern');
		expect(text).not.toMatch(/0 Vorgang/);
	});

	it('nennt offene Vorgaenge mit Zahl und bietet die Sicherung an', () => {
		sync.ohneNetz = true;
		sync.wartendeAnzahl = 3;
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('3 Vorgänge nur auf diesem Rechner');
		expect(text).toContain('Sicherung speichern');
		expect(text).toContain('Sicherung einspielen');
	});

	// Eingespieltes bucht der Abgleich unter dem nächsten Konto, das buchen darf. Ohne Anmeldung oder
	// ohne das Recht ließe sich so eine Rückgabe unterschieben; sichern bleibt jedem möglich.
	it('bietet das Einspielen nur an, wer an der Theke buchen darf', () => {
		sync.ohneNetz = true;
		sync.wartendeAnzahl = 3;
		recht.buchen = false;
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');

		expect(text).toContain('Sicherung speichern');
		expect(text).not.toContain('Sicherung einspielen');
		expect(screen.container.querySelector('input[type="file"]')).toBeNull();
	});

	it('wird laut, wenn die Warteschlange nicht lesbar ist — dann gehen Scans verloren', () => {
		sync.warteschlangeFehler = true;
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('NICHT gespeichert');
		expect(screen.container.querySelector('div')?.className).toContain('bg-error');
	});

	// Warten hilft nicht — und das Band muss es sagen.
	//
	// Fund vom 16.09.2026: Der Sync endete bei jeder Antwort ab 400 mit
	// einem schlichten Abbruch. Gedacht war das für 502/503; bei einer Antwort, die sich
	// von selbst nicht ändert (403, weil der gerade angemeldete Mensch nicht buchen darf),
	// lief der Versuch jede Minute ins Leere. Sichtbar war nur der Zähler, und der sagt
	// „noch nicht im System", nicht „geht so nicht mehr".
	it('sagt es, wenn die Vorgänge mit dieser Anmeldung nicht zu buchen sind', () => {
		sync.wartendeAnzahl = 4;
		sync.abgelehnt = { status: 403, grund: 'Keine Berechtigung für diese Aktion' };
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('darf an der Theke nicht buchen');
		expect(text).toContain('gespeichert');
		// Nicht die leise Fassung: Hier muss jemand etwas tun.
		expect(text).not.toContain('noch nicht im System');
		expect(screen.container.querySelector('div')?.className).toContain('bg-error');
	});

	// Ein Konto ohne Theken-Recht schickt die Warteschlange nicht ab, also lehnt auch niemand ab: Das
	// Band sagt von sich aus, wer weiterhelfen kann. Vor der Anmeldung steht noch nicht fest, wer kommt.
	it('sagt einem Konto ohne Theken-Recht, mit welcher Anmeldung es weitergeht', () => {
		sync.wartendeAnzahl = 2;
		recht.buchen = false;
		const angemeldet = render(OfflineAnzeige, {});
		const text = () => (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text()).toContain('2 Vorgänge warten, diese Anmeldung darf an der Theke nicht buchen');
		expect(text()).toContain('Bitte mit dem Bibliotheks-Konto anmelden');
		angemeldet.unmount();

		anmeldung.isLoggedIn = false;
		render(OfflineAnzeige, {});
		expect(text()).toContain('2 Vorgänge nur auf diesem Rechner, noch nicht im System');
	});

	// Beginnt das Programm gesperrt, sind die Rechte des Kontos noch nicht bekannt, und kein Klick
	// erreicht das Band (sperrSchild.js).
	it('hinter der Sperre sagt es nur, was wartet: kein falscher Rat, kein toter Knopf', () => {
		sperre.gesperrt = true;
		sync.ohneNetz = true;
		sync.wartendeAnzahl = 2;
		meldungen.offen = 1;
		for (const buchen of [false, true]) {
			recht.buchen = buchen;
			const { container, unmount } = render(OfflineAnzeige, {});
			const text = (container.textContent ?? '').replace(/\s+/g, ' ');
			expect(text).toContain('2 Vorgänge nur auf diesem Rechner, noch nicht im System');
			expect(text).not.toContain('sichern');
			expect(container.querySelectorAll('button')).toHaveLength(0);
			unmount();
		}
	});

	it('nennt eine andere Ablehnung, ohne den Menschen mit einer Zahl allein zu lassen', () => {
		sync.wartendeAnzahl = 1;
		sync.abgelehnt = { status: 400, grund: 'Höchstens 50 Einträge je Aufruf' };
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('1 Vorgang lässt sich nicht buchen: Höchstens 50 Einträge je Aufruf.');
		expect(text).toContain('Bibliothek verständigen');
	});

	// Ein Grund, der schon mit einem Punkt endet, bekommt keinen zweiten.
	it('setzt hinter einen Grund mit Punkt keinen zweiten', () => {
		sync.wartendeAnzahl = 2;
		sync.abgelehnt = { status: 400, grund: 'Die Anfrage ist zu groß. Bitte in Teilen senden.' };
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain(
			'2 Vorgänge lassen sich nicht buchen: Die Anfrage ist zu groß. Bitte in Teilen senden. Gespeichert'
		);
	});

	// Die Gegenprobe: Ein Server, der gleich wiederkommt, darf die Theke NICHT anschreien.
	it('bleibt bei 502 leise — dort hilft Warten', () => {
		sync.wartendeAnzahl = 2;
		sync.abgelehnt = null; // sendeBatch merkt sich 5xx bewusst nicht
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('noch nicht im System');
		expect(screen.container.querySelector('div')?.className).not.toContain('bg-error ');
	});

	it('meldet den ausgefallenen Herzschlag im selben Band statt in einer zweiten Schicht', () => {
		// Bis zum 16.09.2026 legte App.svelte dafuer ein eigenes Vollbild darueber.
		const screen = render(OfflineAnzeige, { verbindungVerloren: true });
		expect(screen.container.textContent ?? '').toContain('Keine Verbindung');
	});

	it('nennt die Sicherung, die sich nicht übernehmen ließ, und schweigt ohne Fehler', async () => {
		sync.ohneNetz = true;
		sync.wartendeAnzahl = 2;
		const { container } = render(OfflineAnzeige);
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		const waehle = (/** @type {string} */ name) =>
			fireEvent.change(feld, { target: { files: [new File(['x'], name)] } });

		sync.importiereWarteschlange.mockResolvedValueOnce(3);
		await waehle('gut.json');
		await vi.waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				'3 Vorgänge aus 1 Datei übernommen. Die Übertragung läuft.',
				'success'
			)
		);
		expect(snackbars.addToast).not.toHaveBeenCalledWith(expect.anything(), 'error');

		sync.importiereWarteschlange.mockRejectedValueOnce(new Error('kaputt'));
		await waehle('schlecht.json');
		await vi.waitFor(() =>
			expect(snackbars.addToast).toHaveBeenCalledWith(
				expect.stringContaining('schlecht.json'),
				'error'
			)
		);
	});

	it('sagt nichts zu einer Sicherung ohne Vorgänge', async () => {
		sync.wartendeAnzahl = 1;
		vi.mocked(snackbars.addToast).mockClear();
		sync.importiereWarteschlange.mockResolvedValueOnce(0);
		const { container } = render(OfflineAnzeige, {});
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		await fireEvent.change(feld, { target: { files: [new File(['{}'], 'leer.json')] } });
		await new Promise((r) => setTimeout(r, 0));
		expect(snackbars.addToast).not.toHaveBeenCalled();
	});

	// Zwei Meldungen hintereinander: Die zweite ersetzt die erste, und was ankam, erführe niemand.
	it('sagt in einer Meldung, was ankam und welche Datei scheiterte', async () => {
		sync.wartendeAnzahl = 1;
		vi.mocked(snackbars.addToast).mockClear();
		sync.importiereWarteschlange.mockResolvedValueOnce(3);
		sync.importiereWarteschlange.mockRejectedValueOnce(new Error('kaputt'));
		const { container } = render(OfflineAnzeige, {});
		const feld = /** @type {HTMLInputElement} */ (container.querySelector('input[type="file"]'));
		Object.defineProperty(feld, 'files', {
			value: [new File(['{}'], 'gut.json'), new File(['x'], 'schlecht.json')]
		});
		await fireEvent.change(feld);
		await vi.waitFor(() => expect(snackbars.addToast).toHaveBeenCalled());
		expect(snackbars.addToast).toHaveBeenCalledOnce();
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'3 Vorgänge aus 1 Datei übernommen. Die Übertragung läuft. schlecht.json: kaputt.',
			'error'
		);
	});

	it('zeigt gar nichts, wenn alles in Ordnung ist', () => {
		const screen = render(OfflineAnzeige, {});
		expect(screen.container.querySelector('div')).toBeNull();
	});

	// Schritt C: Was beim Nachbuchen nicht durchging, muss jemand sehen. Die Zeilen nennen
	// Ausleiher und Klasse — deshalb die Liste nur mit `view_students`, die ZAHL fuer jede
	// Theken-Rolle. Ein Helfer sieht also, dass etwas offen ist, und holt jemanden.
	it('zeigt offene Meldungen aus dem Nachbuchen, auch wenn sonst nichts anliegt', () => {
		meldungen.offen = 2;
		const screen = render(OfflineAnzeige, {});
		// Der Quelltext bricht den Satz um; gelesen wird er als eine Zeile.
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');

		expect(text).toContain('2 Buchungen aus dem Nachbuchen brauchen einen Blick');
		expect(screen.getByText(/2 Meldungen/)).not.toBeNull();
	});

	it('bietet einem Helfer keinen Knopf, sondern den Hinweis', () => {
		meldungen.offen = 1;
		recht.wert = false;
		const screen = render(OfflineAnzeige, {});
		const text = (screen.container.textContent ?? '').replace(/\s+/g, ' ');

		expect(text).toContain('1 Buchung aus dem Nachbuchen braucht einen Blick');
		expect(text).toContain('Bitte die Bibliothek ansprechen');
		expect(screen.queryByText(/\d+ Meldung/)).toBeNull();
	});

	// Die Liste ist noch offen, das Band hat nichts mehr zu sagen: „Keine Verbindung" wäre falsch.
	it('bleibt still, wenn in der offenen Liste die letzte Meldung erledigt ist', () => {
		meldungen.geoeffnet = true;
		const screen = render(OfflineAnzeige, {});
		expect(screen.queryByText(/Keine Verbindung/)).toBeNull();
		expect(screen.queryByRole('status')).toBeNull();
	});

	it('bleibt still, wenn nichts offen ist und die Verbindung steht', () => {
		const screen = render(OfflineAnzeige, {});
		expect(screen.container.querySelector('div')).toBeNull();
	});
});
