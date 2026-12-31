/**
 * @file hilfeInhalt.js
 * Der Inhalt der Hilfe: je Kapitel eine Textdatei unter text/. Er steckt im Programm und kommt
 * nicht vom Server, damit „Ohne Netz weiterarbeiten“ auch ohne Netz zu lesen ist.
 */
import { hatRecht } from '../../menue.js';

/** @type {Record<string, string>} */
const texte = import.meta.glob('./text/*.txt', { eager: true, query: '?raw', import: 'default' });

/** @typedef {{ name: string, text: string, bild?: string, recht?: string, art: 'tun' | 'feld' }} Eintrag */
/** @typedef {{ name?: string, text: string, bild?: string, recht?: string }} Hinweis */
/**
 * @typedef {Object} Blatt
 * @property {string} id
 * @property {string} titel
 * @property {string[]} weg - Wo man es im Programm findet, von links nach rechts.
 * @property {string} recht - „-“ für alle; „a+b“ beide Rechte, „a|b“ eines davon.
 * @property {string} worte - Wörter, unter denen es jemand sucht.
 * @property {string} satz
 * @property {string} kopf - Überschrift über den Einträgen.
 * @property {string} klick - Kennung der Klickstrecke, leer ohne.
 * @property {string} karte - Kennung des Bilds mit nummerierten Stellen, leer ohne.
 * @property {string[]} schritte
 * @property {Eintrag[]} eintraege
 * @property {Hinweis[]} hinweise
 */
/** @typedef {{ id: string, titel: string, icon: import('../ui/iconNamen.js').IconName, kurz: string, achtung: string, achtungRecht: string, blaetter: Blatt[] }} Kapitel */

/**
 * Ein Text der Hilfe in Stücken: „[Wortlaut](https://…)“ wird ein Link, der Rest bleibt Text. Nur
 * https, denn die Texte stehen im Programm und ein anderes Ziel wäre ein Schreibfehler.
 * @param {string} text
 * @returns {{ text: string, adresse?: string }[]}
 */
export const textTeile = (text) =>
	text
		.split(/(\[[^\]]+\]\(https:\/\/[^)\s]+\))/)
		.filter(Boolean)
		.map((teil) => {
			const [, wortlaut, adresse] = /^\[([^\]]+)\]\((https:\/\/[^)\s]+)\)$/.exec(teil) ?? [];
			return adresse ? { text: wortlaut, adresse } : { text: teil };
		});

/** @param {string} rest „Text {recht} [bild name]“ */
function zerlege(rest) {
	const [, text, recht, bild] =
		/^(.*?)(?: \{([\w+|]+)\})?(?: \[bild ([\w-]+)\])?$/.exec(rest) ?? [];
	return { text, ...(recht ? { recht } : {}), ...(bild ? { bild } : {}) };
}

/**
 * Was eine Zeile mit dem Blatt macht, je Anfang der Zeile.
 * @type {[RegExp, (blatt: Blatt, ...teile: string[]) => void][]}
 */
const ZEILEN = [
	[/^> (.+)$/, (b, satz) => (b.satz = `${b.satz} ${satz}`.trim())],
	[/^~ (.+)$/, (b, worte) => (b.worte = worte)],
	[/^@ kopf (.+)$/, (b, kopf) => (b.kopf = kopf)],
	[/^@ klick (\w+)$/, (b, klick) => (b.klick = klick)],
	[/^@ karte (\w+)$/, (b, karte) => (b.karte = karte)],
	[/^\d+\. (.+)$/, (b, schritt) => b.schritte.push(schritt)],
	[
		/^([-=]) (.+?): (.+)$/,
		(b, art, name, rest) =>
			b.eintraege.push({ art: art === '=' ? 'feld' : 'tun', name, ...zerlege(rest) })
	],
	[/^! (.+?): (.+)$/, (b, name, rest) => b.hinweise.push({ name, ...zerlege(rest) })],
	[/^\* (.+)$/, (b, rest) => b.hinweise.push(zerlege(rest))]
];

/**
 * Liest ein Kapitel. Kopf „# Titel | Bildschirm | Zeichen“, danach „> Satz“; jedes Blatt beginnt
 * mit „## Titel | Weg | Recht“. Vor dem ersten Blatt darf „!! Text {recht}“ stehen: Das Kapitel
 * zeigt ihn mit „Achtung:“ über seinen Blättern, ohne Recht dahinter jedem. Eine Zeile, die
 * niemand versteht, bricht ab: Sie fehlte sonst still.
 * @param {string} text
 * @returns {Kapitel}
 */
export function liesKapitel(text) {
	const [kopf, kurz, ...zeilen] = text.split('\n').filter((z) => z.trim());
	const [, titel, id, icon] = /^# (.+) \| (.+) \| (.+)$/.exec(kopf) ?? [];
	if (!titel || !kurz?.startsWith('> ')) throw new Error(`Hilfe: Kopf nicht verstanden: ${kopf}`);
	/** @type {Kapitel} */
	const kapitel = {
		id,
		titel,
		icon: /** @type {any} */ (icon),
		kurz: kurz.slice(2),
		achtung: '',
		achtungRecht: '',
		blaetter: []
	};
	for (const zeile of zeilen) {
		const achtung = /^!! (.+)$/.exec(zeile);
		if (achtung && kapitel.blaetter.length === 0) {
			const { text, recht } = zerlege(achtung[1]);
			kapitel.achtung = text;
			kapitel.achtungRecht = recht ?? '';
			continue;
		}
		const neu = /^## (.+) \| (.+) \| (.+)$/.exec(zeile);
		if (neu) {
			const [, name, weg, recht] = neu;
			kapitel.blaetter.push({
				id: `${id}-${kapitel.blaetter.length}`,
				titel: name,
				weg: weg.split(' › '),
				recht,
				worte: '',
				satz: '',
				kopf: '',
				klick: '',
				karte: '',
				schritte: [],
				eintraege: [],
				hinweise: []
			});
			continue;
		}
		const blatt = kapitel.blaetter.at(-1);
		const regel = ZEILEN.find(([muster]) => muster.test(zeile));
		if (!blatt || !regel) throw new Error(`Hilfe: Zeile nicht verstanden: ${zeile}`);
		regel[1](blatt, ...(regel[0].exec(zeile) ?? []).slice(1));
	}
	return kapitel;
}

/**
 * Die Dateien unter text/ in der Reihenfolge der Kapitel: erst, was überall gilt, dann wie in der
 * Seitenleiste, zuletzt das Nachschlagen.
 */
const REIHENFOLGE = [
	'erste-schritte',
	'suchen',
	'ausleihe',
	'anfragen',
	'medienkatalog',
	'druck-center',
	'klassensaetze',
	'leserdatei',
	'mahnwesen',
	'abgaenger',
	'bestellungen',
	'inventur',
	'berichte',
	'system-logs',
	'schuljahreswechsel',
	'systematik',
	'benutzer',
	'einstellungen',
	'portal',
	'schuelerkonto',
	'ohne-anmeldung',
	'von-selbst',
	'wenn',
	'woerter'
];

export const KAPITEL = REIHENFOLGE.map((name) => liesKapitel(texte[`./text/${name}.txt`]));

/**
 * @param {string} ausdruck „-“, „a“, „a+b“ oder „a|b“
 * @param {any} benutzer
 */
export function darf(ausdruck, benutzer) {
	if (ausdruck === '-') return !!benutzer;
	return ausdruck
		.split('+')
		.every((teil) => teil.split('|').some((recht) => hatRecht(benutzer, recht)));
}

/**
 * Was dieser Benutzer in der Hilfe findet: nur, was er im Programm auch tun darf.
 * @param {any} benutzer
 * @returns {Kapitel[]}
 */
export function sichtbareKapitel(benutzer) {
	/** @param {{ recht?: string }} zeile */
	const sichtbar = (zeile) => !zeile.recht || darf(zeile.recht, benutzer);
	return KAPITEL.map((k) => ({
		...k,
		achtung: !k.achtungRecht || darf(k.achtungRecht, benutzer) ? k.achtung : '',
		blaetter: k.blaetter.flatMap((b) => {
			const eintraege = b.eintraege.filter(sichtbar);
			const hinweise = b.hinweise.filter(sichtbar);
			// Fallen alle Zeilen eines Blatts weg, stünde nur seine Überschrift da.
			const leer = b.eintraege.length > 0 && ![...b.schritte, ...eintraege, ...hinweise].length;
			return leer || !darf(b.recht, benutzer) ? [] : [{ ...b, eintraege, hinweise }];
		})
	})).filter((k) => k.blaetter.length > 0);
}

/**
 * Eine Zeile unter dem Titel des Blatts in der Liste.
 * @param {Blatt} b
 */
export const kurzfassung = (b) =>
	b.satz || b.schritte[0] || b.eintraege.map((e) => e.name).join(', ');
