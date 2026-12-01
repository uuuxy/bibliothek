import { describe, it, expect } from 'vitest';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { ICON_NAMEN } from '../ui/iconNamen.js';
import { rechteBeschreibungen } from '../benutzer/rechteKategorien.js';
import { menueGruppen } from '../../menue.js';
import { HILFE_RECHTE } from './hilfeRechte.js';
import { KAPITEL, darf, liesKapitel, sichtbareKapitel } from './hilfeInhalt.js';
import { sucheBlaetter } from './hilfeSuche.js';
import strecken from './strecken.json';
import felder from './felder.json';

const blaetter = KAPITEL.flatMap((k) => k.blaetter);
const RECHTE = rechteBeschreibungen.flatMap((g) => g.items.map((i) => i.key));
const admin = { rolle: 'admin' };

/** Die Rechte einer Rolle ab Werk, aus der Vorgabe des Servers. @param {string} rolle */
function abWerk(rolle) {
	let ordner = process.cwd();
	while (!existsSync(resolve(ordner, 'internal/db/rechte_vorgabe.go'))) ordner = dirname(ordner);
	const go = readFileSync(resolve(ordner, 'internal/db/rechte_vorgabe.go'), 'utf8');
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
	it('liest die 17 Blätter der Theke und die vier zu „Titel bearbeiten“', () => {
		expect(KAPITEL.map((k) => [k.id, k.blaetter.length])).toEqual([
			['kiosk', 17],
			['media_catalog', 4]
		]);
	});

	it('jedes Kapitel gehört zu einem Menüpunkt und heißt wie er, mit einem Zeichen aus der Schrift', () => {
		const namen = new Map(menueGruppen.flatMap((g) => g.items).map((i) => [i.id, i.label]));
		for (const k of KAPITEL) {
			expect(k.titel.replace(' (Theke)', '')).toBe(namen.get(k.id));
			expect(ICON_NAMEN).toContain(k.icon);
		}
	});

	it('jedes genannte Recht gibt es', () => {
		const genannt = blaetter.flatMap((b) => [
			...b.recht.split(/[+|]/),
			...b.eintraege.flatMap((e) => (e.recht ? [e.recht] : []))
		]);
		expect(genannt.length).toBeGreaterThan(20);
		expect(genannt.filter((r) => r !== '-' && !RECHTE.includes(r))).toEqual([]);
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

	it('jede Stelle in einem Formularbild gehört zu einem Eintrag des Blatts', () => {
		for (const [name, karte] of Object.entries(felder)) {
			const eintraege = blaetter.find((b) => b.titel === name)?.eintraege.map((e) => e.name) ?? [];
			expect(
				Object.keys(karte.stellen).filter((s) => !eintraege.includes(s)),
				name
			).toEqual([]);
		}
	});

	it('bricht bei einer Zeile ab, die niemand versteht', () => {
		const kopf = '# Ausleihe | kiosk | help\n> Satz.\n## Blatt | Ausleihe | -\n';
		expect(liesKapitel(`${kopf}1. Schritt`).blaetter[0].schritte).toEqual(['Schritt']);
		expect(() => liesKapitel(`${kopf}Schritt`)).toThrow('nicht verstanden: Schritt');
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
			sichtbareKapitel(b)[0].blaetter.find((x) => x.titel === 'Ein Buch zurücknehmen')?.eintraege ??
			[];
		expect(eintraege(admin).map((e) => e.name)).toEqual(['Buch zurückgeben']);
		expect(eintraege(abWerk('HELFER'))).toEqual([]);
	});

	it('„a+b“ verlangt beide Rechte, „a|b“ eines', () => {
		const einer = { rolle: 'helfer', permissions: ['a'] };
		expect([darf('a', einer), darf('a+b', einer), darf('a|b', einer)]).toEqual([true, false, true]);
		expect([darf('-', einer), darf('-', null)]).toEqual([true, false]);
	});

	it('jedes Recht der Menüzeile öffnet allein mindestens ein Blatt', () => {
		for (const recht of HILFE_RECHTE) {
			expect(titel({ rolle: 'helfer', permissions: [recht] }), recht).not.toEqual([]);
		}
	});

	it('wer ab Werk ein Blatt sehen darf, hat ein Recht der Menüzeile', () => {
		for (const rolle of ['HELFER', 'MITARBEITER', 'LEITUNG', 'KOLLEGIUM']) {
			const b = abWerk(rolle);
			const zeile = HILFE_RECHTE.some((r) => b.permissions.includes(r));
			expect([rolle, zeile]).toEqual([rolle, titel(b).length > 0]);
		}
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
		['Stapel', 'Viele Bücher zurücknehmen'],
		['ISBN', 'Titel bearbeiten: Angaben zum Buch']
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
