// Kategorien und ihre zugeordneten Berechtigungen für BenutzerUndRechte, als Daten statt
// Markup.
//
// Jede Beschreibung nennt, was der Server unter diesem Recht tatsächlich freigibt, abgelesen
// an den verlangeRecht-Aufrufen in internal/api/routen_*.go: Wer ein Recht anhand seines Textes
// erteilt, muss dem Text trauen können. Die Namen hält internal/api/rechte_paritaet_test.go
// deckungsgleich mit den Routen; die Texte bleiben Handarbeit, wer eine Route umhängt, zieht
// die Zeile hier nach.

import { rechteAdministration } from './rechteAdministration.js';
import { rechteEinstellungen } from './rechteEinstellungen.js';
import { rechteMedienkatalog, rechteSystematikUndInventur } from './rechteMedien.js';

export const rechteBeschreibungen = [
	{
		category: 'Leserdatei',
		icon: 'group',
		items: [
			{
				key: 'view_students',
				label: 'Leserdatei anzeigen',
				desc: 'Leserdatei und Klassen einsehen, Ausleihhistorie eines Titels; Kontoauszug, Ersatzforderung, Schüler-Etiketten und Ausweise drucken, im Druck-Center auch klassenweise'
			},
			{
				key: 'create_students',
				label: 'Leser anlegen',
				desc: 'Leser von Hand anlegen, mit „Leser anlegen“ in der Leserdatei'
			},
			{
				key: 'edit_students',
				label: 'Leser bearbeiten',
				desc: 'Stammdaten und Abgangsjahr ändern, Kollegen als ehemalig markieren und wieder aktiv setzen. Mit dem Markieren schließt sich ihr Zugang zu „Mein Portal“; hat jemand einen, nur zusammen mit „Benutzer & Rechte verwalten“, ein Administrator-Konto nur als Administrator.'
			},
			{
				key: 'lock_students',
				label: 'Ausleihsperre setzen und aufheben',
				desc: 'In der Akte einen Leser sperren und die Sperre aufheben, an der Theke auch im Sperr-Dialog'
			},
			{
				key: 'report_damage',
				label: 'Schaden melden',
				desc: 'Ein verliehenes Buch mit „Verlust oder Schaden melden“ in der Akte als verloren oder beschädigt melden; das beendet die Ausleihe und legt eine Forderung an'
			},
			{
				key: 'manage_claims',
				label: 'Forderungen verwalten',
				desc: 'Schadensfälle in der Akte als bezahlt buchen oder mit Angabe des Grunds stornieren'
			},
			{
				key: 'issue_notices',
				label: 'Bescheide erstellen',
				desc: 'Bescheide über Schadensersatz erstellen, in der Akte oder im Mahnwesen, und nach Ablauf der Frist als übergeben vermerken'
			},
			{
				key: 'view_dunning',
				label: 'Mahnwesen anzeigen',
				desc: 'Überfällige Ausleihen, offene Forderungen und Bescheide aller Schüler einsehen, die Mahnliste drucken und Bescheide nachdrucken. Öffnet den Menüpunkt „Mahnwesen“.'
			},
			{
				key: 'send_dunning',
				label: 'Mahnungen versenden',
				desc: 'Mahnbriefe drucken, was die Mahnung zählt, und Mahnlisten an die Klassenleitungen mailen, zusammen mit „Mahnwesen anzeigen“; ebenso die Kontoauszüge der Abgänger, zusammen mit „Abgängerliste einsehen“'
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
	rechteMedienkatalog,
	rechteSystematikUndInventur,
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
				key: 'override_warnings',
				label: 'Hinweise an der Theke übergehen',
				desc: 'Einen Hinweis wie eine offene Forderung oder überfällige Bücher im Sperr-Dialog der Theke mit „Einmalig ignorieren“ übergehen. Eine Ausleihsperre hebt das nicht auf.'
			},
			{
				key: 'extend_loans',
				label: 'Ausleihen verlängern und Fristen ändern',
				desc: 'Ausleihen in der Leserakte verlängern oder ihre Fälligkeit setzen. Die Ausleihen dazu sieht nur, wer die Leserdatei anzeigen darf.'
			},
			{
				key: 'create_reservations',
				label: 'Mein Portal nutzen',
				desc: 'Öffnet den Menüpunkt „Mein Portal“: Klassensätze reservieren und Probleme melden, die eigenen Ausleihen, die Klassensätze der Klassen, den LMF-Plan und die Schulbücher ansehen. Öffnet keine Schülerdaten, das Portal sucht im Katalog des Kollegiums ohne Ausleih- und Personendaten.'
			},
			{
				key: 'view_orders',
				label: 'Bestellungen anzeigen',
				desc: 'Bestellungen, Zulauf, Bestellhistorie und Lieferanten einsehen; Bestell-PDF'
			},
			{
				key: 'create_orders',
				label: 'Bestellungen verwalten',
				desc: 'Bestellungen anlegen und bestätigen; Titel per ISBN anlegen und Signatur setzen'
			},
			{
				key: 'manage_suppliers',
				label: 'Lieferanten verwalten',
				desc: 'Unter Einstellungen → Lieferanten Händler anlegen, ändern und löschen, zusammen mit „Bestellungen anzeigen“'
			},
			{
				key: 'receive_deliveries',
				label: 'Lieferungen einbuchen',
				desc: 'Im Wareneingang die eingetroffenen Positionen einbuchen; die Exemplare kommen in den Bestand und ins Zugangsbuch'
			},
			{
				key: 'view_graduates',
				label: 'Abgängerliste einsehen',
				desc: 'Abgängerliste mit ausstehenden Büchern einsehen und als PDF ausgeben'
			}
		]
	},
	{
		category: 'Anfragen',
		icon: 'inbox',
		items: [
			{
				key: 'manage_vormerkungen',
				label: 'Reservierungen verwalten',
				desc: 'Warteliste eines Titels einsehen und Reservierungen der Schüler löschen, zusammen mit „Leserdatei anzeigen“ auch für Schüler reservieren. Öffnet den Menüpunkt „Anfragen“ mit den Büchern, die für Schüler zurückzulegen sind, und denen, die zurück ins Regal können. Zeigt nur Name und Klasse, als enges Theken-Recht für Helfer zuschaltbar.'
			},
			{
				key: 'handle_requests',
				label: 'Klassensätze bereitstellen',
				desc: 'Die Klassensatz-Reservierungen der Lehrkräfte sehen und als bereitgestellt abhaken; die Lehrkraft bekommt dabei eine Mail. Öffnet den Menüpunkt „Anfragen“ mit dieser Liste.'
			},
			{
				key: 'handle_reports',
				label: 'Meldungen erledigen',
				desc: 'Die Meldungen der Lehrkräfte aus „Mein Portal“ sehen und abhaken; die Lehrkraft bekommt dabei eine Mail. Öffnet den Menüpunkt „Anfragen“ mit dieser Liste.'
			}
		]
	},
	rechteEinstellungen,
	rechteAdministration
];
