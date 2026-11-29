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

import { hatRecht } from '../../menue.js';

/**
 * `rechte`: Eines der genannten Rechte genügt, das der Routen, die die Kategorie
 * tatsächlich aufruft. Ohne Eintrag gilt manage_settings (GET/PUT /api/einstellungen).
 * Rechte statt eines Rollenvergleichs, denn den erreicht die Berechtigungsseite nicht. Der
 * Menüpunkt „Einstellungen" (menue.js) öffnet sich mit der Vereinigung aller Rechte hier,
 * sonst gäbe es Rechte ohne Tür.
 * @typedef {{ id: string, titel: string, kurz: string, icon: unknown, rechte?: string[] }} Kategorie
 */

/** @type {Kategorie[]} */
export const KATEGORIEN = [
	{ id: 'schule', titel: 'Schule', kurz: 'Name, Anschrift, Eigentumsvermerk', icon: 'domain' },
	{
		id: 'ausleihe',
		titel: 'Ausleihe & Fristen',
		kurz: 'Fristen, Limits, Ferien-Leseclub',
		icon: 'calendar_clock'
	},
	{
		id: 'mahnwesen',
		titel: 'Mahnwesen',
		kurz: 'Automatische Ausleihsperre',
		icon: 'notifications_active'
	},
	{ id: 'routing', titel: 'Klassenleitungen', kurz: 'Klasse → Lehrkraft', icon: 'route' },
	{
		id: 'bestellwesen',
		titel: 'Bestellwesen',
		kurz: 'Bedarfswarnung und Preise',
		icon: 'shopping_cart'
	},
	{
		// Konfiguration, keine Tagesarbeit, deshalb hier und nicht im Bestellwesen. Rechte wie
		// die Lieferanten-Routen in routen_bestellung.go: Schreiben verlangt create_orders.
		id: 'lieferanten',
		titel: 'Lieferanten',
		kurz: 'Händler, Kundennummern, Hauptlieferant',
		icon: 'local_shipping',
		rechte: ['create_orders']
	},
	{
		// Pflege der Schlagworte am Titel (docs/OFFEN.md 4.20, Migration 143). Recht wie die
		// Türen /api/schlagworte/* in routen_system.go: edit_books, wie die Systematik.
		id: 'schlagworte',
		titel: 'Schlagworte',
		kurz: 'Umbenennen, zusammenführen, Verweise, Filter',
		icon: 'label',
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
		icon: 'receipt'
	},
	{
		id: 'datenschutz',
		titel: 'Datenschutz & Sitzung',
		kurz: 'Löschfristen, Sperrbildschirm',
		icon: 'verified_user'
	},
	{
		id: 'erreichbarkeit',
		titel: 'Erreichbarkeit & Alarme',
		kurz: 'Öffentliche Adresse, Alarm-Mails',
		icon: 'public'
	},
	{
		id: 'mail',
		titel: 'Mail',
		kurz: 'Postausgang, Vorlagen, Adressen aus dem Webmail',
		icon: 'mail'
	},
	{
		// Bei den anderen seltenen Eingriffen, kein eigener Menüpunkt: Das Werkzeug wird fast
		// nie gebraucht.
		id: 'lmf',
		titel: 'LMF-Aktionen',
		kurz: 'Massenverlängerung je Klasse',
		icon: 'schedule',
		// POST /api/ausleihen/global-extend-lmf verlangt extend_loans (die Klassenliste,
		// GET /api/klassen, nur eine Anmeldung). Ohne diese Zeile stand die Kategorie jedem
		// mit manage_settings offen, mit 403 beim Ausführen.
		rechte: ['extend_loans']
	},
	{
		id: 'daten',
		titel: 'Datenverwaltung',
		kurz: 'Import, Export, Offline-Sicherungen',
		icon: 'database',
		// Listenimport und Export → edit_books, die Übernahme aus Altsoftware → manage_settings. Die
		// Offline-Sicherungen zeigt die Seite jedem, der sie öffnet.
		rechte: ['manage_inventory', 'edit_books', 'manage_settings']
	},
	{
		// Eine eigene Kategorie der Einstellungen, nicht in der Datenverwaltung vergraben. Der
		// Titel ist ein anderer als der des LMF-Plans („Schuljahreswechsel" im System-Menü), die
		// id bleibt: Die Route /einstellungen kennt sie.
		id: 'schuljahr',
		titel: 'LUSD & Versetzung',
		kurz: 'LUSD-Abgleich, Versetzung, Sommerferien',
		icon: 'school',
		// LUSD → import_students, Versetzung → manage_students_admin, Sommerferien →
		// manage_settings; eines genügt.
		rechte: ['import_students', 'manage_students_admin', 'manage_settings']
	},
	{
		id: 'sicherung',
		titel: 'Sicherung',
		kurz: 'Nächtliche Sicherung an oder aus',
		icon: 'backup'
	},
	{
		id: 'betrieb',
		titel: 'Betriebsbereitschaft',
		kurz: 'Eingerichtet, aber nicht in Betrieb?',
		icon: 'monitor_heart'
	},
	{
		// Neben der Betriebsbereitschaft, nicht in ihr: Sie nennt Zustände, das Log Ereignisse.
		id: 'fehler',
		titel: 'Fehler im Log',
		kurz: 'Was ist im Betrieb schiefgegangen?',
		icon: 'assignment_late'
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
