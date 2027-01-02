import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { repoFrontend } from '../../hygiene-quellen.js';
import { ICON_NAMEN } from '../ui/iconNamen.js';
import { rechteBeschreibungen } from '../benutzer/rechteKategorien.js';
import { darfSehen, menueGruppen } from '../../menue.js';
import { KAPITEL, darf, liesKapitel, sichtbareKapitel, textTeile } from './hilfeInhalt.js';
import { sucheBlaetter } from './hilfeSuche.js';
import strecken from './strecken.json';
import felder from './felder.json';
import bildmasse from './bildmasse.json';

const blaetter = KAPITEL.flatMap((k) => k.blaetter);
const RECHTE = rechteBeschreibungen.flatMap((g) => g.items.map((i) => i.key));
const admin = { rolle: 'admin' };

/** Die Rechte einer Rolle ab Werk, aus der Vorgabe des Servers. @param {string} rolle */
function abWerk(rolle) {
	const go = readFileSync(resolve(repoFrontend, '../internal/db/rechte_vorgabe.go'), 'utf8');
	const rechte = [...go.matchAll(/\{"([A-Z]+)",\s*"(\w+)",\s*true\}/g)]
		.filter(([, r]) => r === rolle)
		.map(([, , recht]) => recht);
	if (rechte.length === 0) throw new Error(`Keine Vorgaben für ${rolle} gefunden`);
	return { rolle: rolle.toLowerCase(), permissions: rechte };
}

/** @param {any} benutzer */
const titel = (benutzer) =>
	sichtbareKapitel(benutzer).flatMap((k) => k.blaetter.map((b) => b.titel));

describe('Inhalt der Hilfe', () => {
	it('liest jedes Kapitel mit allen Blättern', () => {
		expect(KAPITEL.map((k) => [k.id, k.blaetter.length])).toEqual([
			['start', 9],
			['suchen', 10],
			['kiosk', 20],
			['anfragen', 4],
			['media_catalog', 18],
			['druck-center', 4],
			['schulklassen', 3],
			['students_dir', 17],
			['mahnwesen', 6],
			['graduates', 2],
			['orders', 6],
			['inventory', 5],
			['berichte', 7],
			['system-logs', 3],
			['schuljahr', 5],
			['systematik', 3],
			['berechtigungen', 4],
			['settings', 17],
			['kollegium_portal', 6],
			['schuelerkonto', 5],
			['ohne', 2],
			['von-selbst', 5],
			['wenn', 5],
			['woerter', 1]
		]);
	});

	it('der Browser-Test „Jedes Blatt öffnet sich“ zählt dieselben Blätter', () => {
		const spec = readFileSync(resolve(repoFrontend, 'e2e/hilfe.spec.js'), 'utf8');
		expect(/expect\(blaetter\)\.toBe\((\d+)\)/.exec(spec)?.[1]).toBe(String(blaetter.length));
	});

	it('jede Textdatei ist ein Kapitel', () => {
		const dateien = Object.keys(import.meta.glob('./text/*.txt', { query: '?raw' }));
		expect(dateien).toHaveLength(KAPITEL.length);
	});

	it('jeder Titel kommt in seinem Kapitel nur einmal vor', () => {
		for (const k of KAPITEL) {
			expect(new Set(k.blaetter.map((b) => b.titel)).size, k.titel).toBe(k.blaetter.length);
		}
	});

	// Zieht ein Blatt in ein anderes Kapitel, schickt der Verweis den Leser sonst ins alte.
	it('jeder Verweis „Kapitel …, „Blatt““ findet sein Blatt', () => {
		const texte = import.meta.glob('./text/*.txt', {
			query: '?raw',
			import: 'default',
			eager: true
		});
		const verweise = Object.values(texte).flatMap((t) => [
			.../** @type {string} */ (t).matchAll(/Kapitel ([^,„()]+), „([^“]+)“/g)
		]);
		expect(verweise.length).toBeGreaterThan(5);
		const fehlt = verweise.filter(
			([, kapitel, blatt]) =>
				!KAPITEL.some(
					(k) =>
						k.titel.replace(/ \(.+\)$/, '') === kapitel && k.blaetter.some((b) => b.titel === blatt)
				)
		);
		expect(fehlt.map(([ganz]) => ganz)).toEqual([]);
	});

	it('jedes Kapitel heißt wie sein Menüpunkt oder gilt überall, mit einem Zeichen aus der Schrift', () => {
		const namen = new Map([
			...menueGruppen
				.flatMap((g) => g.items)
				.map((i) => /** @type {[string, string]} */ ([i.id, i.label])),
			['start', 'Erste Schritte'],
			['suchen', 'Suchen und finden'],
			['schuelerkonto', 'Schülerkonto'],
			['ohne', 'Ohne Anmeldung'],
			['von-selbst', 'Was das Programm von selbst macht'],
			['wenn', 'Was mache ich, wenn …'],
			['woerter', 'Wörter erklärt']
		]);
		for (const k of KAPITEL) {
			expect(k.titel.replace(' (Theke)', '')).toBe(namen.get(k.id));
			expect(ICON_NAMEN).toContain(k.icon);
		}
	});

	it('jedes genannte Recht gibt es', () => {
		const genannt = [
			...KAPITEL.flatMap((k) => (k.achtungRecht ? k.achtungRecht.split(/[+|]/) : [])),
			...blaetter.flatMap((b) => [
				...b.recht.split(/[+|]/),
				...[...b.eintraege, ...b.hinweise].flatMap((z) => (z.recht ? z.recht.split(/[+|]/) : []))
			])
		];
		expect(genannt.length).toBeGreaterThan(20);
		expect(genannt.filter((r) => r !== '-' && !RECHTE.includes(r))).toEqual([]);
	});

	it('kein Recht in Klammern steht als Text auf dem Blatt', () => {
		const texte = blaetter.flatMap((b) => [
			b.satz,
			...b.schritte,
			...[...b.eintraege, ...b.hinweise].map((z) => z.text)
		]);
		expect(texte.length).toBeGreaterThan(500);
		expect(texte.filter((t) => /\{[\w+|]+\}/.test(t))).toEqual([]);
	});

	it('jede Klickstrecke gibt es, und jeder ihrer Stände zeigt auf einen Schritt des Blatts', () => {
		for (const b of blaetter.filter((x) => x.klick)) {
			const s = /** @type {any} */ (strecken)[b.klick];
			expect(s, b.titel).toBeTruthy();
			const schritte = s.schritte ?? b.schritte;
			for (const [schritt, bild, stelle] of s.staende) {
				expect(schritt, b.titel).toBeLessThan(schritte.length);
				expect(s.bilder[bild], b.titel).toBeTruthy();
				if (stelle) expect(s.stellen[stelle], `${b.titel}: ${stelle}`).toBeTruthy();
			}
		}
	});

	it('jedes Bild mit Zahlen gehört zu einem Blatt, und jede Zahl zu einem seiner Einträge', () => {
		expect(blaetter.flatMap((b) => (b.karte ? [b.karte] : [])).sort()).toEqual(
			Object.keys(felder).sort()
		);
		for (const [name, karte] of Object.entries(felder)) {
			const eintraege = blaetter.find((b) => b.karte === name)?.eintraege.map((e) => e.name) ?? [];
			expect(
				Object.keys(karte.stellen).filter((s) => !eintraege.includes(s)),
				name
			).toEqual([]);
			expect(Object.keys(karte.stellen).length, name).toBeGreaterThan(0);
		}
	});

	it('jede Klickstrecke und jedes Bild gehört zu einem Blatt, und jedes genannte Bild liegt da', () => {
		const klicks = blaetter.flatMap((b) => (b.klick ? [b.klick] : []));
		expect([...new Set(klicks)].sort()).toEqual(Object.keys(strecken).sort());
		const zeilen = blaetter.flatMap((b) =>
			[...b.eintraege, ...b.hinweise].flatMap((e) => (e.bild ? [e.bild] : []))
		);
		expect([...new Set(zeilen)].sort()).toEqual(Object.keys(bildmasse).sort());
		const genannt = [
			...Object.values(strecken).flatMap((s) => s.bilder),
			...Object.values(felder).map((f) => f.bild.name),
			...zeilen
		];
		const da = Object.keys(import.meta.glob('./bilder/*.webp', { query: '?url' }));
		expect([...new Set(genannt)].sort()).toEqual(
			da.map((p) => p.slice('./bilder/'.length, -'.webp'.length)).sort()
		);
	});

	it('bricht bei einer Zeile ab, die niemand versteht', () => {
		const kopf = '# Ausleihe | kiosk | help\n> Satz.\n## Blatt | Ausleihe | -\n';
		expect(liesKapitel(`${kopf}1. Schritt`).blaetter[0].schritte).toEqual(['Schritt']);
		expect(() => liesKapitel(`${kopf}Schritt`)).toThrow('nicht verstanden: Schritt');
	});

	it('liest „!!“ vor dem ersten Blatt als Hinweis des Kapitels, in einem Blatt nicht', () => {
		const kopf = '# Ausleihe | kiosk | help\n> Satz.\n';
		const blatt = '## Blatt | Ausleihe | -\n';
		expect(liesKapitel(`${kopf}!! Erst umstellen.\n${blatt}`).achtung).toBe('Erst umstellen.');
		expect(liesKapitel(`${kopf}${blatt}`).achtung).toBe('');
		const mitRecht = liesKapitel(`${kopf}!! Erst umstellen. {a|b}\n${blatt}`);
		expect([mitRecht.achtung, mitRecht.achtungRecht]).toEqual(['Erst umstellen.', 'a|b']);
		expect(() => liesKapitel(`${kopf}${blatt}!! Erst umstellen.`)).toThrow('nicht verstanden');
	});

	it('der Hinweis zum Scanner steht beim Öffnen der Hilfe und an der Theke, gleich lautend', () => {
		const achtung = (/** @type {string} */ id) => KAPITEL.find((k) => k.id === id)?.achtung;
		expect(achtung('start')).toContain('zuerst auf deutsche Tastatur');
		expect(achtung('kiosk')).toBe(achtung('start'));
		const adresse = (/** @type {string} */ t) => textTeile(t).find((x) => x.adresse)?.adresse;
		const blatt = KAPITEL[0].blaetter.find((b) => b.titel === 'Den Scanner benutzen');
		const links = blatt?.eintraege.map((e) => adresse(e.text)).filter(Boolean);
		expect(links, 'das Blatt verlinkt dieselbe Anleitung').toEqual([
			adresse(achtung('start') ?? '')
		]);
	});

	it('macht aus „[Wortlaut](https://…)“ einen Link, aus allem anderen Text', () => {
		const adresse = 'https://example.org/a.pdf#page=25';
		expect(textTeile(`In der [Anleitung (PDF)](${adresse}) blättern.`)).toEqual([
			{ text: 'In der ' },
			{ text: 'Anleitung (PDF)', adresse },
			{ text: ' blättern.' }
		]);
		const ohne = 'Kein [Link](http://example.org) ohne https.';
		expect(textTeile(ohne)).toEqual([{ text: ohne }]);
	});
});

describe('Wer findet was in der Hilfe', () => {
	it('ein Helfer findet die Theke, ohne was er nicht darf', () => {
		const helfer = titel(abWerk('HELFER'));
		expect(helfer).toContain('Ein Buch ausleihen');
		expect(helfer).not.toContain('Verlängern');
		expect(helfer).not.toContain('Verlust oder Schaden melden');
		expect(helfer).not.toContain('Titel bearbeiten: Angaben zum Buch');
	});

	it('ein Eintrag, der ein weiteres Recht braucht, fehlt ohne dieses Recht', () => {
		/** @param {any} b */
		const eintraege = (b) =>
			sichtbareKapitel(b)
				.flatMap((k) => k.blaetter)
				.find((x) => x.titel === 'Ein Buch zurücknehmen')?.eintraege ?? [];
		expect(eintraege(admin).map((e) => e.name)).toEqual(['Buch zurückgeben']);
		expect(eintraege(abWerk('HELFER'))).toEqual([]);
	});

	it('ein Hinweis, der ein weiteres Recht braucht, fehlt ohne dieses Recht', () => {
		/** @param {string[]} permissions */
		const hinweise = (permissions) =>
			sichtbareKapitel({ rolle: 'helfer', permissions })
				.flatMap((k) => k.blaetter)
				.find((b) => b.titel === 'Ehemalige')
				?.hinweise.map((h) => h.text)
				.join(' ');
		expect(hinweise(['view_students'])).toContain('Abschlussklassen');
		expect(hinweise(['view_students'])).not.toContain('legt sie in den Papierkorb');
		expect(hinweise(['view_students', 'delete_students'])).toContain('legt sie in den Papierkorb');
	});

	it('das Blatt zum Schuljahr zeigt je Konto seine Zeilen und fehlt, wenn keine bleibt', () => {
		/** @param {any} b */
		const zeilen = (b) =>
			sichtbareKapitel(b)
				.flatMap((k) => k.blaetter)
				.find((x) => x.titel === 'Das Schuljahr: was wann dran ist')
				?.eintraege.map((e) => e.name);
		expect(zeilen(admin)?.length).toBe(13);
		// Eine Aufgabe sieht, wer sie erledigen darf: bestellen, bestellte Exemplare löschen.
		const mit = (/** @type {string[]} */ ...permissions) =>
			zeilen({ rolle: 'helfer', permissions: ['view_orders', ...permissions] });
		expect(mit('create_orders')).toEqual(['Frühjahr']);
		expect(mit('view_books', 'delete_copies')).toEqual(['1. November']);
		expect(mit()).toBeUndefined();
		expect(zeilen(abWerk('MITARBEITER'))).toContain('Die LUSD hat die neuen Klassen');
		expect(zeilen({ rolle: 'helfer', permissions: ['perform_actions'] })).toBeUndefined();
		expect(zeilen(abWerk('KOLLEGIUM'))).toBeUndefined();
	});

	// Ein Eintrag zeigt sich mit dem Recht des Knopfs oder Menüpunkts, den er nennt, nicht mit dem
	// eines Nachbarn: der Listenimport an import_export_books, der Export an export_books, die
	// Schlagworte an edit_keywords, „Signatur anlegen“ an edit_books, die Suche unter Bestellungen an
	// create_orders, „Alle auswählen“ und „Löschen“ der Buchakte an delete_copies. Ein Konto mit
	// delete_copies ohne edit_copies wählt und löscht dort Exemplare.
	it('ein Eintrag folgt dem Recht dessen, was er beschreibt', () => {
		/** @param {string[]} permissions @param {string} blatt */
		const namen = (permissions, blatt) =>
			sichtbareKapitel({ rolle: 'helfer', permissions })
				.flatMap((k) => k.blaetter)
				.find((b) => b.titel === blatt)
				?.eintraege.map((e) => e.name) ?? [];
		expect(namen(['import_export_books'], 'Datenverwaltung')).toEqual([
			'Listenimport nach ISBN und Stückzahl'
		]);
		expect(namen(['export_books'], 'Datenverwaltung')).toEqual(['Katalog als CSV herunterladen']);
		expect(namen(['import_altsoftware'], 'Datenverwaltung')).toEqual([
			'Übernahme aus der bisherigen Bibliothekssoftware'
		]);
		expect(namen(['edit_mail_templates'], 'Mail')).toEqual(['Mail-Vorlagen']);
		expect(namen(['edit_systematik', 'view_books'], 'Signaturen')).not.toContain(
			'Signatur anlegen'
		);
		expect(namen(['edit_systematik', 'view_books', 'edit_books'], 'Signaturen')).toContain(
			'Signatur anlegen'
		);
		const suche = 'Wo finde ich welche Suche?';
		expect(namen(abWerk('MITARBEITER').permissions, suche).join()).not.toContain('Systematik');
		expect(namen(['edit_keywords'], suche)).toContain('Systematik & Schlagworte › Schlagworte');
		expect(namen(['view_orders'], suche)).not.toContain('Bestellungen');
		expect(namen(['view_orders', 'create_orders'], suche)).toContain('Bestellungen');
		const exemplare = namen(['view_books', 'delete_copies'], 'Buchakte: Exemplare');
		expect(exemplare).toEqual(expect.arrayContaining(['Alle auswählen', 'Löschen']));
		expect(exemplare).not.toContain('Standort ändern');
	});

	it('Hinweis und Blatt zum Scanner findet, wer scannen kann, die Lehrkraft im Portal nicht', () => {
		/** @param {any} b */
		const start = (b) => sichtbareKapitel(b).find((k) => k.id === 'start');
		expect(start(abWerk('KOLLEGIUM'))?.achtung).toBe('');
		expect(titel(abWerk('KOLLEGIUM'))).not.toContain('Den Scanner benutzen');
		expect(start(abWerk('HELFER'))?.achtung).toContain('zuerst auf deutsche Tastatur');
		expect(titel(abWerk('HELFER'))).toContain('Den Scanner benutzen');
	});

	it('„a+b“ verlangt beide Rechte, „a|b“ eines', () => {
		const einer = { rolle: 'helfer', permissions: ['a'] };
		expect([darf('a', einer), darf('a+b', einer), darf('a|b', einer)]).toEqual([true, false, true]);
		expect([darf('-', einer), darf('-', null)]).toEqual([true, false]);
	});

	it('wer ein Blatt sieht, sieht auch den Menüpunkt, unter dem es steht', () => {
		const punkte = menueGruppen.flatMap((g) => g.items);
		let geprueft = 0;
		for (const k of KAPITEL) {
			for (const b of k.blaetter.filter((x) => x.recht !== '-')) {
				// „Ausleihe oder Leserdatei“, „Leserdatei, Mahnwesen“: Einer davon genügt. Beginnt der Weg in
				// einer Akte, gilt der Punkt des Kapitels.
				const orte = b.weg[0].split(/ oder |, /);
				const genannt = punkte.filter((p) => orte.includes(p.label));
				const tueren = genannt.length > 0 ? genannt : punkte.filter((p) => p.id === k.id);
				if (tueren.length === 0) continue;
				// „a+b|c“: a mit b oder a mit c.
				/** @type {string[][]} */
				let wahlen = [[]];
				for (const teil of b.recht.split('+')) {
					wahlen = wahlen.flatMap((w) => teil.split('|').map((r) => [...w, r]));
				}
				for (const permissions of wahlen) {
					const sieht = tueren.some((p) => darfSehen(p, { rolle: 'helfer', permissions }));
					expect(sieht, `${k.titel} › ${b.titel} mit ${permissions}`).toBe(true);
					// Tragen alle Zeilen ein eigenes Recht, stünde sonst nur die Überschrift da.
					const zeilen = [...b.eintraege, ...b.hinweise].filter(
						(z) => !z.recht || darf(z.recht, { rolle: 'helfer', permissions })
					);
					expect(
						zeilen.length + b.schritte.length + b.satz.length,
						`${k.titel} › ${b.titel} ist mit ${permissions} leer`
					).toBeGreaterThan(0);
					geprueft++;
				}
			}
		}
		// Ohne diese Zahl wäre die Schleife über nichts grün.
		expect(geprueft).toBeGreaterThan(100);
	});

	// Die Zeile „Hilfe“ steht bei jedem Konto (menue.js): Dahinter steht nie eine leere Seite, auch
	// ganz ohne Recht nicht.
	it('ein Konto ganz ohne Recht findet Blätter', () => {
		expect(titel({ rolle: 'helfer', permissions: [] })).not.toEqual([]);
	});
});

describe('Suche in der Hilfe', () => {
	/** @param {string} frage */
	const finde = (frage) => sucheBlaetter(sichtbareKapitel(admin), frage).map((t) => t.blatt.titel);

	it.each([
		['verlängern', 'Verlängern'],
		['Wie kann ich eine Frist verlängern?', 'Verlängern'],
		['Ausweis vergessen', 'Leser ohne Ausweis'],
		['offline', 'Ohne Netz weiterarbeiten'],
		['Stapel', 'Bücherstapel'],
		['Stapel am Rückgabetisch', 'Viele Bücher zurücknehmen'],
		['ISBN', 'Titel anlegen'],
		['Erscheinungsjahr', 'Titel bearbeiten: Angaben zum Buch'],
		['Schüler sperren', 'Akte: Konto-Status und Sperre'],
		['Lehrkraft verlässt die Schule', 'Akte: Als ehemalig markieren'],
		['Mahnbrief', 'Mahnbriefe drucken'],
		['Passwort vergessen', 'Anmelden'],
		['Schülerkonto', 'Eigene Bücher ansehen'],
		['Schüler Reservierung', 'Für Schüler zurücklegen'],
		['Anfragen', 'Für Schüler zurücklegen'],
		['selbst reservieren', 'Bücher selbst reservieren'],
		['vormerken', 'Buchakte: Reservierungen'],
		['nicht abgeholt', 'Ein Buch ist reserviert'],
		['vorgemerkt', 'Ein Buch ist reserviert'],
		['selbst verlängern', 'Ein Buch selbst verlängern'],
		['Kind verlängern', 'Ein Buch selbst verlängern'],
		['wie oft verlängern', 'Ein Buch selbst verlängern'],
		['Wann kommt ein Buch zurück?', 'Katalog'],
		['Neu eingetroffen', 'Katalog'],
		['öffentlicher Katalog', 'Katalog'],
		['Schüler eigene Bücher', 'Eigene Bücher ansehen'],
		['eigene Ausleihen', 'Eigene Bücher ansehen'],
		['Schüler von zu Hause', 'Eigene Bücher ansehen'],
		['zuhause', 'Eigene Bücher ansehen'],
		['Automatik', 'Theke: was von selbst geschieht'],
		['neue Klassenleitung', 'Leser und neues Schuljahr: was von selbst geschieht'],
		['Was ist wann dran?', 'Das Schuljahr: was wann dran ist'],
		['Schuljahresende', 'Das Schuljahr: was wann dran ist'],
		['Wann drucke ich das Zugangsbuch?', 'Das Schuljahr: was wann dran ist'],
		['Bestandskartei', 'Schulbuch-Bestand'],
		['wie viele Schulbücher', 'Schulbuch-Bestand'],
		['Notiz zum Schüler', 'Bemerkung zum Leser'],
		['LUSD Spalten', 'LUSD-Datei einlesen'],
		['zu viele neue Schüler', 'LUSD-Datei einlesen'],
		['Ausweis verloren', 'Ausweis verloren oder kaputt'],
		['neue Karte', 'Ausweis verloren oder kaputt'],
		['Bestellung stornieren', 'Bestelltes Buch kommt nicht'],
		['Kind sperren', 'Akte: Konto-Status und Sperre'],
		['Kind suchen', 'Einen Leser finden'],
		['neues Buch eintragen', 'Titel anlegen'],
		['geschenktes Buch', 'Titel anlegen'],
		['Buch wieder aufgetaucht', 'Verlust oder Schaden melden'],
		['Lehrkraft gibt Bücher zurück', 'Lehrkräfte'],
		['Laptop kaputt', 'Geräte'],
		['Gerät anlegen', 'Gerät anlegen oder ändern'],
		['Exemplar sperren', 'Buchakte: Status ändern'],
		['CD fehlt', 'Buchakte: Status ändern'],
		['Kundennummer', 'Lieferanten'],
		['Referendar', 'Leser anlegen: Kollegium'],
		['Eltern anschreiben', 'Mahnbriefe drucken'],
		['Zugang sperren', 'Benutzer anlegen oder ändern'],
		['wer hat was gemacht', 'Verwaltungsprotokoll']
	])('„%s“ findet zuerst „%s“', (frage, erwartet) => {
		expect(finde(frage)[0]).toBe(erwartet);
	});

	it('findet nichts, wo nichts ist, und nichts ohne Frage', () => {
		expect(finde('Raumschiff')).toEqual([]);
		expect(finde('   ')).toEqual([]);
	});

	it('verlangt jedes Wort der Frage', () => {
		expect(finde('verlängern Raumschiff')).toEqual([]);
	});

	it('findet nur, was der Benutzer sehen darf', () => {
		const helfer = sucheBlaetter(sichtbareKapitel(abWerk('HELFER')), 'Frist verlängern');
		expect(helfer.map((t) => t.blatt.titel)).not.toContain('Verlängern');
	});
});
