// Was eine Antwort von POST /api/action am Zustand der Theke ändert, wenn sie ein Ergebnis trägt:
// Leser laden, Ausleihe, Rückgabe und Fremdrückgabe, die Rückfragen zu Vormerkung und Zubehör.
// Nur der Omnibox-Store lädt diese Datei (frontend-hygiene-omnibox-teile.test.js); den Zustand
// der Theke und die Rückmeldung behält er und reicht sie als Funktionen herein.

import { spieleErfolgston, spieleFehlerton } from '../utils/audio.js';
import { verbindeSaetze, meldungAusTeilen } from '../utils/format.js';
import { ausgabeHinweiseAus, ohneExemplar } from '../utils/ausgabeHinweise.js';
import { regalfreigabeSatz } from '../utils/abholfach.js';
import {
	nichtAusgeliehenZeile,
	vorbesitzerName,
	wartetJemandAnderes
} from '../utils/nichtAusgeliehen.js';
import { istKollegium } from '../components/leser/leserArt.js';

// Name und Klasse eines Lesers; das Kollegium hat keine Klasse.
/** @param {{vorname: string, nachname: string, klasse?: string}} leser */
function leserMitKlasse(leser) {
	const name = `${leser.vorname} ${leser.nachname}`;
	return leser.klasse ? `${name} aus der ${leser.klasse}` : name;
}

/**
 * @param {{
 *   leseLeser: () => any,
 *   ladeLeser: (leser: any, abholbereit?: {titel: string, bereitgestellt_bis?: string}[]) => void,
 *   nimmAusDemAbholfach: (titel: string) => void,
 *   leseSchnellrueckgabe: () => boolean,
 *   setzeNichtAusgeliehen: (zeile: import('../utils/nichtAusgeliehen.js').NichtAusgeliehen) => void,
 *   leseAusgabeHinweise: () => import('../utils/ausgabeHinweise.js').AusgabeHinweis[],
 *   setzeAusgabeHinweise: (liste: import('../utils/ausgabeHinweise.js').AusgabeHinweis[]) => void,
 *   setzeVormerkungHinweis: (hinweis: {titel?: string, user?: string}) => void,
 *   setzePrueflisteAnfrage: (anfrage: {query: string, geraet: any, overrideBlock: boolean}) => void,
 *   leuchteBildschirm: (type: string) => void,
 *   leuchteRand: (farbe: string) => void,
 *   melde: (message: string, type?: import('./snackbars.svelte.js').ToastTyp) => void
 * }} theke
 */
export function erzeugeOmniboxAntwort({
	leseLeser,
	ladeLeser,
	nimmAusDemAbholfach,
	leseSchnellrueckgabe,
	setzeNichtAusgeliehen,
	leseAusgabeHinweise,
	setzeAusgabeHinweise,
	setzeVormerkungHinweis,
	setzePrueflisteAnfrage,
	leuchteBildschirm,
	leuchteRand,
	melde
}) {
	// Das Buch ist zurück, aber nicht beim geladenen Leser, bewusst ohne Umbuchen: Es war auf
	// jemand anderen verbucht oder abgeschrieben. Erst ein erneuter Scan leiht es aus.
	/** @param {any} daten @param {...string} saetze */
	function meldeNichtAusgeliehen(daten, ...saetze) {
		leuchteBildschirm('warning');
		spieleFehlerton();
		leuchteRand('orange');
		const leser = leseLeser();
		setzeNichtAusgeliehen(nichtAusgeliehenZeile(daten, leser));
		if (leser && !wartetJemandAnderes(daten, leser))
			saetze.push(`Erneut scannen, um es an ${leser.vorname} auszuleihen`);
		melde(verbindeSaetze(...saetze), 'warning');
	}

	// Verarbeitet eine Rückgabe-Antwort (fremd/normal, Vormerkung, Session-Fortführung). Kommt ein
	// eben ausgegebenes Buch zurück, weil die Theke es nach einem Hinweis zurücknimmt, fällt sein
	// Hinweis weg.
	function verarbeiteRueckgabe(daten, reloadProfileCb) {
		setzeAusgabeHinweise(ohneExemplar(leseAusgabeHinweise(), daten.book));
		const titel = daten.book?.titel ?? daten.geraet?.modellname;
		if (daten.fremdrueckgabe) {
			const war = `„${titel}“ war auf ${vorbesitzerName(daten)} verbucht`;
			meldeNichtAusgeliehen(daten, `${war} und wurde dort zurückgegeben`);
		} else {
			leuchteBildschirm('success');
			spieleErfolgston();
			leuchteRand('green');
			// In der Schnellrückgabe erscheint kein Konto: Die Meldung nennt, bei wem das Buch war.
			melde(
				leseSchnellrueckgabe() && daten.student
					? `„${titel}“ zurückgegeben, war bei ${leserMitKlasse(daten.student)}`
					: `„${titel}“ erfolgreich zurückgegeben`
			);
		}
		zeigeVormerkung(daten);
		if (reloadProfileCb) reloadProfileCb();

		if (daten.student && !leseLeser() && !leseSchnellrueckgabe()) {
			ladeLeser(daten.student, daten.abholbereit);
		}
	}

	// Das Fenster „Achtung! Vorgemerkt!“: nach einer Rückgabe und nach dem Scan, der ein Buch zurückholt.
	const zeigeVormerkung = (d) =>
		d.has_vormerkung &&
		setzeVormerkungHinweis({ titel: d.vormerkung_titel || d.book?.titel, user: d.vormerkung_user });

	// Die Rückkehr eines abgeschriebenen Buches: `message` sagt, was der Server erledigt hat
	// (Erfolg), `aufsicht_informieren`, was ein Mensch noch tun muss (Warnung).
	const rueckkehrTeile = (daten) => [
		{ text: daten.message, typ: /** @type {const} */ ('success') },
		{ text: daten.aufsicht_informieren, typ: /** @type {const} */ ('warning') }
	];

	// Bei offener Akte wollte die Theke das Buch ausleihen, sonst räumt sie es nur zurück.
	function verarbeiteRueckkehr(daten, akteOffen) {
		const teile = rueckkehrTeile(daten);
		if (akteOffen) return meldeNichtAusgeliehen(daten, ...teile.map((t) => t.text));
		leuchteBildschirm('success');
		spieleErfolgston();
		leuchteRand('green');
		const [text, typ] = meldungAusTeilen(teile);
		if (text) melde(text, typ);
	}

	// Ein Leser ist geladen: Er steht jetzt an der Theke, sein Abholfach kommt mit.
	function verarbeiteLeser(daten) {
		ladeLeser(daten.student, daten.abholbereit);
		leuchteBildschirm('success');
		spieleErfolgston();
		leuchteRand('green');
		// Bei einem Kollegen sagen, was der Scan bedeutet: Die Karte daneben zeigt
		// keine Klasse, und ohne Ansage sieht ein geladener Kollege aus wie ein
		// Schüler mit fehlender Angabe.
		if (istKollegium(daten.student)) {
			melde(`Geladen: ${daten.student.vorname} ${daten.student.nachname}`);
		}
	}

	// Liefert, ob die Ausleihe einen Hinweis zum Schulbuch trägt.
	/** @returns {boolean} */
	function verarbeiteAusleihe(daten, reloadProfileCb) {
		// Gebucht ist die Ausleihe in jedem Fall, deshalb ihr Ton. Hat das Kind das Buch schon, hat
		// es sonst niemand in der Klasse oder ist es eine andere Auflage, blitzt es wie bei der
		// Fremdrückgabe, und eine Zeile über dem Konto sagt, was. Muss nur ein reserviertes Exemplar
		// zurück ins Regal, ist die Ausleihe richtig: Es blitzt grün, und die Reihe läuft weiter.
		const vorname = (daten.student ?? leseLeser())?.vorname;
		const neu = ausgabeHinweiseAus(daten, vorname);
		setzeAusgabeHinweise([...ohneExemplar(leseAusgabeHinweise(), daten.book), ...neu]);
		nimmAusDemAbholfach(daten.book?.titel);
		const mitHinweis = neu.some((h) => h.art !== 'reserviert');
		leuchteBildschirm(mitHinweis ? 'warning' : 'success');
		spieleErfolgston('ausleihe');
		leuchteRand(mitHinweis ? 'orange' : 'green');
		const freigabe = regalfreigabeSatz(daten);
		// Das Exemplar war abgeschrieben und ist beim Scan zurückgeholt worden (die
		// Ausleihe folgte im selben Zug): Was dabei mit der Forderung geschah, gehört
		// gesagt — sonst sieht die Theke nur „ausgeliehen".
		// Alle Sätze des Scans in einer Meldung (meldungAusTeilen).
		melde(
			...meldungAusTeilen([
				{ text: `„${daten.book?.titel ?? daten.geraet?.modellname}“ ausgeliehen an ${vorname}` },
				{ text: freigabe ? `Hinweis: ${freigabe}` : '', typ: 'warning' },
				...rueckkehrTeile(daten)
			])
		);
		if (reloadProfileCb) reloadProfileCb();
		return mitHinweis;
	}

	// Verarbeitet die erfolgreiche Server-Antwort je nach data.type. overrideBlock ist das
	// Übergehen, mit dem der Scan geschickt wurde — die Zubehör-Liste reicht es weiter.
	//
	// Das Ergebnis sagt, ob danach ein wartender Scan gebucht werden darf: nur nach einer
	// glatten Buchung. Eine neue Hinweiszeile über dem Konto (nicht ausgeliehen, Hinweis zum
	// Schulbuch) verlangt einen Blick, bevor weiter gebucht wird; die erste nähme der wartende
	// Scan sogar gleich weg.
	/** @returns {boolean} */
	function verarbeiteAktionsErgebnis(daten, reloadProfileCb, q = '', overrideBlock = false) {
		if (daten.type === 'student') {
			verarbeiteLeser(daten);
			return true;
		}
		if (daten.type === 'ausleihe') {
			const mitHinweis = verarbeiteAusleihe(daten, reloadProfileCb);
			return !mitHinweis;
		}
		if (daten.type === 'rueckgabe') {
			verarbeiteRueckgabe(daten, reloadProfileCb);
			return !daten.fremdrueckgabe;
		}
		if (daten.type === 'info') {
			const akteOffen = Boolean(leseLeser());
			verarbeiteRueckkehr(daten, akteOffen);
			zeigeVormerkung(daten);
			if (reloadProfileCb) reloadProfileCb();
			return !akteOffen;
		}
		if (daten.type === 'geraet_check') {
			// Kein Fehler, kein Erfolg: Der Scan wartet auf die Zubehör-Bestätigung.
			setzePrueflisteAnfrage({ query: q, geraet: daten.geraet, overrideBlock });
		}
		return false;
	}

	return /** @satisfies {object} */ ({ verarbeiteAktionsErgebnis });
}
