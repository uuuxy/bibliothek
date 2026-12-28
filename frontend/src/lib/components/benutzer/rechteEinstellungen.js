// Die Kategorie „Einstellungen“ der Rechte-Matrix. rechteKategorien.js setzt sie mit den übrigen
// zusammen; dessen Regel für die Texte gilt auch hier.

export const rechteEinstellungen = {
	category: 'Einstellungen',
	icon: 'settings',
	items: [
		{
			key: 'manage_school_settings',
			label: 'Schule und Ausleihregeln einstellen',
			desc: 'Unter Einstellungen Schule, Ausleihe & Fristen, Mahnwesen, Bestellwesen und Schadensersatz, unter LUSD & Versetzung die Sommerferien'
		},
		{
			key: 'edit_card_layout',
			label: 'Ausweis-Design bearbeiten',
			desc: 'Im Druck-Center das Design der Ausweise ändern, zusammen mit „Leserdatei anzeigen“; es gilt an allen Arbeitsplätzen'
		},
		{
			key: 'assign_class_teachers',
			label: 'Klassenleitungen eintragen',
			desc: 'Unter Einstellungen › Klassenleitungen jeder Klasse ihre Lehrkraft zuordnen; an sie gehen die Mahnlisten und die Kontoauszüge der Abgänger'
		},
		{
			key: 'promote_students',
			label: 'Versetzung durchführen',
			desc: 'Unter Einstellungen › LUSD & Versetzung alle Klassen von Hand hochzählen, wenn die LUSD-Datei noch die alten trägt; die Abschlussklassen werden Ehemalige. Das lässt sich nicht zurücknehmen.'
		},
		{
			key: 'manage_settings',
			label: 'Technik einstellen',
			desc: 'Unter Einstellungen Datenschutz & Sitzung, Erreichbarkeit & Alarme, Mail mit Postausgang und Adressen aus dem Webmail, Sicherung; zusammen mit „Systemzustand ansehen“ auch Punkte der Betriebsbereitschaft ignorieren'
		},
		{
			key: 'edit_mail_templates',
			label: 'Mail-Vorlagen bearbeiten',
			desc: 'Unter Einstellungen → Mail den Text des gedruckten Mahnbriefs an die Eltern und der Bestellmail an den Händler ändern'
		},
		{
			key: 'view_system_status',
			label: 'Systemzustand ansehen',
			desc: 'Unter Einstellungen Betriebsbereitschaft und Fehler im Log ansehen, dazu der Hinweis, wenn die Sicherung ausbleibt'
		},
		{
			key: 'import_altsoftware',
			label: 'Daten aus der bisherigen Bibliothekssoftware übernehmen',
			desc: 'Unter Einstellungen → Datenverwaltung Bücher, Leser, Fotos und Ausleihen aus der bisherigen Bibliothekssoftware übernehmen, solange das Programm leer ist'
		}
	]
};
