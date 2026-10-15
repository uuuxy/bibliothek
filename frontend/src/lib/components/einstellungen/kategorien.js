// Das Verzeichnis der Einstellungs-Kategorien: was in der Liste links steht, in
// welcher Reihenfolge, und wer es sehen darf.
//
// Die Reihenfolge ist die des Arbeitsalltags: erst was die Schule ausmacht, dann der
// laufende Betrieb, zuletzt Technik und Kontrolle. Der Beitext ist eine ZEILE — er
// beantwortet die Frage, die einen auf diese Seite geführt hat ("wo stelle ich die
// Mahnfrist ein?"), ohne dass man alle Kategorien durchklickt.
//
// Hier stehen bewusst nur Daten, keine Komponenten: Welche Kategorie welches Bauteil
// rendert, steht sichtbar in KategorieDetail.svelte. Eine Liste von Komponenten in
// einer .js-Datei würde diese Bauteile zudem vor dem Verwaisten-Test verstecken
// (frontend-hygiene.test.js sucht echte Importe).
import {
	Activity,
	BellRing,
	CalendarClock,
	Clock,
	Database,
	Globe,
	GraduationCap,
	Mail,
	Route,
	Receipt,
	School,
	ShieldCheck,
	ShoppingCart,
	Tags,
	Truck
} from '@lucide/svelte';

import { hatRecht } from '../../menue.js';

/**
 * `rechte`: EINES der genannten Rechte genügt — das der Routen, die die Kategorie
 * tatsächlich aufruft. Ohne Eintrag gilt manage_settings (GET/PUT /api/einstellungen).
 * Bis 24.08.2026 stand hier `nurAdmin`, ein Rollenvergleich, den die Berechtigungsseite
 * nicht erreichte. Der Menüpunkt „Einstellungen" (menue.js) öffnet sich mit der
 * Vereinigung aller Rechte hier — sonst gäbe es Rechte ohne Tür.
 * @typedef {{ id: string, titel: string, kurz: string, icon: unknown, rechte?: string[] }} Kategorie
 */

/** @type {Kategorie[]} */
export const KATEGORIEN = [
	{ id: 'schule', titel: 'Schule', kurz: 'Name, Anschrift, Eigentumsvermerk', icon: School },
	{
		id: 'ausleihe',
		titel: 'Ausleihe & Fristen',
		kurz: 'Fristen, Limits, Ferien-Leseclub',
		icon: CalendarClock
	},
	{ id: 'mahnwesen', titel: 'Mahnwesen', kurz: 'Automatische Ausleihsperre', icon: BellRing },
	{ id: 'routing', titel: 'Mahnwesen-Routing', kurz: 'Klasse → Lehrkraft', icon: Route },
	{
		id: 'bestellwesen',
		titel: 'Bestellwesen',
		kurz: 'Bedarfswarnung und Preise',
		icon: ShoppingCart
	},
	{
		// Bis 25.08.2026 ein Reiter im Bestellungs-Workspace (entschieden: das
		// ist Konfiguration, keine Tagesarbeit). Rechte wie die Lieferanten-Routen in
		// routen_bestellung.go: Schreiben verlangt create_orders.
		id: 'lieferanten',
		titel: 'Lieferanten',
		kurz: 'Händler, Kundennummern, Hauptlieferant',
		icon: Truck,
		rechte: ['create_orders']
	},
	{
		// Pflege der Schlagworte am Titel (docs/OFFEN.md 4.20, Migration 143). Recht wie die
		// Türen /api/schlagworte/* in routen_system.go: edit_books, wie die Systematik.
		id: 'schlagworte',
		titel: 'Schlagworte',
		kurz: 'Umbenennen, zusammenführen, Verweise, Filter',
		icon: Tags,
		rechte: ['edit_books']
	},
	{
		// Angaben für den Schadensersatz-Bescheid (Migration 110). Kein eigenes Recht:
		// Das sind Schulstammdaten wie Name und Anschrift (Kategorie „Schule"), also
		// manage_settings. Wer einen Bescheid ERSTELLEN darf, ist eine andere Frage — die
		// entscheidet die Route, nicht diese Kategorie.
		id: 'schadensersatz',
		titel: 'Schadensersatz',
		kurz: 'Grundlage der Berechnung, Referenznummer, Frist, Zahlungsweg',
		icon: Receipt
	},
	{
		id: 'datenschutz',
		titel: 'Datenschutz & Sitzung',
		kurz: 'Löschfristen, Sperrbildschirm',
		icon: ShieldCheck
	},
	{
		id: 'erreichbarkeit',
		titel: 'Erreichbarkeit & Alarme',
		kurz: 'Öffentliche Adresse, Alarm-Mails',
		icon: Globe
	},
	{ id: 'mail', titel: 'Mail', kurz: 'Postausgang und Vorlagen', icon: Mail },
	{
		// Bis 24.08.2026 ein eigener Menüpunkt unter „System" (davor „Verwaltung") —
		// zweimal verschoben, weil das Werkzeug "fast nie" gebraucht wird. Jetzt wohnt
		// es bei den anderen seltenen Eingriffen; die alte Adresse /lmf-aktionen
		// leitet hierher (Router.svelte).
		id: 'lmf',
		titel: 'LMF-Aktionen',
		kurz: 'Massenverlängerung je Klasse',
		icon: Clock,
		// POST /api/ausleihen/global-extend-lmf verlangt edit_books (die Klassenliste
		// dazu view_students). Ohne diese Zeile stand die Kategorie jedem mit
		// manage_settings offen — mit leerer Klassenliste und 403 beim Ausführen.
		rechte: ['edit_books']
	},
	{
		id: 'daten',
		titel: 'Datenverwaltung',
		kurz: 'Import, Export, Offline-Sicherungen',
		icon: Database,
		// Altsoftware-/Bestandsimport, Cover-Abgleich → manage_inventory; Export → edit_books.
		rechte: ['manage_inventory', 'edit_books']
	},
	{
		// Eigene Kategorie (entschieden am 24.08.2026): gehört ins System-Menü unter
		// Einstellungen — aber nicht in der Datenverwaltung zwischen Altsoftware-Import und
		// Cover-Abgleich vergraben, wo es bis dahin stand. Am 05.09.2026 abends war die
		// Kategorie kurz als Reiter einer Sammelseite unter Verwaltung; Absprache: „der LUSD-
		// Import gehört unter Einstellungen, da war er ja auch vorher". Hieß bis 06.09.
		// „Schuljahreswechsel" — derselbe Name wie der LMF-Plan im System-Menü (Absprache:
		// „dringend umbenennen"). Die id bleibt, die Route /einstellungen kennt sie.
		id: 'schuljahr',
		titel: 'LUSD & Versetzung',
		kurz: 'LUSD-Abgleich, Versetzung, Sommerferien',
		icon: GraduationCap,
		// LUSD → import_students, Versetzung → manage_students_admin, Sommerferien →
		// manage_settings; eines genügt.
		rechte: ['import_students', 'manage_students_admin', 'manage_settings']
	},
	{
		id: 'betrieb',
		titel: 'Betriebsbereitschaft',
		kurz: 'Eingerichtet, aber nicht in Betrieb?',
		icon: Activity
	}
];

/**
 * @param {any} user  authStore.currentUser
 * @returns {Kategorie[]} die Kategorien, deren Routen dieser Benutzer aufrufen darf.
 */
export function sichtbareKategorien(user) {
	return KATEGORIEN.filter((k) => rechteVon(k).some((r) => hatRecht(user, r)));
}

/** @param {Kategorie} k */
export const rechteVon = (k) => k.rechte ?? ['manage_settings'];

/** Alle Rechte, die irgendeine Kategorie öffnen — die Türliste des Menüpunkts. */
export const ALLE_KATEGORIE_RECHTE = [...new Set(KATEGORIEN.flatMap(rechteVon))];
