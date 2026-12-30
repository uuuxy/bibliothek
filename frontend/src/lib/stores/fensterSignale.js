// Signale zwischen den Fenstern eines Browsers: für die Sperre nach Inaktivität und für die
// Warteschlange der Theke.
//
// Die Anmeldung gehört dem ganzen Browser (ein Cookie), und der Server sperrt sie als Ganzes.
// Ohne diese Signale sperrte ein Fenster, das niemand benutzt, die Arbeit im Fenster daneben.
// Auch die Warteschlange gehört dem Browser, wie viel darin wartet, merkt sich aber jedes Fenster.
// Entschieden wird hier nichts: Ob gesperrt ist, sagt der Server, was wartet, die Warteschlange.
// Ein Signal heißt nur „sieh nach".

const SPERRE = 'bibliothek.sperre';
const AKTIVITAET = 'bibliothek.aktivitaet';
const WARTESCHLANGE = 'bibliothek.warteschlange';

/** @param {string} schluessel @param {string} wert */
function sende(schluessel, wert) {
	try {
		localStorage.setItem(schluessel, wert);
	} catch {
		/* Ohne Speicher (privates Fenster) bleibt jedes Fenster für sich; der Server sperrt trotzdem. */
	}
}

/** @param {number} jetzt */
export function meldeAktivitaet(jetzt) {
	sende(AKTIVITAET, String(jetzt));
}

/** Wann in diesem Browser zuletzt jemand die Anwendung bedient hat; 0, wenn nichts vermerkt ist. */
export function leseAktivitaet() {
	try {
		return Number(localStorage.getItem(AKTIVITAET)) || 0;
	} catch {
		return 0;
	}
}

/**
 * Ob seit einem Zeitpunkt so viele Minuten vergangen sind; 0 Minuten heißt aus.
 * @param {number} minuten @param {number} seit
 */
export const minutenVorbei = (minuten, seit) =>
	minuten > 0 && Date.now() - seit >= minuten * 60_000;

/**
 * Ob so viele Minuten lang niemand die Anwendung bedient hat. Ist nichts vermerkt, gilt die Frist
 * als vorbei.
 * @param {number} minuten
 * @param {number} [hier]  letzte Bedienung in diesem Fenster; sie zählt auch ohne Speicher
 */
export function fristVorbei(minuten, hier = 0) {
	return minutenVorbei(minuten, hier) && minutenVorbei(minuten, leseAktivitaet());
}

/**
 * Sagt den anderen Fenstern, dass die Anmeldung am Server gesperrt oder aufgeschlossen wurde.
 * Der Zeitpunkt macht jedes Signal zu einem neuen Wert — nur dann feuert `storage`.
 * @param {boolean} gesperrt
 */
export function meldeSperre(gesperrt) {
	sende(SPERRE, `${gesperrt ? 'gesperrt' : 'offen'}:${Date.now()}`);
}

/** Sagt den anderen Fenstern, dass in der Warteschlange mehr oder weniger wartet als eben. */
export function meldeWarteschlange() {
	sende(WARTESCHLANGE, String(Date.now()));
}

/**
 * Meldet, wenn ein anderes Fenster etwas eingereiht oder nachgebucht hat.
 * @param {() => void} beiAenderung
 */
export function beobachteWarteschlange(beiAenderung) {
	window.addEventListener('storage', (e) => {
		if (e.key === WARTESCHLANGE) beiAenderung();
	});
}

/**
 * Meldet, was in den anderen Fenstern dieses Browsers geschieht, und liefert die Abmeldung.
 * Das eigene Fenster hört sich dabei nicht selbst: `storage` feuert nur in den anderen.
 * @param {{ beiSperre: () => void, beiEntsperrt: () => void, beiAktivitaet: () => void }} zuhoerer
 * @returns {() => void}
 */
export function beobachteAndereFenster(zuhoerer) {
	/** @param {StorageEvent} e */
	const handler = (e) => {
		if (e.key === SPERRE) {
			if (e.newValue?.startsWith('gesperrt:')) zuhoerer.beiSperre();
			else zuhoerer.beiEntsperrt();
		} else if (e.key === AKTIVITAET) {
			zuhoerer.beiAktivitaet();
		}
	};
	window.addEventListener('storage', handler);
	return () => window.removeEventListener('storage', handler);
}
