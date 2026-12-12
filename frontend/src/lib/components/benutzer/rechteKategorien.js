// Kategorien und ihre zugeordneten Berechtigungen für BenutzerUndRechte, als Daten statt
// Markup.
//
// Jede Beschreibung nennt, was der Server unter diesem Recht tatsächlich freigibt, abgelesen
// an den verlangeRecht-Aufrufen in internal/api/routen_*.go: Wer ein Recht anhand seines Textes
// erteilt, muss dem Text trauen können. Die Namen hält internal/api/rechte_paritaet_test.go
// deckungsgleich mit den Routen; die Texte bleiben Handarbeit, wer eine Route umhängt, zieht
// die Zeile hier nach.

import { rechteAdministration } from './rechteAdministration.js';

export const rechteBeschreibungen = [
	{
		category: 'Leserdatei',
		icon: 'group',
		items: [
			{
				key: 'view_students',
				label: 'Leserdatei anzeigen',
				desc: 'Leserdatei und Klassen einsehen, Ausleihhistorie eines Titels; Mahnwesen einsehen und die Mahnliste drucken; Kontoauszug, Ersatzforderung, Schüler-Etiketten und Ausweise drucken, im Druck-Center auch klassenweise'
			},
			{
				key: 'create_students',
				label: 'Leser anlegen',
				desc: 'Leser von Hand anlegen, mit „Leser anlegen“ in der Leserdatei'
			},
			{
				key: 'edit_students',
				label: 'Leser bearbeiten',
				desc: 'Stammdaten und Abgangsjahr ändern'
			},
			{
				key: 'lock_students',
				label: 'Ausleihsperre setzen und aufheben',
				desc: 'In der Akte einen Leser sperren und die Sperre aufheben, an der Theke auch im Sperr-Dialog; dort einen Hinweis wie eine offene Forderung oder überfällige Bücher mit „Einmalig ignorieren“ übergehen'
			},
			{
				key: 'report_damage',
				label: 'Schaden melden',
				desc: 'Ein verliehenes Buch mit „Verlust oder Schaden melden“ in der Akte als verloren oder beschädigt melden; das beendet die Ausleihe und legt eine Forderung an'
			},
			{
				key: 'manage_claims',
				label: 'Forderungen und Bescheide',
				desc: 'Schadensfälle als bezahlt buchen oder stornieren, Bescheide über Schadensersatz erstellen und als übergeben vermerken'
			},
			{
				key: 'send_dunning',
				label: 'Mahnungen versenden',
				desc: 'Mahnbriefe drucken, was die Mahnung zählt, sowie Mahnlisten und die Kontoauszüge der Abgänger an die Klassenleitungen mailen'
			},
			{
				key: 'delete_students',
				label: 'Leser löschen',
				desc: 'Schüler und Kollegen in den Papierkorb verschieben, Papierkorb einsehen und Einträge wiederherstellen. Mit einem Kollegen fällt sein Zugang zu „Mein Portal“; hat er einen, nur zusammen mit „Benutzer & Rechte verwalten“, ein Administrator-Konto nur als Administrator.'
			},
			{
				key: 'import_students',
				label: 'LUSD-Import',
				desc: 'LUSD-Export als CSV- oder Excel-Datei in der Vorschau prüfen und einspielen; nennt die Datei die Klassenleitungen, trägt der Import auch sie ein'
			},
			{
				key: 'upload_photos',
				label: 'Ausweisfotos hochladen',
				desc: 'Erlaubt die Aufnahme und Zuweisung von Ausweisfotos per Webcam'
			}
		]
	},
	{
		category: 'Medien & Inventar',
		icon: 'menu_book',
		items: [
			{
				key: 'view_books',
				label: 'Medienkatalog anzeigen',
				desc: 'Titel, Exemplare und Geräte einsehen; Buch-Etiketten drucken, im Druck-Center zusammen mit „Medienkatalog bearbeiten“; Schulklassen-Übersicht'
			},
			{
				key: 'edit_books',
				label: 'Medienkatalog bearbeiten',
				desc: 'Titel und Exemplare anlegen und ändern: Barcode, Status, Schadensnotiz, Defekt, Aussonderung; Etiketten-Druckstatus und Geräte; am Buch eine neue Signatur anlegen; unter „Klassensätze“ einer Klasse Bücher zuweisen und ihre Buchliste löschen'
			},
			{
				key: 'edit_systematik',
				label: 'Systematik & Schlagworte pflegen',
				desc: 'Die Listen unter „Systematik & Schlagworte“ pflegen: Signaturen, Fächer und Schlagworte umbenennen, zusammenführen und löschen; Signaturen und Fächer zusammen mit „Medienkatalog anzeigen“. Öffnet den Menüpunkt „Systematik & Schlagworte“.'
			},
			{
				key: 'import_export_books',
				label: 'Listen importieren und exportieren',
				desc: 'Bücher aus einer CSV- oder Excel-Liste übernehmen und den Katalog als CSV herunterladen, unter Einstellungen → Datenverwaltung. Wer auch die Theke bedienen darf, spielt dort die Offline-Sicherungen anderer Rechner ein.'
			},
			{
				key: 'edit_lmf_plan',
				label: 'LMF-Plan bearbeiten',
				desc: 'Rückgabe- und Ausgabetermine je Klasse planen, den Entwurf als PDF drucken und veröffentlichen; ein veröffentlichter Rückgabe-Plan setzt die Fristen der Lernmittel. Unter Einstellungen → LMF-Aktionen die Lernmittel einer ganzen Klasse auf ein neues Datum verlängern. Öffnet den Menüpunkt „Schuljahreswechsel“.'
			},
			{
				key: 'delete_books',
				label: 'Titel und Exemplare löschen',
				desc: 'Exemplare und ganze Titel endgültig löschen; zwei Titel desselben Buchs zusammenführen'
			},
			{
				key: 'inventory_scan',
				label: 'Inventur durchführen',
				desc: 'Laufende Inventur einsehen und Exemplare einscannen. Öffnet den Menüpunkt „Inventur“.'
			},
			{
				key: 'manage_inventory',
				label: 'Bestand verwalten',
				desc: 'Inventuren starten, abbrechen und abschließen; Fehlbestand als gefunden buchen oder endgültig löschen'
			}
		]
	},
	{
		category: 'Bestellungen & Theke',
		icon: 'shopping_cart',
		items: [
			{
				key: 'perform_actions',
				label: 'Theke bedienen',
				desc: 'Ausleihe, Rückgabe, Scan und Suche an der Theke, die Kernfunktion der Helfer-Rolle, ohne Leserdatei und Mahnwesen'
			},
			{
				key: 'extend_loans',
				label: 'Ausleihen verlängern und Fristen ändern',
				desc: 'Ausleihen in der Leserakte verlängern oder ihre Fälligkeit setzen. Die Ausleihen dazu sieht nur, wer die Leserdatei anzeigen darf.'
			},
			{
				key: 'create_reservations',
				label: 'Mein Portal nutzen',
				desc: 'Öffnet den Menüpunkt „Mein Portal“: Klassensätze reservieren und Probleme melden, die Klassensätze der Klassen, den LMF-Plan und die Schulbücher ansehen. Öffnet keine Schülerdaten, das Portal sucht im Katalog des Kollegiums ohne Ausleih- und Personendaten.'
			},
			{
				key: 'manage_vormerkungen',
				label: 'Vormerkungen verwalten',
				desc: 'Warteliste eines Titels einsehen, Schüler vormerken und Vormerkungen löschen. Zeigt nur Name und Klasse, als enges Theken-Recht für Helfer zuschaltbar, ohne die Leserdatei zu öffnen.'
			},
			{
				key: 'view_orders',
				label: 'Bestellungen anzeigen',
				desc: 'Bestellungen, Zulauf, Bestellhistorie und Lieferanten einsehen; Bestell-PDF'
			},
			{
				key: 'create_orders',
				label: 'Bestellungen verwalten',
				desc: 'Bestellungen anlegen und bestätigen; Titel per ISBN anlegen und Signatur setzen; Lieferanten pflegen'
			},
			{
				key: 'receive_deliveries',
				label: 'Lieferungen einbuchen',
				desc: 'Im Wareneingang die eingetroffenen Positionen einbuchen; die Exemplare kommen in den Bestand und ins Zugangsbuch'
			},
			{
				key: 'handle_requests',
				label: 'Klassensätze und Meldungen erledigen',
				desc: 'Die Klassensatz-Reservierungen und die Meldungen der Lehrkräfte sehen, Klassensätze bereitstellen und Meldungen abhaken; die Lehrkraft bekommt dabei eine Mail. Öffnet den Menüpunkt „Bestellungen“ mit diesen beiden Listen.'
			},
			{
				key: 'view_graduates',
				label: 'Abgängerliste einsehen',
				desc: 'Abgängerliste mit ausstehenden Büchern einsehen und als PDF ausgeben'
			}
		]
	},
	rechteAdministration
];
