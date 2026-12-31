// Was eine Antwort von POST /api/action am Zustand der Theke ändert, wenn sie ein Ergebnis trägt:
// Leser laden, Ausleihe, Rückgabe und Fremdrückgabe, die Rückfragen zu Vormerkung und Zubehör.
// Nur der Omnibox-Store lädt diese Datei (frontend-hygiene-omnibox-teile.test.js); den Zustand
// der Theke und die Rückmeldung behält er und reicht sie als Funktionen herein.

import { spieleErfolgston, spieleFehlerton } from '../utils/audio.js';
import { verbindeSaetze, meldungAusTeilen } from '../utils/format.js';
import {
	ausgabeHinweiseAus,
	hinweisAmBuch,
	stelltAusleiheInFrage
} from '../utils/ausgabeHinweise.js';
import { abholfachSatz, regalfreigabeSatz } from '../utils/abholfach.js';
import {
	nichtAusgeliehenZeile,
	vorbesitzerName,
	wartetJemandAnderes
} from '../utils/nichtAusgeliehen.js';
import { istKollegium, leserMitKlasse } from '../components/leser/leserArt.js';

/**
 * @param {{
 *   leseLeser: () => any,
 *   ladeLeser: (leser: any, abholbereit?: {titel: string, bereitgestellt_bis?: string}[]) => void,
 *   nimmAusDemAbholfach: (titel: string) => void,
 *   leseSchnellrueckgabe: () => boolean,
 *   hinweise: ReturnType<typeof import('./omniboxHinweise.svelte.js').erzeugeOmniboxHinweise>,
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
	hinweise,
	setzeVormerkungHinweis,
	setzePrueflisteAnfrage,
	leuchteBildschirm,
	leuchteRand,
	melde
}) {
	// Das Buch ist nicht beim geladenen Leser, bewusst ohne Umbuchen: Es war auf jemand anderen verbucht
	// oder abgeschrieben, dann leiht es erst ein erneuter Scan aus, oder es ist für jemand anderen
	// zurückzulegen.
	/** @param {any} daten @param {...string} saetze */
	function meldeNichtAusgeliehen(daten, ...saetze) {
		leuchteBildschirm('warning');
		spieleFehlerton();
		leuchteRand('orange');
		const leser = leseLeser();
		hinweise.nichtAusgeliehen = nichtAusgeliehenZeile(daten, leser);
		if (leser && !wartetJemandAnderes(daten, leser))
			saetze.push(`Erneut scannen, um es an ${leser.vorname} auszuleihen`);
		melde(verbindeSaetze(...saetze), 'warning');
	}

	// Verarbeitet eine Rückgabe-Antwort (fremd/normal, Vormerkung, Session-Fortführung).
	function verarbeiteRueckgabe(daten, reloadProfileCb) {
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
		// Erst nach dem Laden des Lesers: Es leert die Zeilen des vorigen.
		hinweise.nachDerBuchung(daten, hinweisAmBuch(daten));
	}

	// Das Fenster „Achtung! Reserviert!“: nach einer Rückgabe und nach dem Scan, der ein Buch zurückholt
	// oder zurücklegt.
	const zeigeVormerkung = (d) =>
		d.has_vormerkung &&
		setzeVormerkungHinweis({ titel: d.vormerkung_titel || d.book?.titel, user: d.vormerkung_user });

	// Die Rückkehr eines abgeschriebenen Buches: `message` sagt, was der Server erledigt hat
	// (Erfolg), `aufsicht_informieren`, was ein Mensch noch tun muss (Warnung).
	const rueckkehrTeile = (daten) => [
		{ text: daten.message, typ: /** @type {const} */ ('success') },
		{ text: daten.aufsicht_informieren, typ: /** @type {const} */ ('warning') }
	];

	// Der Scan holt ein abgeschriebenes Buch zurück oder legt eins aus dem Regal ins Abholfach
	// („abholfach“). Bei offener Akte wollte die Theke es ausleihen.
	function verarbeiteOhneAusleihe(daten, akteOffen) {
		const teile =
			daten.type === 'abholfach'
				? [{ text: abholfachSatz(daten.vormerkung_user) }]
				: rueckkehrTeile(daten);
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

	// Liefert, ob ein Hinweis die Ausleihe in Frage stellt.
	/** @returns {boolean} */
	function verarbeiteAusleihe(daten, reloadProfileCb) {
		// Gebucht ist die Ausleihe in jedem Fall, deshalb ihr Ton. Hat das Kind das Buch schon, hat
		// es sonst niemand in der Klasse oder ist es eine andere Auflage, blitzt es wie bei der
		// Fremdrückgabe, und eine Zeile über dem Konto sagt, was. Sonst blitzt es grün.
		const vorname = (daten.student ?? leseLeser())?.vorname;
		const neu = ausgabeHinweiseAus(daten, vorname);
		hinweise.nachDerBuchung(daten, neu);
		nimmAusDemAbholfach(daten.book?.titel);
		const inFrage = stelltAusleiheInFrage(neu);
		leuchteBildschirm(inFrage ? 'warning' : 'success');
		spieleErfolgston('ausleihe');
		leuchteRand(inFrage ? 'orange' : 'green');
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
		return inFrage;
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
			return !verarbeiteAusleihe(daten, reloadProfileCb);
		}
		if (daten.type === 'rueckgabe') {
			verarbeiteRueckgabe(daten, reloadProfileCb);
			return !daten.fremdrueckgabe;
		}
		if (daten.type === 'info' || daten.type === 'abholfach') {
			const akteOffen = Boolean(leseLeser());
			verarbeiteOhneAusleihe(daten, akteOffen);
			hinweise.nachDerBuchung(daten, hinweisAmBuch(daten));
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
