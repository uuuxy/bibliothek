import { describe, it, expect } from 'vitest';
import { ALLE_KATEGORIE_RECHTE } from './components/einstellungen/kategorien.js';
import { DRUCK_CENTER_REITER } from './components/etiketten/druckCenterReiter.js';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { ANFRAGEN_RECHTE, ANFRAGEN_REITER } from './components/anfragen/anfragenReiter.js';
import { rechteBeschreibungen } from './components/benutzer/rechteKategorien.js';
import { BERICHTE_REITER } from './components/berichte/berichteReiter.js';
import { SYSTEM_LOGS_REITER } from './components/system/systemLogsReiter.js';
import { SYSTEMATIK_RECHTE, SYSTEMATIK_REITER } from './components/systematik/systematikReiter.js';
import {
	darfSehen,
	erlaubteBildschirme,
	hatRecht,
	menueGruppen,
	bildschirmGesperrt
} from './menue.js';

/**
 * Liest die geseedeten Rechte einer Rolle aus internal/db/rechte_vorgabe.go.
 *
 * Warum aus der Datei statt als Literal hier: Der Kollegiums-Test unten stand bis zum
 * 10.08.2026 auf `permissions: []` — einem Konto, das es nicht gibt. Er war grün, während
 * ein echtes Kollegiums-Konto 10 von 15 Menüpunkten sah (Schülerdatei, Mahnwesen,
 * System-Logs, Einstellungen). Ein Rechte-Literal im Test misst nur sich selbst; die
 * Vorgabe steht in rechte_vorgabe.go, also muss sie von dort kommen.
 *
 * @param {string} rolle GROSS geschrieben, wie in role_permissions
 * @returns {string[]}
 */
function geseedeteRechte(rolle) {
	// Aufwärts suchen statt relativ zu import.meta.url: Vitest transformiert die Datei,
	// import.meta.url trägt dort ein http-Schema und readFileSync lehnt es ab.
	let verzeichnis = process.cwd();
	while (!existsSync(resolve(verzeichnis, 'internal/db/rechte_vorgabe.go'))) {
		const eltern = dirname(verzeichnis);
		if (eltern === verzeichnis) throw new Error('internal/db/rechte_vorgabe.go nicht gefunden');
		verzeichnis = eltern;
	}

	const seed = readFileSync(resolve(verzeichnis, 'internal/db/rechte_vorgabe.go'), 'utf8');
	const zeilen = [...seed.matchAll(/\{"([A-Z]+)",\s*"(\w+)",\s*(true|false)\}/g)];

	// Ohne diesen Riegel prüft der Test nichts mehr, sobald sich die Schreibweise in
	// rechte_vorgabe.go ändert: Die leere Liste ergäbe „sieht nur sein Portal" — grün aus dem
	// falschen Grund, genau der Fehler, den dieser Test ablösen soll.
	const dieserRolle = zeilen.filter(([, r]) => r === rolle);
	if (dieserRolle.length === 0) {
		throw new Error(
			`Keine Vorgaben für Rolle ${rolle} in internal/db/rechte_vorgabe.go gefunden — das Muster passt nicht mehr.`
		);
	}

	return dieserRolle.filter(([, , , erlaubt]) => erlaubt === 'true').map(([, , recht]) => recht);
}

/**
 * Die Sichtbarkeitsregeln der Navigation — hier stand ein Widerspruch zwischen
 * Oberfläche und Rechtelage.
 *
 * Das Backend hat den Admin-Vorrang fest eingebaut („Admins dürfen immer",
 * internal/api/tuer/rechte.go). Im Menü stand die Portal-Ausnahme aber ÜBER dem
 * Admin-Vorrang. Ergebnis: Ein Admin durfte die Klassensatz-Reservierung aufrufen, sah
 * den Menüpunkt aber nicht — und fand die Funktion deshalb schlicht nicht. Genau so ist
 * es passiert (Absprache vom 09.08.2026: „Klassensatz reservieren wo und wie?").
 *
 * Deshalb prüft der erste Test nicht eine Regel, sondern die Zusage: Der Admin sieht
 * ALLES, ausnahmslos.
 */
const admin = { rolle: 'admin' };
const kollegium = { rolle: 'kollegium', permissions: geseedeteRechte('KOLLEGIUM') };
const helfer = { rolle: 'helfer', permissions: geseedeteRechte('HELFER') };

/** Alle Menüpunkte flach, unabhängig von der Gruppierung. */
const allePunkte = menueGruppen.flatMap((g) => g.items);

describe('Menü-Sichtbarkeit', () => {
	it('zeigt dem Admin ausnahmslos jeden Menüpunkt', () => {
		const unsichtbar = allePunkte.filter((item) => !darfSehen(item, admin)).map((i) => i.id);

		expect(
			unsichtbar,
			`Diese Punkte sieht der Admin nicht. Das Backend lässt ihn überall hinein — eine\n` +
				`Ausnahme im Menü macht die Funktion damit nur unauffindbar, nicht sicherer:\n  ${unsichtbar.join('\n  ')}`
		).toEqual([]);
	});

	it('zeigt dem Kollegium nur sein Portal und die Hilfe', () => {
		const sichtbar = allePunkte.filter((item) => darfSehen(item, kollegium)).map((i) => i.id);
		expect(
			sichtbar,
			`Eine Lehrkraft meldet sich an, um einen Klassensatz zu reservieren — mehr ist der\n` +
				`Zweck der Rolle nicht. Diese Punkte sieht sie zusätzlich:\n  ` +
				`${sichtbar.filter((id) => !['kollegium_portal', 'hilfe'].includes(id)).join('\n  ')}`
		).toEqual(['kollegium_portal', 'hilfe']);
	});

	// Nimmt jemand einer Rolle alle Rechte, bleibt die Hilfe; ohne sie stünde nichts in der Leiste
	// (OFFEN 5.230).
	it('zeigt einem Konto ganz ohne Recht die Hilfe', () => {
		const ohne = { rolle: 'helfer', permissions: [] };
		expect([...erlaubteBildschirme(ohne)]).toEqual(['hilfe']);
		expect(erlaubteBildschirme(null).size, 'abgemeldet').toBe(0);
	});

	it('öffnet die Einstellungen mit jedem Recht, das eine Kategorie darin öffnet', () => {
		// Bis 24.08.2026 hing „Einstellungen" an manage_users PLUS roles: ['admin'], dann
		// kurz an manage_settings allein. Beides ließ Rechte ohne Tür zurück: Ein
		// Mitarbeiter hat ab Werk import_students, sah aber nie den LUSD-Import, weil der
		// Menüpunkt ein anderes Recht verlangte als die Kategorie dahinter.
		const settings = allePunkte.find((i) => i.id === 'settings');
		if (!settings) throw new Error('Menüpunkt settings fehlt — Test läuft ins Leere');

		for (const rolle of ['kollegium', 'mitarbeiter', 'helfer']) {
			expect(darfSehen(settings, { rolle, permissions: ['manage_users'] }), rolle).toBe(false);
			expect(darfSehen(settings, { rolle, permissions: ['view_students'] }), rolle).toBe(false);
			for (const recht of ['manage_settings', 'manage_school_settings', 'assign_class_teachers']) {
				expect(darfSehen(settings, { rolle, permissions: [recht] }), `${rolle} ${recht}`).toBe(
					true
				);
			}
			expect(darfSehen(settings, { rolle, permissions: ['import_students'] }), rolle).toBe(true);
			expect(darfSehen(settings, { rolle, permissions: ['import_export_books'] }), rolle).toBe(
				true
			);
			expect(darfSehen(settings, { rolle, permissions: ['edit_lmf_plan'] }), rolle).toBe(true);
			// Inventur und Bücher öffnen keine Kategorie mehr: Datenverwaltung und LMF-Aktionen
			// haben eigene Rechte, damit Mitarbeiter „System“ nicht sehen.
			expect(darfSehen(settings, { rolle, permissions: ['manage_inventory'] }), rolle).toBe(false);
			expect(darfSehen(settings, { rolle, permissions: ['extend_loans'] }), rolle).toBe(false);
		}
		expect(darfSehen(settings, admin)).toBe(true);
	});

	it('hängt Abgänger unter Verwaltung an view_graduates und den Schuljahreswechsel unter System an edit_lmf_plan', () => {
		// Absprache vom 05.09.2026 abends: Unter Verwaltung steht nur „Abgänger"; der LMF-Plan
		// heißt im System-Menü „Schuljahreswechsel"; der LUSD-Import bleibt eine
		// Einstellungs-Kategorie. Eine Sammelseite mit drei Reitern unter Verwaltung gab es
		// für einen Abend — sie hat nicht getragen.
		const gruppe = (/** @type {string} */ id) =>
			menueGruppen.find((g) => g.items.some((i) => i.id === id))?.name;
		expect(gruppe('graduates')).toBe('Verwaltung');
		expect(gruppe('schuljahr')).toBe('System');
		const abgaenger = allePunkte.find((i) => i.id === 'graduates');
		const schuljahr = allePunkte.find((i) => i.id === 'schuljahr');
		if (!abgaenger || !schuljahr) throw new Error('Menüpunkt fehlt — Test läuft ins Leere');
		expect(darfSehen(abgaenger, { rolle: 'mitarbeiter', permissions: ['view_graduates'] })).toBe(
			true
		);
		expect(darfSehen(abgaenger, { rolle: 'mitarbeiter', permissions: ['edit_books'] })).toBe(false);
		expect(darfSehen(schuljahr, { rolle: 'mitarbeiter', permissions: ['edit_lmf_plan'] })).toBe(
			true
		);
		// Bücher pflegen öffnet den Plan nicht: Er hat ein eigenes Recht.
		expect(darfSehen(schuljahr, { rolle: 'mitarbeiter', permissions: ['edit_books'] })).toBe(false);
		expect(darfSehen(schuljahr, { rolle: 'mitarbeiter', permissions: ['view_graduates'] })).toBe(
			false
		);
		expect(darfSehen(schuljahr, { rolle: 'kollegium', permissions: ['create_reservations'] })).toBe(
			false
		);
	});

	it('stellt „Systematik & Schlagworte“ unter System an die Rechte der Pflege', () => {
		// Die Listen darin sind zum Pflegen da; ihre Türen verlangen edit_systematik oder edit_keywords.
		// Wer Bücher nur ansehen oder bearbeiten darf, findet sie über „Suche & Filter“ und hat den
		// Punkt nicht im Menü.
		const system = menueGruppen.find((g) => g.name === 'System');
		const punkt = system?.items.find((i) => i.id === 'systematik');
		if (!punkt) throw new Error('Menüpunkt systematik fehlt — Test läuft ins Leere');
		expect(punkt.label).toBe('Systematik & Schlagworte');
		expect(darfSehen(punkt, { rolle: 'mitarbeiter', permissions: ['edit_systematik'] })).toBe(true);
		expect(darfSehen(punkt, { rolle: 'mitarbeiter', permissions: ['edit_keywords'] })).toBe(true);
		expect(darfSehen(punkt, { rolle: 'mitarbeiter', permissions: ['edit_books'] })).toBe(false);
		expect(darfSehen(punkt, { rolle: 'mitarbeiter', permissions: ['view_books'] })).toBe(false);
		expect(darfSehen(punkt, helfer), 'Helfer').toBe(false);
		expect(bildschirmGesperrt('systematik', erlaubteBildschirme(helfer))).toBe(true);
		// Jeder Reiter braucht eines der Rechte, die den Punkt öffnen: keiner ohne Tür.
		const ohneTuer = SYSTEMATIK_REITER.filter(
			(r) => !r.rechte.some((recht) => SYSTEMATIK_RECHTE.includes(recht))
		);
		expect(ohneTuer.map((r) => r.id)).toEqual([]);
	});

	it('öffnet „System-Logs“ mit jedem der drei Rechte, und jedes zeigt sein Protokoll', () => {
		// Hing der Punkt am Recht des ersten Reiters, hatte die Theken-Auskunft allein keine Tür.
		const logs = allePunkte.find((i) => i.id === 'system-logs');
		if (!logs) throw new Error('Menüpunkt system-logs fehlt — Test läuft ins Leere');
		expect(SYSTEM_LOGS_REITER.map((r) => [r.id, r.recht])).toEqual([
			['system', 'audit_logs'],
			['admin', 'view_admin_log'],
			['thekenauskunft', 'audit_details']
		]);
		for (const { recht } of SYSTEM_LOGS_REITER) {
			expect(darfSehen(logs, { rolle: 'mitarbeiter', permissions: [recht] }), recht).toBe(true);
		}
		expect(darfSehen(logs, { rolle: 'mitarbeiter', permissions: ['manage_users'] })).toBe(false);
	});

	it('nennt am Menüpunkt „Einstellungen" genau die Rechte der Kategorien', () => {
		// Zwei Listen, die dasselbe meinen: die Türliste am Menüpunkt und die Rechte in
		// kategorien.js. Laufen sie auseinander, gibt es entweder ein Recht ohne Tür
		// (Kategorie sichtbar, Menüpunkt nicht) oder eine Tür ins Leere.
		const settings = allePunkte.find((i) => i.id === 'settings');
		if (!settings) throw new Error('Menüpunkt settings fehlt — Test läuft ins Leere');
		expect([...(settings.permissions ?? [])].sort()).toEqual([...ALLE_KATEGORIE_RECHTE].sort());
	});
	it('zeigt das Druck-Center genau dann, wenn einer seiner Reiter aufgeht', () => {
		// Hing der Punkt an view_students, erreichte wer nur Bücher pflegt die Buch-Etiketten
		// nicht. Ein Reiter braucht jedes seiner Rechte, der Punkt ist sichtbar, sobald einer
		// aufgeht: über alle Verteilungen der beteiligten Rechte geprüft.
		const druck = allePunkte.find((i) => i.id === 'druck-center');
		if (!druck) throw new Error('Menüpunkt druck-center fehlt — Test läuft ins Leere');
		const beteiligt = [...new Set(DRUCK_CENTER_REITER.flatMap((r) => r.rechte))];
		expect(beteiligt.length, 'die Reiter nennen kaum Rechte').toBeGreaterThan(2);
		/** @type {string[][]} */
		const verteilungen = beteiligt.reduce(
			(alle, recht) => [...alle, ...alle.map((m) => [...m, recht])],
			/** @type {string[][]} */ ([[]])
		);
		for (const rechte of verteilungen) {
			const reiterAuf = DRUCK_CENTER_REITER.some((r) => r.rechte.every((x) => rechte.includes(x)));
			const nutzer = { rolle: 'mitarbeiter', permissions: rechte };
			expect(darfSehen(druck, nutzer), rechte.join(', ') || 'ohne Recht').toBe(reiterAuf);
		}
		// Der Helfer ab Werk hat view_books, aber keinen Reiter: Er sieht den Punkt nicht.
		expect(darfSehen(druck, helfer)).toBe(false);
	});
	it('öffnet das Portal für jede Rolle mit create_reservations — und nur für die', () => {
		// „Mein Portal" hängt am Recht, nicht an der Rolle. Mitarbeiter und Helfer haben es ab Werk
		// nicht; gibt der Admin es ihnen, etwa einer Lehrkraft, die in der Bibliothek mitarbeitet,
		// sehen sie das Portal.
		const portal = allePunkte.find((i) => i.id === 'kollegium_portal');
		// Kein expect(...).toBeTruthy(): Das verengt den Typ nicht, und ohne den Punkt
		// prüfte der Test unten stillschweigend gegen undefined.
		if (!portal) throw new Error('Menüpunkt kollegium_portal fehlt — Test läuft ins Leere');
		expect(darfSehen(portal, helfer)).toBe(false);
		expect(
			darfSehen(portal, { rolle: 'mitarbeiter', permissions: geseedeteRechte('MITARBEITER') })
		).toBe(false);
		expect(darfSehen(portal, { rolle: 'mitarbeiter', permissions: ['create_reservations'] })).toBe(
			true
		);
		expect(darfSehen(portal, { rolle: 'mitarbeiter', permissions: ['view_books'] })).toBe(false);
		expect(darfSehen(portal, { rolle: 'helfer', permissions: ['create_reservations'] })).toBe(true);
	});

	it('sperrt auch die Unteransichten, die keinen Menüpunkt haben', () => {
		// Buchakte und Statistik-Detail haben keinen eigenen Menüeintrag und waren deshalb
		// von der Router-Prüfung ausgenommen — per URL-Zeile standen sie jedem angemeldeten
		// Benutzer offen. Sie erben jetzt die Regel ihrer Elternansicht.
		const erlaubtKollegium = erlaubteBildschirme(kollegium);
		expect(bildschirmGesperrt('book_detail', erlaubtKollegium), 'book_detail').toBe(true);
		expect(bildschirmGesperrt('stats_detail', erlaubtKollegium), 'stats_detail').toBe(true);

		// Und bleiben offen, wo die Elternansicht offen ist — sonst wäre jeder Sprung in
		// eine Buchakte ein Rauswurf.
		const erlaubtAdmin = erlaubteBildschirme(admin);
		expect(bildschirmGesperrt('book_detail', erlaubtAdmin), 'book_detail/admin').toBe(false);
		expect(bildschirmGesperrt('stats_detail', erlaubtAdmin), 'stats_detail/admin').toBe(false);

		// Der Helfer darf den Katalog (view_books), aber keine Statistiken.
		const erlaubtHelfer = erlaubteBildschirme(helfer);
		expect(bildschirmGesperrt('book_detail', erlaubtHelfer), 'book_detail/helfer').toBe(false);
		expect(bildschirmGesperrt('stats_detail', erlaubtHelfer), 'stats_detail/helfer').toBe(true);
	});

	it('stellt „Berichte“ samt Statistiken ans Ende von „Verwaltung“, nicht in den System-Topf', () => {
		// „System“ ist beim Laden zugeklappt (Seitenleiste.svelte): Wer einen Nachweis oder eine Zahl
		// suchte, sähe nichts und müsste eine Gruppe aufklappen, deren Name nichts davon nennt.
		const verwaltung = menueGruppen.find((g) => g.name === 'Verwaltung');
		expect(verwaltung?.items.at(-1)?.id).toBe('berichte');
		// Die Statistiken sind ein Reiter von „Berichte“ und kein eigener Punkt mehr.
		expect(allePunkte.find((i) => i.label === 'Statistiken')).toBeUndefined();
		const berichte = /** @type {any} */ (allePunkte.find((i) => i.id === 'berichte'));
		expect(darfSehen(berichte, { rolle: 'mitarbeiter', permissions: ['view_stats'] })).toBe(true);
		// Eine Überschrift „Berichte“ über dem Punkt „Berichte“ wären zwei Orte mit einem Namen.
		expect(menueGruppen.filter((g) => g.name === 'Berichte')).toEqual([]);
		expect(allePunkte.filter((i) => i.label === 'Berichte')).toHaveLength(1);
	});

	it('zeigt „Berichte“ genau dann, wenn einer seiner Reiter aufgeht', () => {
		// Die Nachweise hängen an view_stock_books wie ihre sechs Routen (internal/api/routen_katalog.go),
		// die Bestellberichte an view_orders, die Statistiken an view_stats wie ihre: über die
		// Verteilungen der drei Rechte geprüft.
		const berichte = allePunkte.find((i) => i.id === 'berichte');
		if (!berichte) throw new Error('Menüpunkt berichte fehlt — Test läuft ins Leere');
		expect(BERICHTE_REITER.map((r) => [r.id, r.recht])).toEqual([
			['zugangsbuch', 'view_stock_books'],
			['abgangsbuch', 'view_stock_books'],
			['schulbuchbestand', 'view_stock_books'],
			['bestellberichte', 'view_orders'],
			['statistiken', 'view_stats']
		]);
		for (const rechte of [
			[],
			['view_books'],
			['view_stock_books'],
			['view_orders'],
			['view_stats'],
			['view_stock_books', 'view_orders'],
			['view_stock_books', 'view_orders', 'view_stats']
		]) {
			const reiterAuf = BERICHTE_REITER.some((r) => rechte.includes(r.recht));
			const nutzer = { rolle: 'mitarbeiter', permissions: rechte };
			expect(darfSehen(berichte, nutzer), rechte.join(', ') || 'ohne Recht').toBe(reiterAuf);
		}
		// Der Helfer ab Werk hat view_stock_books und nicht view_orders: Er hat den Bestandsnachweis.
		expect(darfSehen(berichte, helfer), 'Helfer').toBe(true);
		expect(hatRecht(helfer, 'view_orders'), 'Helfer ohne Bestellberichte').toBe(false);
		expect(darfSehen(berichte, kollegium), 'Kollegium').toBe(false);
	});

	it('zeigt „Anfragen“ genau dann, wenn einer seiner Reiter aufgeht', () => {
		// Jeder Reiter hängt am Recht seiner Routen (internal/api/routen_katalog.go): Wer nur eine der
		// Listen abarbeitet, erreicht sie ohne die anderen und ohne die Bestellungen.
		const anfragen = allePunkte.find((i) => i.id === 'anfragen');
		if (!anfragen) throw new Error('Menüpunkt anfragen fehlt — Test läuft ins Leere');
		expect(ANFRAGEN_REITER.map((r) => [r.id, r.recht])).toEqual([
			['vormerkungen', 'manage_vormerkungen'],
			['klassensaetze', 'handle_requests'],
			['meldungen', 'handle_reports']
		]);
		for (const rechte of [
			[],
			['perform_actions'],
			['view_orders', 'create_orders'],
			['manage_vormerkungen'],
			['handle_requests'],
			['handle_reports'],
			['manage_vormerkungen', 'handle_reports']
		]) {
			const reiterAuf = ANFRAGEN_REITER.some((r) => rechte.includes(r.recht));
			const nutzer = { rolle: 'mitarbeiter', permissions: rechte };
			expect(darfSehen(anfragen, nutzer), rechte.join(', ') || 'ohne Recht').toBe(reiterAuf);
		}
		expect(darfSehen(anfragen, helfer), 'Helfer').toBe(false);
		expect(darfSehen(anfragen, kollegium), 'Kollegium').toBe(false);
	});

	it('hat auf „Benutzer & Rechte“ eine eigene Überschrift mit genau seinen Rechten', () => {
		// Name, Zeichen und Reihenfolge wie im Menü und an den Reitern: So findet, wer die Rechte
		// vergibt, zu einem Menüpunkt den passenden Schalter.
		const punkt = allePunkte.find((i) => i.id === 'anfragen');
		const gruppe = rechteBeschreibungen.find((g) => g.category === punkt?.label);
		expect(gruppe?.icon).toBe(punkt?.icon);
		expect(gruppe?.items.map((i) => i.key)).toEqual(ANFRAGEN_RECHTE);
	});

	it('steht gleich unter „Ausleihe“, die Bestellungen hängen an ihrem eigenen Recht', () => {
		const theke = menueGruppen.find((g) => g.name === 'Theke');
		expect(theke?.items.map((i) => i.label)).toEqual(['Ausleihe', 'Anfragen']);
		const bestellungen = allePunkte.find((i) => i.id === 'orders');
		if (!bestellungen) throw new Error('Menüpunkt orders fehlt — Test läuft ins Leere');
		/** @param {string[]} permissions */
		const darf = (permissions) => darfSehen(bestellungen, { rolle: 'mitarbeiter', permissions });
		expect(darf(['view_orders'])).toBe(true);
		expect(darf([...ANFRAGEN_RECHTE, 'create_orders'])).toBe(false);
	});

	it('führt die Bestellberichte an EINER Stelle: unter „Berichte“, nicht zusätzlich im Bestellwesen', () => {
		// M3 zu Reitern: „As a set, all tabs are unified by a shared topic" (Tabs, Guidelines). Die
		// Leiste im Bestellwesen trägt das Etikett „Bereiche des Bestellwesens"; ein Berichtsreiter
		// darin hätte kein gemeinsames Thema mit Bestellen, Wareneingang und Historie, und zwei Türen
		// zur selben Ansicht kennen nicht dieselben Regeln.
		let verzeichnis = process.cwd();
		while (
			!existsSync(resolve(verzeichnis, 'src/lib/components/bestellungen/Bestellwesen.svelte'))
		) {
			const eltern = dirname(verzeichnis);
			if (eltern === verzeichnis) throw new Error('Bestellwesen.svelte nicht gefunden');
			verzeichnis = eltern;
		}
		const quelle = readFileSync(
			resolve(verzeichnis, 'src/lib/components/bestellungen/Bestellwesen.svelte'),
			'utf8'
		);

		// Nicht-leer-Garantie: Ohne sie wäre der Test auch dann grün, wenn die Reiterliste
		// ganz verschwindet und die Muster unten ins Leere greifen.
		expect(quelle).toMatch(/id: 'wareneingang'/);
		expect(quelle).toMatch(/id: 'historie'/);

		expect(quelle).not.toMatch(/id: 'berichte'/);
		expect(quelle).not.toMatch(/BestellBerichte/);
		expect(allePunkte.filter((i) => i.id === 'bestellberichte')).toEqual([]);
	});

	it('lässt ohne Anmeldung nichts durch', () => {
		expect(allePunkte.every((item) => darfSehen(item, null))).toBe(false);
		expect(allePunkte.some((item) => darfSehen(item, null))).toBe(false);
	});
});

// Ohne perform_actions lehnte der Server jeden Scan an der Theke ab, und nur dort geht sie auf.
describe('Die Theke hängt am Recht ihrer Tür', () => {
	const theke = menueGruppen.flatMap((g) => g.items).find((i) => i.id === 'kiosk');

	it('öffnet nur mit perform_actions', () => {
		const ohne = { rolle: 'mitarbeiter', permissions: ['view_books', 'view_students'] };
		const mit = { rolle: 'helfer', permissions: ['perform_actions', 'view_books'] };
		expect(darfSehen(/** @type {any} */ (theke), ohne)).toBe(false);
		expect(darfSehen(/** @type {any} */ (theke), mit)).toBe(true);
		expect(bildschirmGesperrt('kiosk', erlaubteBildschirme(ohne))).toBe(true);
		expect(bildschirmGesperrt('kiosk', erlaubteBildschirme(mit))).toBe(false);
	});

	it('führt ein Konto ohne das Recht auf seinen ersten Bildschirm', () => {
		const erlaubt = erlaubteBildschirme({ rolle: 'mitarbeiter', permissions: ['view_books'] });
		expect([...erlaubt][0]).toBe('media_catalog');
	});
});
