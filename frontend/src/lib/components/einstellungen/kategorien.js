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
 * tatsächlich aufruft. Ohne Eintrag gilt manage_settings, „Technik einstellen“. GET und PUT
 * /api/einstellungen lassen beide Rechte der Einstellungen herein, und jedes Feld verlangt beim
 * Speichern das Recht aus seinem Kennzeichen recht in internal/repository/einstellungen_patch.go.
 * Rechte statt eines Rollenvergleichs, denn den erreicht die Berechtigungsseite nicht. Der
 * Menüpunkt „Einstellungen" (menue.js) öffnet sich mit der Vereinigung aller Rechte hier,
 * sonst gäbe es Rechte ohne Tür.
 * @typedef {{ id: string, titel: string, kurz: string, icon: unknown, rechte?: string[] }} Kategorie
 */

/** @type {Kategorie[]} */
export const KATEGORIEN = [
	{
		id: 'schule',
		titel: 'Schule',
		kurz: 'Name, Anschrift, Eigentumsvermerk',
		icon: 'domain',
		rechte: ['manage_school_settings']
	},
	{
		id: 'ausleihe',
		titel: 'Ausleihe & Fristen',
		kurz: 'Fristen, Limits, Ferien-Leseclub, Schülerkonto',
		icon: 'calendar_clock',
		rechte: ['manage_school_settings']
	},
	{
		id: 'mahnwesen',
		titel: 'Mahnwesen',
		kurz: 'Automatische Ausleihsperre',
		icon: 'notifications_active',
		rechte: ['manage_school_settings']
	},
	{
		// GET, POST und DELETE /api/klassen-mapping verlangen assign_class_teachers.
		id: 'routing',
		titel: 'Klassenleitungen',
		kurz: 'Klasse → Lehrkraft',
		icon: 'route',
		rechte: ['assign_class_teachers']
	},
	{
		id: 'bestellwesen',
		titel: 'Bestellwesen',
		kurz: 'Bedarfswarnung und Preise',
		icon: 'shopping_cart',
		rechte: ['manage_school_settings']
	},
	{
		// Konfiguration, keine Tagesarbeit, deshalb hier und nicht im Bestellwesen. POST, PUT und
		// DELETE /api/lieferanten verlangen manage_suppliers (routen_bestellung.go).
		id: 'lieferanten',
		titel: 'Lieferanten',
		kurz: 'Händler, Kundennummern, Hauptlieferant',
		icon: 'local_shipping',
		rechte: ['manage_suppliers']
	},
	{
		// Angaben für den Schadensersatz-Bescheid (Migration 110). Kein eigenes Recht:
		// Das sind Schulstammdaten wie Name und Anschrift (Kategorie „Schule"), also
		// manage_school_settings. Wer einen Bescheid ERSTELLEN darf, ist eine andere Frage — die
		// entscheidet die Route, nicht diese Kategorie.
		id: 'schadensersatz',
		titel: 'Schadensersatz',
		kurz: 'Grundlage der Berechnung, Referenznummer, Frist, Zahlungsweg',
		icon: 'receipt',
		rechte: ['manage_school_settings']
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
		icon: 'mail',
		// Postausgang und Webmail → manage_settings, die Vorlagen → edit_mail_templates.
		rechte: ['manage_settings', 'edit_mail_templates']
	},
	{
		// Bei den anderen seltenen Eingriffen, kein eigener Menüpunkt: Das Werkzeug wird fast
		// nie gebraucht.
		id: 'lmf',
		titel: 'LMF-Aktionen',
		kurz: 'Massenverlängerung je Klasse',
		icon: 'schedule',
		// POST /api/ausleihen/global-extend-lmf verlangt edit_lmf_plan (die Klassenliste,
		// GET /api/klassen, nur eine Anmeldung): Eine ganze Klasse verlängert, wer die Termine
		// plant. Ohne diese Zeile stünde die Kategorie jedem mit manage_settings offen.
		rechte: ['edit_lmf_plan']
	},
	{
		id: 'daten',
		titel: 'Datenverwaltung',
		kurz: 'Import, Export, Offline-Sicherungen',
		icon: 'database',
		// Listenimport → import_export_books, Export → export_books, die Übernahme aus der bisherigen Bibliothekssoftware →
		// import_altsoftware. Die Offline-Sicherungen zeigt die Seite dazu nur, wer an der Theke buchen
		// darf (perform_actions).
		rechte: ['import_export_books', 'export_books', 'import_altsoftware']
	},
	{
		// Eine eigene Kategorie der Einstellungen, nicht in der Datenverwaltung vergraben. Der
		// Titel ist ein anderer als der des LMF-Plans („Schuljahreswechsel" im System-Menü), die
		// id bleibt: Die Route /einstellungen kennt sie.
		id: 'schuljahr',
		titel: 'LUSD & Versetzung',
		kurz: 'LUSD-Abgleich, Versetzung, Sommerferien',
		icon: 'school',
		// LUSD → import_students, Versetzung → promote_students, Sommerferien →
		// manage_school_settings; eines genügt.
		rechte: ['import_students', 'promote_students', 'manage_school_settings']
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
		icon: 'monitor_heart',
		rechte: ['view_system_status']
	},
	{
		// Neben der Betriebsbereitschaft, nicht in ihr: Sie nennt Zustände, das Log Ereignisse.
		id: 'fehler',
		titel: 'Fehler im Log',
		kurz: 'Was ist im Betrieb schiefgegangen?',
		icon: 'assignment_late',
		rechte: ['view_system_status']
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
