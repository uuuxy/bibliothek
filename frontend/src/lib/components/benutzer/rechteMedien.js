// Die Kategorien „Medienkatalog“ und „Systematik, LMF-Plan & Inventur“ der Rechte-Matrix.
// rechteKategorien.js setzt sie mit den übrigen zusammen; dessen Regel für die Texte gilt auch hier.

export const rechteMedienkatalog = {
	category: 'Medienkatalog',
	icon: 'menu_book',
	items: [
		{
			key: 'view_books',
			label: 'Medienkatalog anzeigen',
			desc: 'Titel, Exemplare, Geräte und die Klassensätze der Klassen einsehen; Buch-Etiketten drucken, im Druck-Center zusammen mit „Exemplare bearbeiten“'
		},
		{
			key: 'edit_books',
			label: 'Titel bearbeiten',
			desc: 'Titel anlegen und ändern, mit Cover, Schlagworten und Auflagen; die Zahl unter „Aktueller Bestand“ legt Exemplare an oder nimmt sie aus dem Bestand, das Feld „Standort“ gilt für alle Exemplare des Titels; am Buch eine neue Signatur oder ein neues Fach anlegen'
		},
		{
			key: 'delete_books',
			label: 'Titel löschen',
			desc: 'Ganze Titel mit allen Exemplaren löschen, auch mehrere auf einmal'
		},
		{
			key: 'merge_books',
			label: 'Titel zusammenführen',
			desc: 'Zwei Titel desselben Buchs zu einem vereinen, zusammen mit „Titel bearbeiten“. Das lässt sich nicht zurücknehmen.'
		},
		{
			key: 'edit_copies',
			label: 'Exemplare bearbeiten',
			desc: 'Barcode, Status, Hinweis, Schadensnotiz, Standort und Eigentum eines Exemplars ändern; im Druck-Center die fehlenden Etiketten sehen und gedruckte abhaken'
		},
		{
			key: 'delete_copies',
			label: 'Exemplare löschen',
			desc: 'Einzelne Exemplare mit Angabe des Grunds löschen, in der Buchakte und beim Bearbeiten des Titels'
		},
		{
			key: 'edit_class_sets',
			label: 'Klassensätze zuweisen',
			desc: 'Einer Klasse Bücher zuweisen, unter „Klassensätze“ oder aus dem Medienkatalog, und ihre Buchliste löschen'
		},
		{
			key: 'manage_devices',
			label: 'Geräte verwalten',
			desc: 'Geräte anlegen, ihre Angaben ändern und sie als defekt vermerken'
		},
		{
			key: 'import_export_books',
			label: 'Listen importieren',
			desc: 'Bücher aus einer CSV- oder Excel-Liste übernehmen, unter Einstellungen → Datenverwaltung. Wer auch die Theke bedienen darf, spielt dort die Offline-Sicherungen anderer Rechner ein.'
		},
		{
			key: 'export_books',
			label: 'Katalog exportieren',
			desc: 'Den ganzen Katalog als CSV-Datei herunterladen, unter Einstellungen → Datenverwaltung'
		}
	]
};

export const rechteSystematikUndInventur = {
	category: 'Systematik, LMF-Plan & Inventur',
	icon: 'fact_check',
	items: [
		{
			key: 'edit_systematik',
			label: 'Systematik pflegen',
			desc: 'Signaturen benennen und löschen, Fächer anlegen, umbenennen und löschen, zusammen mit „Medienkatalog anzeigen“. Öffnet den Menüpunkt „Systematik & Schlagworte“.'
		},
		{
			key: 'edit_keywords',
			label: 'Schlagworte pflegen',
			desc: 'Schlagworte umbenennen, zusammenführen und löschen, Verweise setzen und Filter für „Mein Portal“ wählen. Öffnet den Menüpunkt „Systematik & Schlagworte“.'
		},
		{
			key: 'edit_lmf_plan',
			label: 'LMF-Plan bearbeiten',
			desc: 'Rückgabe- und Ausgabetermine je Klasse planen, den Entwurf als PDF drucken und veröffentlichen; ein veröffentlichter Rückgabe-Plan setzt die Fristen der Lernmittel. Unter Einstellungen → LMF-Aktionen die Lernmittel einer ganzen Klasse auf ein neues Datum verlängern. Öffnet den Menüpunkt „Schuljahreswechsel“.'
		},
		{
			key: 'inventory_scan',
			label: 'Inventur durchführen',
			desc: 'Laufende Inventur einsehen und Exemplare einscannen. Öffnet den Menüpunkt „Inventur“.'
		},
		{
			key: 'manage_inventory',
			label: 'Inventuren verwalten',
			desc: 'Inventuren starten, abbrechen, abschließen und abgeschlossene löschen; Fehlbestand als gefunden buchen, zusammen mit „Inventur durchführen“'
		},
		{
			key: 'delete_losses',
			label: 'Verluste endgültig löschen',
			desc: 'Exemplare, die nach einer Inventur weiter fehlen, unwiderruflich aus dem Katalog löschen, zusammen mit „Inventur durchführen“ und „Inventuren verwalten“'
		},
		{
			key: 'view_stock_books',
			label: 'Zugangs- und Abgangsbuch ansehen',
			desc: 'Nachsehen und drucken, welche Exemplare in einem Zeitraum dazukamen und welche weggingen, mit Lieferant und Grund, dazu den Bestand der Schulbücher. Öffnet den Menüpunkt „Berichte“ mit diesen drei Reitern.'
		}
	]
};
