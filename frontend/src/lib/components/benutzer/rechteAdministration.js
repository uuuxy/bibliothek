// Die Kategorie „Administration & System“ der Rechte-Matrix. rechteKategorien.js setzt sie mit den
// übrigen zusammen; dessen Regel für die Texte gilt auch hier.

export const rechteAdministration = {
	category: 'Administration & System',
	icon: 'verified_user',
	items: [
		{
			key: 'view_stats',
			label: 'Statistiken anzeigen',
			desc: 'Ausleih-Statistiken und Auswertungen ohne Klarnamen der Schüler einsehen'
		},
		{
			key: 'audit_logs',
			label: 'System-Logs einsehen',
			desc: 'Allgemeines Logbuch der Systemereignisse einsehen. Öffnet den Menüpunkt „System-Logs“ mit diesem Reiter.'
		},
		{
			key: 'view_admin_log',
			label: 'Verwaltungsprotokoll ansehen',
			desc: 'Nachsehen, wer Konten, Rechte, Einstellungen, Fristen und Sperren geändert hat. Öffnet den Menüpunkt „System-Logs“ mit diesem Reiter.'
		},
		{
			key: 'audit_details',
			label: 'Theken-Auskunft über gelöschte Exemplare',
			desc: 'Zu einem Buch-Barcode die protokollierte Ausleihhistorie nachschlagen, auch wenn das Exemplar längst gelöscht ist. Nennt Entleiher mit Namen; jeder Abruf wird selbst protokolliert. Öffnet den Menüpunkt „System-Logs“ mit diesem Reiter.'
		},
		{
			key: 'manage_students_admin',
			label: 'Leser endgültig löschen',
			desc: 'Einen Leser sofort und unwiderruflich aus dem Papierkorb löschen, mit dem Knopf „Endgültig löschen“, und, zusammen mit „Leser löschen“, Ehemalige löschen, die noch Bücher oder Geräte haben: Bücher und Geräte werden dabei als Verlust ausgebucht, ohne Forderung. Ohne das Recht löscht der nächtliche Löschjob gelöschte Leser nach 180 Tagen endgültig, sofern nichts mehr offen ist.'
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
			desc: 'Benutzerkonten anlegen und ändern, Rechte je Rolle ansehen; ändern kann sie nur ein Administrator. Öffnet den Menüpunkt „Benutzer & Rechte“. Zusammen mit „DSGVO-Auskunft geben“ auch die DSGVO-Auskunft über einen Leser mit Zugangskonto, zusammen mit „Leser löschen“ das Löschen eines Kollegen mit Zugang in der Leserdatei.'
		}
	]
};
