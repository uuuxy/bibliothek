import { apiFetch, leseApiFehlerMitDaten } from '../../lib/apiFetch.js';
import { holeBuchDetail } from './admin_api.js';
import { alsRumpf, geaenderteFelder, merkeStand, uebernimmGespeichert } from './buch_felder.js';
import { gemeinsamerStandort } from '../../lib/utils/standorte.js';

/** @typedef {{ id: string, title: string, ohneExemplar: boolean }} VorhandenerTitel */

/**
 * Die Ablehnung einer vergebenen ISBN (409) samt dem Titel, der sie trägt. Die Maske führt
 * damit zu ihm: Ein Titel ohne Exemplar steht in keiner Suche. gleicherTitel: Die ISBN fehlt,
 * und der vorhandene heißt nur gleich — dann fragt die Maske, statt abzulehnen.
 */
export class DubletteFehler extends Error {
	/**
	 * @param {string} meldung
	 * @param {VorhandenerTitel} vorhanden
	 * @param {boolean} [gleicherTitel]
	 */
	constructor(meldung, vorhanden, gleicherTitel = false) {
		super(meldung);
		this.vorhanden = vorhanden;
		this.gleicherTitel = gleicherTitel;
	}
}

/**
 * Die Ablehnung einer Bestandsänderung (409): Die Maske hat einen anderen Bestand gesehen,
 * als jetzt am Server steht. Mit bestand stellt sie ihr Feld nach.
 */
export class BestandVeraltetFehler extends Error {
	/**
	 * @param {string} meldung
	 * @param {number} bestand
	 */
	constructor(meldung, bestand) {
		super(meldung);
		this.bestand = bestand;
	}
}

/**
 * Was die Maske dem Server zum Bestand sagt. Ein vorhandener Titel nennt ihn nur, wenn das
 * Feld eine andere Zahl zeigt als beim Öffnen (stockGesehen), und schickt beide Zahlen: Der
 * Server ändert nur, wenn die gesehene noch gilt. Ein leeres Feld heißt „nicht anfassen",
 * nicht „null Exemplare" — Number(null) ist 0.
 * @param {any} formular
 * @returns {{ stock?: number, stockGesehen?: number }}
 * @throws {Error} wenn im Feld keine ganze Zahl ab 0 steht
 */
export function bestandsAngabe(formular) {
	const feld = formular.stock;
	if (feld === null || feld === undefined || feld === '') return {};
	const soll = Number(feld);
	if (!Number.isInteger(soll) || soll < 0) {
		throw new Error('Der Bestand muss eine ganze Zahl ab 0 sein');
	}
	if (!formular.id) return { stock: soll };
	if (soll === formular.stockGesehen) return {};
	return { stock: soll, stockGesehen: formular.stockGesehen };
}

/**
 * Die Rückfrage vor dem Verringern, gemessen an der Zahl vom Öffnen der Maske. Die
 * Titelliste taugt dafür nicht: Ein Titel, den die Suche ausblendet, steht nicht in ihr.
 * @param {any} formular
 * @returns {{ titel: string, text: string, aktion: string, gefaehrlich: boolean } | null}
 */
export function verringernRueckfrage(formular) {
	const { stock, stockGesehen } = bestandsAngabe(formular);
	if (stock === undefined || stockGesehen === undefined || stock >= stockGesehen) return null;
	const weg = stockGesehen - stock;
	const wer =
		weg === 1
			? 'Ein Exemplar wird ausgesondert und steht'
			: `${weg} Exemplare werden ausgesondert und stehen`;
	return {
		titel: `Bestand von ${stockGesehen} auf ${stock} verringern?`,
		text: `${wer} im Abgangsbuch unter „Falsch angelegt“. Welche es trifft, wählt das Programm: zuerst nicht ausgeliehene.`,
		aktion: 'Verringern',
		gefaehrlich: true
	};
}

/**
 * Nach einer Änderung an den Exemplaren aus der Maske heraus (eines gelöscht) holt sie den
 * Bestand neu. Stand das Feld noch auf der gesehenen Zahl, zeigt es die neue; eine getippte
 * Zahl bleibt stehen. Scheitert das Nachladen, meldet erst das Speichern einer geänderten
 * Zahl den neuen Stand.
 * @param {any} formular
 */
export async function ladeBestandNach(formular) {
	const unberuehrt = formular.stock === formular.stockGesehen;
	const standortUnberuehrt = formular.standort === formular.geladen?.standort;
	try {
		const { stock, standorte } = await holeBuchDetail(formular.id);
		formular.stockGesehen = stock;
		if (unberuehrt) formular.stock = stock;
		// Der Hinweis unter dem Standort zählt die Exemplare je Ort. Mit dem alten Stand zählte er
		// das gelöschte mit und meldete „Verschieden“, wo alle am selben Ort stehen.
		if (Array.isArray(standorte)) {
			uebernimmGespeichert(formular, 'standorte', standorte);
			if (standortUnberuehrt)
				uebernimmGespeichert(formular, 'standort', gemeinsamerStandort(standorte, stock));
		}
	} catch {
		// Die Zahlen bleiben, wie sie sind.
	}
}

/**
 * Legt den Titel der Maske an (ohne id) oder ändert ihn. Ein neuer Titel geht ganz hinaus,
 * von einem vorhandenen nur die Felder, die die Maske seit dem Öffnen geändert hat.
 * @param {any} formular
 * @param {{ anderesMedium?: boolean }} [antwort] anderesMedium: Die Maske hat nach dem
 *   gleichnamigen Titel ohne ISBN gefragt, und es ist ein anderes Heft, ein anderer Band.
 * @returns {Promise<any>} der gespeicherte Titel
 */
export async function speichereBuch(formular, antwort = {}) {
	// Der Bestand geht nur über bestandsAngabe hinaus, nie als Feld der Maske.
	const rumpf = formular.id
		? { ...geaenderteFelder(formular), ...bestandsAngabe(formular) }
		: {
				...alsRumpf(formular),
				stock: undefined,
				stockGesehen: undefined,
				...bestandsAngabe(formular),
				anderesMedium: antwort.anderesMedium || undefined
			};
	const res = await apiFetch(formular.id ? `/api/books/${formular.id}` : '/api/books', {
		method: formular.id ? 'PUT' : 'POST',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(rumpf)
	});
	if (!res.ok) {
		const { meldung, daten: fehler } = await leseApiFehlerMitDaten(res, 'Speichern fehlgeschlagen');
		if (res.status === 409 && fehler?.vorhanden?.id) {
			throw new DubletteFehler(meldung, fehler.vorhanden, fehler.gleicherTitel === true);
		}
		if (res.status === 409 && Number.isInteger(fehler?.bestand)) {
			throw new BestandVeraltetFehler(meldung, fehler.bestand);
		}
		throw new Error(meldung);
	}
	return await res.json();
}

/**
 * Steht ein Titel mit diesem Bestand in der gewählten Sicht der Titelliste? „Mit Exemplaren"
 * zeigt nur Titel mit Bestand, „Ohne Exemplare" die übrigen.
 * @param {number|string} bestand
 * @param {'mit'|'ohne'} sicht
 */
export function stehtInSicht(bestand, sicht) {
	return Number(bestand) > 0 === (sicht !== 'ohne');
}

/**
 * Der Titel, wie die Maske ihn zum Bearbeiten braucht: ganz vom Einzelabruf, die Liste ist
 * schlank. `stockGesehen` ist die Zahl vom Öffnen, an der das Speichern erkennt, ob das Feld
 * „Bestand" geändert wurde (bestandsAngabe); `geladen` ist der ganze Stand vom Öffnen, an dem
 * es die übrigen geänderten Felder erkennt (geaenderteFelder).
 * @param {any} buch Zeile der Liste oder ein Titel ohne Kennung
 * @returns {Promise<any>} das Formular; wirft, wenn der Abruf scheitert
 */
export async function titelFuerMaske(buch) {
	const voll = buch?.id ? await holeBuchDetail(buch.id) : buch;
	const formular = { ...voll, stockGesehen: voll.stock };
	if (!formular.medientyp) formular.medientyp = 'Buch';
	if (formular.lastCounted?.includes('T'))
		formular.lastCounted = formular.lastCounted.split('T')[0];
	// 0 heißt „unbekannt": Die Felder stehen dann leer da, nicht mit einer Null.
	formular.jahrgangVon = formular.jahrgangVon || null;
	formular.jahrgangBis = formular.jahrgangBis || null;
	formular.erscheinungsjahr = formular.erscheinungsjahr || null;
	if (formular.id) {
		// Der Standort steht an den Exemplaren; das Feld zeigt ihn, wenn alle denselben tragen.
		formular.standort = gemeinsamerStandort(formular.standorte, formular.stock);
		merkeStand(formular);
	}
	return formular;
}

/**
 * Ob die Maske etwas trägt, das erst „Speichern" schreiben würde: bei einem vorhandenen Titel
 * jedes Feld, das vom Stand vom Öffnen abweicht, samt Bestand, bei einem neuen jede Abweichung
 * von der leeren Maske. Ohne Stand vom Öffnen lässt sich nichts ausschließen.
 * @param {any} formular
 * @param {any} leer die leere Maske (leeresBuchFormular)
 * @returns {boolean}
 */
export function hatUngespeichertes(formular, leer) {
	const geladen = formular.id ? formular.geladen : leer;
	if (!geladen) return true;
	if (Object.keys(geaenderteFelder({ ...formular, geladen })).length > 0) return true;
	const zahl = (/** @type {any} */ w) =>
		w === '' || w === null || w === undefined ? null : Number(w);
	return zahl(formular.stock) !== zahl(formular.id ? formular.stockGesehen : leer.stock);
}
