import { abholfachSatz, regalfreigabeSatz } from '../utils/abholfach.js';

// Was nach dem Abgleich der Warteschlange ein Mensch ansehen muss (offlineNachbuchAntwort.js meldet es).

/** @type {Record<string, string>} */
const TYPNAME = { ausleihe: 'Ausleihe', rueckgabe: 'Rückgabe' };
/** Am Netz angenommen, aber nicht ausgeliehen. @type {Record<string, string>} */
const OHNE_AUSLEIHE = {
	info: 'war abgeschrieben und ist wieder im Umlauf, ausgeliehen ist es nicht',
	abholfach: 'ist für jemand anderen reserviert, ausgeliehen ist es nicht'
};
/** @param {string | undefined} typ */
const nenne = (typ) => TYPNAME[typ ?? ''] ?? (typ ? `„${typ}“` : 'nichts');

// Gemeldet wird, was ein Mensch wissen muss:
//   - `nicht_gebucht` und `veraltet` tragen ihren Grund; ohne die Meldung erfaehrt niemand,
//     dass vier von achtzehn Rueckgaben abgelehnt wurden, und die Ausleihen laufen ins
//     Mahnwesen bis zur Rechnung an die Eltern.
//   - `umgebucht` heisst: Das Buch lag bei jemand anderem, wurde dort zurueckgenommen und
//     neu ausgeliehen. Ein Buch hat die Person gewechselt — das gehoert gesagt, auch wenn
//     der Server es zusaetzlich in seiner Meldungsliste festhaelt.
//   - Weicht die gebuchte Wirkung von der Absicht des Scans ab, wird das gemeldet. Derselbe
//     Typvergleich gilt auch fuer `bereits_gebucht`: Das ist die Wirkung des Online-Versands,
//     der damals durchkam, ohne dass die Theke die Antwort noch sah. Keine Abweichung ist
//     die Rueckgabe eines Scans mit Person: Das Buch lag schon auf ihrem Konto, und am Netz
//     haette derselbe Scan es ebenso zurueckgenommen.
//   - Hat der Online-Versand ein abgeschriebenes Buch nur zurückgeholt (`info`) oder eins aus dem
//     Regal für jemand anderen zurückgelegt (`abholfach`), fehlt einem Scan mit Person die Ausleihe;
//     eine Rückgabe ist damit erledigt.
//   - `offeneAufgaben` sind keine Meldungen, sondern Arbeit: Das Buch gehört ins Abholfach, ein
//     reserviertes zurück ins Regal, oder es stand auf einem Bescheid, der schon bei der
//     Schulaufsicht liegt.
/**
 * @param {import('./offlineWarteschlange.js').OfflineEintrag} posten
 * @param {any} erg das endgültige Ergebnis des Servers zu diesem Eintrag
 * @returns {{ barcode: string, meldung: string }[]}
 */
export function zuPruefendeFuer(posten, erg) {
	/** @type {{ barcode: string, meldung: string }[]} */
	const pruefen = [];
	if (erg.ergebnis === 'nicht_gebucht' || erg.ergebnis === 'veraltet') {
		pruefen.push({
			barcode: posten.barcode,
			meldung: erg.grund ? `nicht gebucht, Grund: ${erg.grund}` : 'nicht gebucht'
		});
	} else if (erg.ergebnis === 'umgebucht') {
		pruefen.push({
			barcode: posten.barcode,
			meldung: 'lag bei jemand anderem, dort zurückgenommen und neu ausgeliehen'
		});
	} else {
		const gebucht = erg.daten?.type;
		const mitPerson = Boolean(posten.leser_id || posten.ausweis_barcode);
		const wieAmNetz = posten.art === 'ausleihe' && gebucht === 'rueckgabe' && mitPerson;
		if (OHNE_AUSLEIHE[gebucht]) {
			if (posten.art === 'ausleihe') {
				pruefen.push({ barcode: posten.barcode, meldung: OHNE_AUSLEIHE[gebucht] });
			}
		} else if (gebucht && gebucht !== posten.art && !wieAmNetz) {
			pruefen.push({
				barcode: posten.barcode,
				meldung: `als ${nenne(posten.art)} gescannt, der Server buchte ${nenne(gebucht)}`
			});
		}
	}

	for (const meldung of offeneAufgaben(erg)) pruefen.push({ barcode: posten.barcode, meldung });
	return pruefen;
}

// Bei „bereits_gebucht" stehen die Aufgaben in der Antwort des Online-Versands, die nie ankam: Die Theke
// hat sie niemandem gesagt.
/** @param {any} erg @returns {string[]} */
function offeneAufgaben(erg) {
	const daten = erg.daten ?? {};
	// Eine Ausleihe hat das Buch dem mitgegeben, für den es bereitlag.
	const wartet = daten.has_vormerkung && daten.type !== 'ausleihe';
	return [
		wartet || erg.abholfach_fuer ? abholfachSatz(erg.abholfach_fuer || daten.vormerkung_user) : '',
		regalfreigabeSatz(daten),
		erg.aufsicht_informieren || daten.aufsicht_informieren || ''
	].filter(Boolean);
}
