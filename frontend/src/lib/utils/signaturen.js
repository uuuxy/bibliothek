import { apiFetch } from '../apiFetch.js';

/**
 * Eine Signatur mit ihrem Namen („Kri" heißt „Krimi"; leer, wenn niemand einen eingetragen hat) und
 * der Zahl ihrer Titel und Exemplare. Ohne Titel ist sie angelegt, aber noch an keinem Buch.
 * @typedef {{ signatur: string, name: string, titel: number, exemplare: number }} Signatur
 */

/**
 * Die Signaturen der Schülerbücherei und der Lernmittel, wie sie aus der bisherigen Bibliothekssoftware übernommen wurden
 * („Sk", „JF", „MANGA", „LMF Deu 7"), und die angelegten, die noch kein Buch trägt.
 *
 * Ein Abruf für alle Felder, die eine Signatur entgegennehmen (Buchformular, Bestellkorb),
 * aus dem Bestand: Ein Vorschlag wie „BIB {Kategorie}" wäre ein zweites Vokabular neben dem,
 * das physisch auf den Büchern klebt.
 *
 * Antwortet der Server nicht, bleibt die Liste leer: Das Feld nimmt weiter freien Text an,
 * es fehlen nur die Vorschläge.
 *
 * @returns {Promise<Signatur[]>}
 */
export async function ladeSignaturen() {
	try {
		const res = await apiFetch('/api/signaturen');
		if (!res.ok) {
			return [];
		}
		return (await res.json()) ?? [];
	} catch {
		return [];
	}
}

/** „Kri · Krimi"; ohne Namen die Signatur allein. @param {{ signatur: string, name?: string }} s */
export const signaturMitName = (s) => (s.name ? `${s.signatur} · ${s.name}` : s.signatur);

/**
 * Die Vorschläge für ein Feld, das eine Signatur annimmt; gesucht wird auch im Namen.
 * @param {Signatur[]} signaturen
 * @param {(s: Signatur) => string} [zusatz] was rechts in der Zeile steht
 */
export const signaturVorschlaege = (signaturen, zusatz = (s) => `${s.titel} Titel`) =>
	signaturen.map((s) => ({ wert: s.signatur, text: signaturMitName(s), zusatz: zusatz(s) }));

/** Trennt Regaladresse und Kürzel in der Aufschrift, wie am Server (repository.SignaturTrenner). */
const SIGNATUR_TRENNER = ' / ';

/**
 * Die Regaladresse einer Aufschrift: „Kri" aus „Kri / Bie".
 * @param {string | null | undefined} aufschrift
 */
export const regaladresseVon = (aufschrift) =>
	(aufschrift ?? '').trim().split(SIGNATUR_TRENNER)[0].trim();

/**
 * Die Signatur der Liste zu einer Regaladresse; Groß und Klein zählen nicht.
 * @param {string} regaladresse
 * @param {Signatur[]} vorhandene
 */
export function signaturZu(regaladresse, vorhandene) {
	const klein = regaladresse.toLocaleLowerCase('de');
	return vorhandene.find((s) => s.signatur.toLocaleLowerCase('de') === klein);
}

/**
 * Die Regaladresse einer Eingabe, wenn es sie noch nicht gibt, sonst leer. Solange die Liste nicht
 * da ist, gilt keine als neu.
 * @param {string | null | undefined} eingabe
 * @param {Signatur[]} vorhandene
 */
export function neueRegaladresse(eingabe, vorhandene) {
	const regaladresse = regaladresseVon(eingabe);
	return vorhandene.length === 0 || signaturZu(regaladresse, vorhandene) ? '' : regaladresse;
}

/**
 * Die Aufschrift zu einer gewählten Regaladresse, wie die bisherige Bibliothekssoftware sie in der Vorgabe bildet: dazu
 * die ersten drei Buchstaben des Nachnamens („LMF Deu 7 / Bie", „Sk / McC"). Den Nachnamen
 * liest sie nur aus der Form „Nachname, Vorname", die DNB und die bisherige Bibliothekssoftware schreiben; ohne Komma
 * bleibt es bei der Regaladresse, das Kürzel tippt dann jemand dazu. Ein Buch ohne Autor
 * bekommt die ersten drei Zeichen des Titels.
 * @param {string} regaladresse
 * @param {string | null | undefined} autor
 * @param {string | null | undefined} titel
 * @returns {string}
 */
export function signaturMitKuerzel(regaladresse, autor, titel) {
	const nachname = /^([^,]+),/.exec(autor?.trim() ?? '')?.[1] ?? '';
	const kuerzel = autor?.trim()
		? (nachname.match(/\p{L}/gu) ?? []).slice(0, 3).join('')
		: kuerzelAusTitel(titel ?? '');
	return kuerzel ? regaladresse + SIGNATUR_TRENNER + kuerzel : regaladresse;
}

/** Artikel, die die bisherige Bibliothekssoftware am Anfang eines Titels übergeht (gelesen an seinem HaupttitelSort). */
const ARTIKEL = new Set(
	'der die das des ein eine the an a les le la une un el los las una'.split(' ')
);

/**
 * Der Titel ohne den Artikel am Anfang. Steht in der Zeile danach kein Buchstabe und keine Ziffer,
 * bleibt der Artikel: „Die …" wird nicht leer.
 * @param {string} titel
 */
function ohneArtikel(titel) {
	const luecke = /\s+/u.exec(titel);
	if (!luecke) return titel;
	const rest = titel.slice(luecke.index + luecke[0].length);
	const artikel = ARTIKEL.has(titel.slice(0, luecke.index).toLowerCase());
	return artikel && /^.*[\p{L}\p{N}]/u.test(rest) ? rest : titel;
}

/**
 * Die ersten drei Buchstaben oder Ziffern eines Titels, der erste groß: „Der kleine Garten" wird
 * „Kle", „2001" wird „200".
 * @param {string} titel
 */
function kuerzelAusTitel(titel) {
	const zeichen = ohneArtikel(titel.trim()).match(/[\p{L}\p{N}]/gu) ?? [];
	const kuerzel = zeichen.slice(0, 3).join('');
	return kuerzel.charAt(0).toLocaleUpperCase('de') + kuerzel.slice(1);
}

/**
 * Unter welchen Signaturen die Exemplare eines Titels stehen, je mit ihrer Zahl, die häufigste
 * zuerst wie die Standorte (standortZeile). Gezählt werden die Exemplare im Bestand; eines ohne
 * eigene steht unter der des Titels.
 *
 * @param {{ signatur?: string, im_bestand?: boolean }[]} exemplare
 * @param {string} desTitels
 * @returns {{ signatur: string, anzahl: number }[]}
 */
export function signaturenDerExemplare(exemplare, desTitels) {
	/** @type {Map<string, number>} */
	const zahl = new Map();
	for (const ex of exemplare) {
		const s = ex.im_bestand ? ex.signatur || desTitels : '';
		if (s) zahl.set(s, (zahl.get(s) ?? 0) + 1);
	}
	return [...zahl]
		.map(([signatur, anzahl]) => ({ signatur, anzahl }))
		.sort(
			(a, b) => b.anzahl - a.anzahl || a.signatur.localeCompare(b.signatur, 'de', { numeric: true })
		);
}

/** Je Signatur eine Anfrage in LEBENSDAUER_MS: Wer im Menü auf und ab fährt, zeigt mehrmals auf
 *  dieselbe. Danach fragt das nächste Zeigen neu, sonst fehlte ein neues Cover oder zeigte ein
 *  umgezogener Titel bis zum Neuladen der Seite. */
const LEBENSDAUER_MS = 60_000;
/** @type {Map<string, { seit: number, antwort: Promise<any[]> }>} */
const coverJeSignatur = new Map();

/**
 * Bis zu zwei Titel mit gespeichertem Cover unter einer Signatur, für die Vorschau am
 * Vorschlagsmenü. Dieselbe Abfrage wie die Regalansicht, mit kleiner Grenze und nur Titeln mit
 * Cover. Ein Titel kommt nur einmal, auch wenn Exemplare unter einer zweiten Signatur derselben
 * Adresse stehen. Antwortet der Server nicht, bleibt die Liste leer und wird beim nächsten Zeigen
 * neu erfragt.
 *
 * @param {string} signatur
 * @returns {Promise<{ titel_id: string, titel: string, isbn: string, cover_url: string }[]>}
 */
export function ladeCoverZurSignatur(signatur) {
	const eintrag = coverJeSignatur.get(signatur);
	let antwort = eintrag && Date.now() - eintrag.seit < LEBENSDAUER_MS ? eintrag.antwort : null;
	if (!antwort) {
		const frage = new URLSearchParams({ signatur, limit: '2', nur_mit_cover: 'true' });
		// Ein Fehlschlag bleibt nicht im Speicher: Das nächste Zeigen fragt neu.
		const vergessen = () => {
			coverJeSignatur.delete(signatur);
			return [];
		};
		antwort = apiFetch(`/api/signaturen/buecher?${frage}`)
			.then(async (res) => {
				if (!res.ok) return vergessen();
				/** @type {{ titel_id: string, titel: string, isbn: string, cover_url: string }[]} */
				const buecher = (await res.json())?.buecher ?? [];
				return buecher.filter((b, i) => buecher.findIndex((c) => c.titel_id === b.titel_id) === i);
			})
			.catch(vergessen);
		coverJeSignatur.set(signatur, { seit: Date.now(), antwort });
	}
	return antwort;
}
