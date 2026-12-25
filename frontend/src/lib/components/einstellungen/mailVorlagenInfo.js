// Was die Anwendung je Vorlagen-Typ (mail_vorlagen.typ) weiß: den Namen in der Liste, wofür der
// Text verwendet wird und welche Platzhalter der Renderer ersetzt. Die Platzhalter hält
// mail_vorlagen_platzhalter_test.go deckungsgleich mit den Go-Renderern (internal/pdf/mahnbrief.go,
// internal/service/bestellmail_text.go); ein Platzhalter, den nur diese Liste nennt, stünde
// wörtlich im Versand.
/** @type {Record<string, { name: string, verwendung: string, platzhalter: string[] }>} */
export const vorlagenInfo = {
	MAHNUNG_ELTERN: {
		name: 'Mahnbrief an die Eltern',
		verwendung:
			'Gedruckter Mahnbrief für das Fensterkuvert an die Eltern eines minderjährigen Schülers, es geht keine Mail an Eltern. Die Mahn-Mails an Klassenleitungen haben eigene, feste Texte.',
		platzhalter: ['{{.Vorname}}', '{{.Nachname}}', '{{.BuchListe}}', '{{.Frist}}']
	},
	MAHNUNG_VOLLJAEHRIG: {
		name: 'Mahnbrief an volljährige Schüler',
		verwendung:
			'Gedruckter Mahnbrief für das Fensterkuvert an einen Schüler, der 18 oder älter ist. Ohne Geburtsdatum gilt ein Schüler als minderjährig, der Brief geht dann an die Eltern.',
		platzhalter: ['{{.Vorname}}', '{{.Nachname}}', '{{.BuchListe}}', '{{.Frist}}']
	},
	BESTELLUNG_HAENDLER: {
		name: 'Bestellung an den Händler',
		verwendung:
			'Bestellmail an den Buchhändler. Über dem Text steht immer ein Kasten mit Topf, Nachlass, Anzahl und Kundennummer. Fehlt {{.BestaetigungsLink}} im Text, setzt das System den Bestätigungs-Link automatisch als eigenen Absatz vor „Mit freundlichen Grüßen“. Hängt stattdessen der Etikettenbogen an der Mail, steht dort der Satz dazu. {{.LinkGueltigBis}} ist das Ablaufdatum des Links aus der Einstellung „Bestellwesen“. {{.Mittel}} ist der Topf der Bestellung, „Lernmittelfreiheit“, „Schülerbücherei“ oder „Spende“. Fehlt er, ergänzt das System Betreff und Text automatisch um den Vermerk. {{.Nachlass}} ist der Nachlass der Bestellung, etwa „12 % Nachlass“. Fehlt er im Betreff, hängt das System ihn dort an. {{.Schule}} ist der Name der Schule aus der Einstellung „Schule“.',
		platzhalter: [
			'{{.Datum}}',
			'{{.Kundennummer}}',
			'{{.AnzahlTitel}}',
			'{{.AnzahlExemplare}}',
			'{{.BestaetigungsLink}}',
			'{{.LinkGueltigBis}}',
			'{{.Mittel}}',
			'{{.Nachlass}}',
			'{{.Schule}}'
		]
	}
};

/**
 * Name einer Vorlage für die Liste. Ein Typ, den diese Tabelle nicht kennt, steht mit seinem
 * Schlüssel da statt als leere Zeile.
 * @param {string} typ
 */
export const vorlagenName = (typ) => vorlagenInfo[typ]?.name ?? typ.replaceAll('_', ' ');
