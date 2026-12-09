// Die Kategorie „Administration & System“ der Rechte-Matrix. rechteKategorien.js setzt sie mit den
// übrigen zusammen; dessen Regel für die Texte gilt auch hier.

export const rechteAdministration = {
	category: 'Administration & System',
	icon: 'settings',
	items: [
		{
			key: 'view_stats',
			label: 'Statistiken anzeigen',
			desc: 'Ausleih-Statistiken und Auswertungen ohne Klarnamen der Schüler einsehen'
		},
		{
			key: 'audit_logs',
			label: 'System-Logs einsehen',
			desc: 'Allgemeines Logbuch der Systemereignisse einsehen. Das Verwaltungsprotokoll braucht zusätzlich „Benutzer & Rechte verwalten“.'
		},
		{
			key: 'audit_details',
			label: 'Theken-Auskunft über gelöschte Exemplare',
			desc: 'Zu einem Buch-Barcode die protokollierte Ausleihhistorie nachschlagen, auch wenn das Exemplar längst gelöscht ist. Nennt Entleiher mit Namen; jeder Abruf wird selbst protokolliert. Der Reiter erscheint unter System-Logs.'
		},
		{
			key: 'manage_settings',
			label: 'Technik einstellen',
			desc: 'Unter Einstellungen Datenschutz & Sitzung, Erreichbarkeit & Alarme, Mail mit Postausgang, Vorlagen und Adressen aus dem Webmail, Sicherung, Betriebsbereitschaft und Fehler im Log; unter Datenverwaltung die Übernahme aus Altsoftware; dazu der Hinweis, wenn die Sicherung ausbleibt'
		},
		{
			key: 'manage_school_settings',
			label: 'Schule und Ausleihregeln einstellen',
			desc: 'Unter Einstellungen Schule, Ausleihe & Fristen, Mahnwesen, Bestellwesen und Schadensersatz, unter LUSD & Versetzung die Sommerferien; im Druck-Center das Design der Ausweise'
		},
		{
			key: 'assign_class_teachers',
			label: 'Klassenleitungen eintragen',
			desc: 'Unter Einstellungen › Klassenleitungen jeder Klasse ihre Lehrkraft zuordnen; an sie gehen die Mahnlisten und die Kontoauszüge der Abgänger'
		},
		{
			key: 'manage_students_admin',
			label: 'Leser endgültig löschen',
			desc: 'Einen Leser sofort und unwiderruflich aus dem Papierkorb löschen, mit dem Knopf „Endgültig löschen“, und, zusammen mit „Leser löschen“, Ehemalige löschen, die noch Bücher oder Geräte haben: Bücher und Geräte werden dabei als Verlust ausgebucht, ohne Forderung. Ohne das Recht löscht der nächtliche Löschjob gelöschte Leser nach 180 Tagen endgültig, sofern nichts mehr offen ist.'
		},
		{
			key: 'promote_students',
			label: 'Versetzung durchführen',
			desc: 'Im Schuljahreswechsel unter Einstellungen › LUSD & Versetzung alle Schüler eine Klasse aufrücken lassen; die Abschlussklassen werden Ehemalige. Das lässt sich nicht zurücknehmen.'
		},
		{
			key: 'disclose_student_data',
			label: 'DSGVO-Auskunft geben',
			desc: 'Die Auskunft nach Art. 15 DSGVO über alle Daten eines Lesers abrufen und drucken, bei einem Leser mit Zugangskonto nur zusammen mit „Benutzer & Rechte verwalten“'
		},
		{
			key: 'merge_students',
			label: 'Leser zusammenführen',
			desc: 'Zwei Datensätze derselben Person zu einem vereinen, über „Doppelter Datensatz?“ im Reiter Stammdaten & Adresse der Leserakte oder im Reiter „Vielleicht doppelt“ der Leserdatei, der zwei verschiedene Menschen auch als „Nicht doppelt“ vermerkt. Unumkehrbar: Ausleihen, Gebühren und Historie wandern, der zweite Datensatz wird endgültig gelöscht. Hat eine der beiden Personen einen Zugang zu „Mein Portal“, nur zusammen mit „Benutzer & Rechte verwalten“, ein Administrator-Konto nur als Administrator. Ohne das Recht ist der Knopf unsichtbar.'
		},
		{
			key: 'manage_users',
			label: 'Benutzer & Rechte verwalten',
			desc: 'Benutzerkonten anlegen und ändern, Rechte je Rolle festlegen, Verwaltungsprotokoll einsehen. Öffnet den Menüpunkt „Benutzer & Rechte“. Zusammen mit „DSGVO-Auskunft geben“ auch die DSGVO-Auskunft über einen Leser mit Zugangskonto, zusammen mit „Leser löschen“ das Löschen eines Kollegen mit Zugang in der Leserdatei.'
		}
	]
};
