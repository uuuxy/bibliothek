import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, sammleQuelldateien, relPfad } from './hygiene-quellen.js';

// Was jeder Einbauort der Schülerakte durchreichen muss — geprüft am Draht, nicht am
// Bauteil (15.09.2026).
//
// - `onMerged` an Leserakte: Nach dem Zusammenführen zweier Datensätze ist die
//   Kennung des Quell-Datensatzes gelöscht. Die Akte lädt das Ziel selbst nach; der
//   Aufrufer muss SEINEN aktiven Schüler umhängen, sonst bucht die nächste Aktion auf die
//   gelöschte Kennung. Die Schülerdatei tat das seit dem 03.09.2026, die Theke nicht
//   — und dort landet die Kennung auch in der Offline-Warteschlange.
// - `fehlendeListen` an LeserakteAusleihen und LeserakteGebuehren: Ohne das Prop
//   schweigt der Reiter über einen gescheiterten Abruf, und eine leere Karte liest sich als
//   „nichts offen".

/**
 * Alle Start-Tags einer Komponente in einer .svelte-Datei, jeweils bis zum schließenden `>`
 * AUSSERHALB geschweifter Klammern — ein `=>` in einem Attributausdruck beendet das Tag nicht.
 * @param {string} quelle @param {string} name
 */
function einbauorte(quelle, name) {
	/** @type {string[]} */
	const tags = [];
	const start = new RegExp(`<${name}(?=[\\s/>])`, 'g');
	for (const m of quelle.matchAll(start)) {
		let tiefe = 0;
		for (let i = m.index; i < quelle.length; i++) {
			const z = quelle[i];
			if (z === '{') tiefe++;
			else if (z === '}') tiefe--;
			else if (z === '>' && tiefe === 0) {
				tags.push(quelle.slice(m.index, i + 1));
				break;
			}
		}
	}
	return tags;
}

const PFLICHT = [
	['Leserakte', 'onMerged'],
	['LeserakteAusleihen', 'fehlendeListen'],
	['LeserakteGebuehren', 'fehlendeListen']
];

describe('Einbauorte der Schülerakte', () => {
	const dateien = sammleQuelldateien(srcRoot).filter((p) => p.endsWith('.svelte'));

	// „Buch zurückgeben" an der Theke geht über gibZurueck, das die Absicht kennt — nicht
	// über eingabe + fuehreAktionAus, das offline aus dem geladenen Schüler eine Ausleihe
	// machte.
	//
	// Die Akte hängt seit dem 16.09.2026 in OmniboxAktiverLeser.svelte: Dort entscheidet die
	// Art des Lesers, ob die Theke die Akte oder die schmale Karte zeigt (Migration 125).
	// Omnibox.svelte darf sie deshalb NICHT mehr selbst einbauen — sonst stünden zwei
	// Einbauorte nebeneinander und nur einer ginge über gibZurueck.
	it('die Theke gibt aus der Akte über gibZurueck zurück', () => {
		const panel = dateien.find((p) => p.endsWith('/components/omnibox/OmniboxAktiverLeser.svelte'));
		expect(panel, 'OmniboxAktiverLeser.svelte nicht gefunden').toBeTruthy();
		const tags = einbauorte(readFileSync(/** @type {string} */ (panel), 'utf8'), 'Leserakte');
		expect(tags).toHaveLength(1);
		expect(tags[0]).toMatch(/onReturnClick=\{[^}]*gibZurueck\(/);

		const omnibox = dateien.find((p) => p.endsWith('/components/omnibox/Omnibox.svelte'));
		expect(omnibox, 'Omnibox.svelte nicht gefunden').toBeTruthy();
		expect(
			einbauorte(readFileSync(/** @type {string} */ (omnibox), 'utf8'), 'Leserakte'),
			'die Akte gehört an genau EINEN Ort der Theke'
		).toHaveLength(0);
	});

	for (const [komponente, prop] of PFLICHT) {
		it(`reichen ${prop} an ${komponente} durch`, () => {
			/** @type {string[]} */
			const gesehen = [];
			/** @type {string[]} */
			const ohne = [];
			for (const datei of dateien) {
				for (const tag of einbauorte(readFileSync(datei, 'utf8'), komponente)) {
					gesehen.push(relPfad(datei));
					if (!new RegExp(`\\b${prop}=`).test(tag)) ohne.push(relPfad(datei));
				}
			}
			expect(gesehen.length, 'kein Einbauort gefunden — das Gate wäre still grün').toBeGreaterThan(
				0
			);
			expect(ohne, `${komponente} ohne ${prop}`).toEqual([]);
		});
	}

	// Die Knöpfe der Gebühren-Karte folgen manage_claims (bezahlt, storniert) und issue_notices
	// (Bescheid) wie ihre Routen, nicht dem Bearbeiten der Stammdaten. Welches Recht welchen Knopf
	// öffnet, prüft LeserGebuehrenKarte.test.js; ohne die Rechte zeigte die Karte keinen.
	it.each([
		['Leserakte', 'LeserakteGebuehren'],
		['LeserakteGebuehren', 'LeserGebuehrenKarte']
	])('reicht in %s die Rechte an %s durch', (ort, komponente) => {
		const datei = dateien.find((p) => p.endsWith(`/components/leserakte/${ort}.svelte`));
		expect(datei, `${ort}.svelte nicht gefunden`).toBeTruthy();
		const tags = einbauorte(readFileSync(/** @type {string} */ (datei), 'utf8'), komponente);
		expect(tags).toHaveLength(1);
		expect(tags[0]).toMatch(/\{rechte\}/);
	});
});
