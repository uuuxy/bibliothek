import { apiFetch } from '../../apiFetch.js';
import { schule } from '../../stores/schule.svelte.js';

/**
 * Der Demo-Zugang zum Vorführen: Er öffnet den Katalog als erfundenes Kind. Alle Antworten zu seinem
 * Konto gibt der Browser, in der Datenbank steht nichts; neu geladen ist alles wie am Anfang. Es gibt ihn
 * nur auf einem Server mit SCHUELERANSICHT=true (docs/DEPLOYMENT.md).
 *
 * @typedef {import('./schuelerkontoAnfragen.js').Ausleihe} Ausleihe
 * @typedef {import('./schuelerkontoAnfragen.js').Buch} Buch
 * @typedef {import('./schuelerkontoAnfragen.js').Schuelerkonto} Schuelerkonto
 */

/** Benutzername und Passwort, wie sie unter der Anmeldung stehen. Den Server erreichen sie nie. */
export const DEMO_ZUGANG = 'demo';

/** @param {string} benutzername @param {string} passwort */
export const istDemoZugang = (benutzername, passwort) =>
	schule.schueleransicht &&
	[benutzername, passwort].every((eingabe) => eingabe.toLowerCase() === DEMO_ZUGANG);

/** Wie die Vorgaben der Einstellungen: zweimal um 21 Tage. */
const VERLAENGERUNGEN = 2;
const VERLAENGERN_TAGE = 21;

/** Der Tag, bis Mitternacht wie eine Frist des Servers. @param {number} tage @param {string} [ab] */
function inTagen(tage, ab) {
	const tag = ab ? new Date(ab) : new Date();
	tag.setDate(tag.getDate() + tage);
	tag.setHours(23, 59, 59, 0);
	return tag.toISOString();
}

/** Der letzte Tag des Schuljahrs, solange behält ein Kind sein Schulbuch. */
function schuljahrEnde() {
	const heute = new Date();
	const ende = new Date(heute.getFullYear(), 5, 23, 23, 59, 59);
	if (ende < heute) ende.setFullYear(ende.getFullYear() + 1);
	return ende.toISOString();
}

/**
 * Das Buch mit Kennung und Cover aus dem Katalog, damit die Suche es wiedererkennt.
 * @param {string} titel @param {string} isbn @returns {Promise<Buch>}
 */
async function buch(titel, isbn) {
	/** @type {Buch} */
	const erfunden = { id: isbn, titel, isbn };
	try {
		const res = await apiFetch(`/api/public/opac/suche?q=${isbn}`);
		if (!res.ok) return erfunden;
		/** @type {Buch[]} */
		const treffer = await res.json();
		const { id, cover_url } = treffer.find((t) => t.isbn === isbn) ?? erfunden;
		return { ...erfunden, id, cover_url };
	} catch {
		return erfunden;
	}
}

/**
 * @param {Buch} buch @param {string} barcode_id @param {string} rueckgabe_frist
 * @param {Partial<Ausleihe>} verlaengern @returns {Ausleihe}
 */
const ausleihe = ({ id, ...angaben }, barcode_id, rueckgabe_frist, verlaengern) => ({
	...angaben,
	...verlaengern,
	ausleihe_id: id,
	barcode_id,
	ist_geraet: false,
	rueckgabe_frist
});

/** @param {Buch} buch @param {string} erstellt_am */
const vormerkung = ({ id, titel, isbn, cover_url }, erstellt_am) => ({
	id,
	titel_id: id,
	titel,
	isbn,
	cover_url,
	status: 'wartend',
	erstellt_am
});

/** @returns {Promise<Schuelerkonto>} */
async function legeAn() {
	const [tagebuch, huehner, mathematik, ringe] = await Promise.all([
		buch('Gregs Tagebuch 19 - So ein Schlamassel!', '9783833909214'),
		buch('Die Wilden Hühner - Jungsalarm', '9783791504926'),
		buch('Mathematik 6', '9783141518696'),
		buch('Der Herr der Ringe 1 - Die Gefährten', '9783608935417')
	]);
	const moeglich = {
		verlaengerbarkeit: 'moeglich',
		verlaengerungen: 0,
		noch_verlaengerbar: VERLAENGERUNGEN
	};
	return {
		demo: true,
		name: 'Mia Muster',
		klasse: '6b',
		ausleihen: [
			ausleihe(tagebuch, 'B-00412', inTagen(9), moeglich),
			ausleihe(huehner, 'B-00877', inTagen(16), moeglich),
			ausleihe(mathematik, 'B-01530', schuljahrEnde(), { verlaengerbarkeit: 'schulbuch' })
		],
		vormerkungen: [vormerkung(ringe, inTagen(-4))]
	};
}

/** @param {Ausleihe} a @returns {Ausleihe} */
function verlaengert(a) {
	const noch = (a.noch_verlaengerbar ?? 0) - 1;
	return {
		...a,
		rueckgabe_frist: inTagen(VERLAENGERN_TAGE, a.rueckgabe_frist),
		verlaengerungen: (a.verlaengerungen ?? 0) + 1,
		noch_verlaengerbar: noch,
		verlaengerbarkeit: noch > 0 ? 'moeglich' : 'hoechstzahl'
	};
}

/** @param {object | undefined} daten */
const antworte = (daten) => new Response(JSON.stringify(daten));

/** Das Konto des erfundenen Kindes; es antwortet wie die Türen unter /api/public/schuelerkonto. */
export function erzeugeBeispielkonto() {
	/** @type {Schuelerkonto | null} */
	let konto = null;

	return {
		/** @param {string} pfad @param {string} methode @param {Buch} [vorgemerkt] */
		async frage(pfad, methode, vorgemerkt) {
			konto ??= await legeAn();
			const id = pfad.split('/')[2];
			if (methode === 'DELETE') {
				konto = { ...konto, vormerkungen: konto.vormerkungen.filter((v) => v.id !== id) };
			} else if (vorgemerkt) {
				const neu = vormerkung(vorgemerkt, new Date().toISOString());
				konto = { ...konto, vormerkungen: [...konto.vormerkungen, neu] };
			} else if (id) {
				const ausleihen = konto.ausleihen.map((a) => (a.ausleihe_id === id ? verlaengert(a) : a));
				konto = { ...konto, ausleihen };
				return antworte(ausleihen.find((a) => a.ausleihe_id === id));
			}
			return antworte(konto);
		}
	};
}
