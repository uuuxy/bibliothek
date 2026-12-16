// Die Rubriken der LUSD-Vorschau — Text und Ton je Kategorie, getrennt von der
// Ansicht (LusdVorschau.svelte). Reine Daten: Was der Server liefert, heißt hier so, wie
// der Admin es lesen soll, und steht in der Gruppe, in der er es sucht.

import { anzahlText } from '../../utils/format.js';
import { klassenleitungsRubriken } from './lusdKlassenleitungen.js';

/**
 * @typedef {{ id: string, vorname: string, nachname: string, alte_klasse?: string, neue_klasse?: string }} StudentDiff
 * @typedef {{ schueler_id: string, lusd_id: string, vorname: string, nachname: string, geburtsdatum: string, alte_klasse?: string, neue_klasse?: string }} AdoptionDiff
 * @typedef {{ zeile: number, schueler_id: string, alt_vorname: string, alt_nachname: string, alt_klasse: string, alt_geburtsdatum?: string, neu_vorname: string, neu_nachname: string, neu_klasse: string, neu_geburtsdatum?: string, grund: string, sicher: boolean, war_abgaenger: boolean, bestaetigt: boolean }} UmbenennungDiff
 * @typedef {{ modus: 'lusd_id' | 'name_geburtsdatum' | 'name', new_students: StudentDiff[], class_changes: StudentDiff[], adoptions: AdoptionDiff[], rueckkehrer: StudentDiff[], graduates: StudentDiff[], nicht_im_export: StudentDiff[], nicht_abgleichbar: StudentDiff[], mehrdeutig: StudentDiff[], umbenennungen: UmbenennungDiff[], karenz_tage: number, total_csv_records: number, active_db_students: number, skipped_no_id: number, dubletten_in_datei: number, dubletten_abweichend?: StudentDiff[], klassenleitungen?: import('./lusdKlassenleitungen.js').KlassenleitungenVorschau | null }} LusdPreviewResult
 * @typedef {{ key: string, gruppe: 'klaeren' | 'aendert' | 'bleibt', label: string, hint: string, items: StudentDiff[], valueClass: string }} Rubrik
 */

/**
 * Text und Ton je Zuordnungsstufe — die unsicherste Stufe wird als Warnung gezeigt.
 * @param {LusdPreviewResult['modus'] | undefined} modus
 */
export function modusInfo(modus) {
	switch (modus) {
		case 'name_geburtsdatum':
			return {
				warn: false,
				text: 'Zuordnung über Name und Geburtsdatum, weil die Datei keine Schüler-ID enthält. Umbenannte oder korrigierte Schüler schlägt die Vorschau unten als Paare vor.'
			};
		case 'name':
			return {
				warn: true,
				text: 'Zuordnung nur über Vor- und Nachname, die Datei enthält weder Schüler-ID noch Geburtsdatum. Namensgleiche Schüler werden nicht zugeordnet, sondern unten als „mehrdeutig“ gemeldet. Sicherer: das Geburtsdatum mit exportieren.'
			};
		default:
			return { warn: false, text: 'Zuordnung über die LUSD-ID' };
	}
}

/**
 * Was der Abgänger-Lauf mit den Betroffenen tut — hängt an der Karenzzeit.
 * @param {number} karenzTage
 * @param {boolean} [darfKarenz]  Das Konto öffnet „Datenschutz & Sitzung“ (manage_settings); sonst
 *   nennt der Satz das Recht statt des Wegs.
 */
export function abgaengerHinweis(karenzTage, darfKarenz = false) {
	const weg = darfKarenz
		? ', einstellbar unter Einstellungen › Datenschutz & Sitzung'
		: '; die Karenz einzustellen braucht das Recht „Technik einstellen“';
	return karenzTage > 0
		? `Fehlen in der Datei und werden als Ehemalige gesperrt; ohne offene Vorgänge nach ${anzahlText(karenzTage, 'Tag', 'Tagen')} Karenz anonymisiert${weg}`
		: 'Fehlen in der Datei und werden als Ehemalige markiert; ohne offene Vorgänge sofort anonymisiert, weil die Karenzzeit 0 ist';
}

/**
 * Zwei Zeilen mit demselben Schlüssel, aber verschiedenen Klassen: Die spätere gilt.
 * Ohne Schüler-ID kann das ein Schulformwechsler sein, den LUSD doppelt führt — oder zwei
 * Schüler gleichen Namens mit einem Tippfehler im Geburtsdatum. Mit ID ist es dieselbe
 * Person, nur die Klasse ist zu prüfen.
 * @param {LusdPreviewResult['modus'] | undefined} modus
 */
export function dublettenHinweis(modus) {
	return modus === 'lusd_id'
		? 'Dieselbe LUSD-ID zweimal mit verschiedenen Klassen, die spätere Zeile gilt'
		: 'Gleicher Name und Geburtsdatum zweimal, in verschiedenen Klassen, die spätere Zeile gilt. Sind es zwei Schüler, das Geburtsdatum in der Datei prüfen.';
}

/**
 * Die Zahlen über der Vorschau, je mit ihrem Ton: Datei und Bestand, dazu übersprungene und
 * doppelte Zeilen, wenn es sie gibt.
 * @param {LusdPreviewResult} r
 * @returns {{ text: string, ton: string }[]}
 */
export function dateiZahlen(r) {
	const teile = [
		{ text: `${anzahlText(r.total_csv_records, 'Zeile', 'Zeilen')} in der Datei`, ton: '' },
		{
			text: `${anzahlText(r.active_db_students, 'aktiver Schüler', 'aktive Schüler')} im Bestand`,
			ton: ''
		}
	];
	if (r.skipped_no_id > 0)
		teile.push({
			text: `${anzahlText(r.skipped_no_id, 'Zeile ohne LUSD-ID wird', 'Zeilen ohne LUSD-ID werden')} übersprungen`,
			ton: 'text-warning text-body-small-emphasized'
		});
	if (r.dubletten_in_datei > 0)
		teile.push({
			text: `${anzahlText(r.dubletten_in_datei, 'doppelte Zeile', 'doppelte Zeilen')} zusammengelegt, die letzte gilt`,
			ton: 'text-body-small-emphasized'
		});
	return teile;
}

/**
 * Die Rubriken, innerhalb ihrer Gruppe in Anzeigereihenfolge.
 * @param {LusdPreviewResult} r
 * @param {boolean} [darfKarenz]  wie bei abgaengerHinweis
 * @param {boolean} [darfZuordnen]  wie bei klassenleitungsRubriken
 * @returns {Rubrik[]}
 */
export function rubriken(r, darfKarenz = false, darfZuordnen = false) {
	return [
		{
			key: 'new',
			gruppe: 'aendert',
			label: 'Neue Schüler',
			hint: 'Werden neu angelegt',
			items: r.new_students || [],
			valueClass: 'text-success'
		},
		{
			key: 'adoptions',
			gruppe: 'aendert',
			label: 'Zusammengeführt',
			hint: 'Bestehende Schüler, die der Export eindeutig trifft: ohne LUSD-ID, etwa von Hand oder aus der bisherigen Bibliothekssoftware angelegt, bekommen sie die ID, ohne Geburtsdatum das Datum aus dem Export nachgetragen, kein Duplikat',
			items: (r.adoptions || []).map((a) => ({ ...a, id: a.schueler_id })),
			valueClass: 'text-primary'
		},
		{
			key: 'changes',
			gruppe: 'aendert',
			label: 'Klassenwechsel',
			hint: 'Bestehende Schüler mit geänderter Klasse',
			items: r.class_changes || [],
			valueClass: 'text-primary'
		},
		{
			key: 'returners',
			gruppe: 'aendert',
			label: 'Rückkehrer',
			hint: 'Ehemalige, die wieder im Export stehen, werden reaktiviert',
			items: r.rueckkehrer || [],
			valueClass: 'text-primary'
		},
		{
			key: 'graduates',
			gruppe: 'aendert',
			label: 'Ehemalige',
			// Rückfall 90, nicht 0: So rechnet der Server ohne Einstellung
			// (AbgaengerKarenzTageVorgabe). Eine 0 hier versprach „sofort anonymisiert“ — und log.
			hint: abgaengerHinweis(r.karenz_tage ?? 90, darfKarenz),
			items: r.graduates || [],
			valueClass: 'text-error'
		},
		{
			key: 'notInExport',
			gruppe: 'bleibt',
			label: 'Nicht im Export',
			hint: 'Standen noch nie in einem LUSD-Export, etwa Handanlagen und Gastschüler, und bleiben unverändert',
			items: r.nicht_im_export || [],
			valueClass: 'text-on-surface-variant'
		},
		{
			key: 'unmatchable',
			gruppe: 'klaeren',
			label: 'Nicht abgleichbar',
			hint: 'Ohne Geburtsdatum im Bestand und nicht eindeutig über den Namen zuzuordnen, bleiben unverändert; Geburtsdatum im Profil nachtragen',
			items: r.nicht_abgleichbar || [],
			valueClass: 'text-on-surface-variant'
		},
		{
			key: 'mergedRows',
			gruppe: 'klaeren',
			label: 'Doppelt in der Datei',
			hint: dublettenHinweis(r.modus),
			items: r.dubletten_abweichend || [],
			valueClass: 'text-on-surface-variant'
		},
		{
			key: 'ambiguous',
			gruppe: 'klaeren',
			label: 'Mehrdeutig',
			hint: 'Gleicher Name mehrfach in der Datei oder im Bestand, wird nicht angefasst, bitte von Hand klären',
			items: r.mehrdeutig || [],
			valueClass: 'text-error'
		},
		...klassenleitungsRubriken(r.klassenleitungen, darfZuordnen)
	];
}

/**
 * Vorauswahl der Umbenennungs-Paare: „sicher" ist angekreuzt, „vermutlich" nicht.
 * @param {UmbenennungDiff[]} paare
 * @returns {number[]}
 */
export function vorausgewaehlteZeilen(paare) {
	return paare.filter((p) => p.sicher).map((p) => p.zeile);
}

/**
 * Der Formularwert, den der Import erwartet: die gewählten Paare als JSON.
 * @param {UmbenennungDiff[]} paare
 * @param {{ has: (zeile: number) => boolean }} gewaehlt
 */
export function umbenennungenFormwert(paare, gewaehlt) {
	const wahl = paare
		.filter((p) => gewaehlt.has(p.zeile))
		.map((p) => ({ zeile: p.zeile, schueler_id: p.schueler_id }));
	return wahl.length ? JSON.stringify(wahl) : '';
}
