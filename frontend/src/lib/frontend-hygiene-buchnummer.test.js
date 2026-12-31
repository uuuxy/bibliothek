import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { srcRoot, relPfad, ohneKommentare, sammleQuelldateien } from './hygiene-quellen.js';

// Auf einem Buch aus der bisherigen Bibliothekssoftware ist eine kurze Nummer gedruckt, sein
// Strichcode hat dreizehn Ziffern. Der Bildschirm nennt überall die gedruckte
// (aufgedruckteNummer und gescannteNummer, utils/altsoftwareEtikett.js): Die dreizehn Ziffern findet auf dem
// Buch niemand.
//
// Sieht nicht: einen Barcode, der vor der Ausgabe in einer Variablen anderen Namens steht.
const FELD = /\.(?:barcode_id|barcode|exemplar_barcode)\b/;
// Eine Ausgabe im Text, in einem Attributtext oder in einem Satz des Skripts; ein Ausdruck als ganzer
// Attributwert ist meist ein Schlüssel oder ein Auftrag.
const AUSGABE = /(?<![=(])\{(?!const\b)([^{}#/:@][^{}]*)\}/g;
const KEINE_AUSGABE = /=>|;|\breturn\b|(?:^|,)\s*\w+\s*:/;

// Hier ist es die Nummer eines Lesers oder eines Geräts; sie steht so auf dem Ausweis und am Gerät.
const LESER_UND_GERAETE = [
	'src/lib/components/benutzer/KontenTabelle.svelte',
	'src/lib/components/katalog/GeraeteVerwaltung.svelte',
	'src/lib/components/leser/AktiveLeserListe.svelte',
	'src/lib/components/leser/EhemaligeTabelle.svelte',
	'src/lib/components/leser/Papierkorb.svelte',
	'src/lib/components/leser/SchuelerZusammenfuehrenDialog.svelte',
	'src/lib/components/leser/ZusammenfuehrenKandidat.svelte',
	'src/lib/components/leserakte/LeserBearbeiten.svelte',
	'src/lib/components/leserakte/LeserakteKopf.svelte',
	'src/lib/components/omnibox/LeserTreffer.svelte',
	'src/lib/components/omnibox/OmniboxPrueflisteDialog.svelte',
	'src/lib/designer/CanvasElement.svelte',
	'src/lib/designer/Kartenseite.svelte'
];

/** @param {string} quelle */
const roheNummern = (quelle) =>
	[...ohneKommentare(quelle).matchAll(AUSGABE)]
		.map((treffer) => treffer[1].trim())
		.filter(
			(a) => FELD.test(a) && !KEINE_AUSGABE.test(a) && !/(?:aufgedruckte|gescannte)Nummer\(/.test(a)
		);

describe('Die Nummer eines Buchs', () => {
	const funde = new Map(
		sammleQuelldateien(srcRoot)
			.map((d) => /** @type {const} */ ([relPfad(d), roheNummern(readFileSync(d, 'utf8'))]))
			.filter(([, nummern]) => nummern.length > 0)
	);

	it('steht überall so da, wie sie auf dem Etikett gedruckt ist', () => {
		const roh = [...funde].filter(([pfad]) => !LESER_UND_GERAETE.includes(pfad));
		expect(
			roh,
			'Diese Stellen zeigen den Strichcode statt der gedruckten Nummer: aufgedruckteNummer(…) ' +
				'aus utils/altsoftwareEtikett.js. An den Server geht weiter der Barcode.'
		).toEqual([]);
	});

	it('die Liste der Leser und Geräte nennt nur Dateien, die eine Nummer zeigen', () => {
		expect(LESER_UND_GERAETE.filter((pfad) => !funde.has(pfad))).toEqual([]);
	});

	it('Selbstprobe: der Detektor kennt Ausgabe, Satz und Schlüssel auseinander', () => {
		expect(roheNummern('<td class="x">{e.barcode_id}</td>')).toEqual(['e.barcode_id']);
		expect(roheNummern('<b aria-label="Exemplar {ex.barcode_id} auswählen"></b>')).toHaveLength(1);
		expect(roheNummern('melde(`Aktion für „${eintrag.barcode}“ gespeichert`)')).toHaveLength(1);
		expect(roheNummern('<td>{aufgedruckteNummer(e.barcode_id)}</td>')).toEqual([]);
		expect(
			roheNummern('{#each liste as e (e.barcode_id)}<i onclick={() => f(e.barcode)}>')
		).toEqual([]);
		expect(roheNummern('f({ barcode_id: ex.barcode_id, titel })')).toEqual([]);
	});
});
