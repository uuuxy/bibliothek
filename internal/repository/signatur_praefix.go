package repository

import (
	"fmt"
	"strings"
)

// signaturPraefixBedingung liefert das SQL-Prädikat „diese Signatur liegt im Regalbereich
// des Platzhalters $n" — die einzige Auslegung dessen, was eine Signatur als Bereich meint.
//
// Eine Signatur ist eine Regaladresse; eine kürzere Adresse meint einen größeren Bereich.
// "BIB Deu" trifft deshalb "BIB Deu" und "BIB Deu 5 KRÜ" — aber nicht "BIB DeuX": Die
// Grenze läuft am Leerzeichen, sonst reichte eine Adresse in die Nachbaradresse hinein.
//
// Bewusst kein LIKE: Dann müssten %, _ und \ im Signaturtext maskiert werden, und genau
// das vergisst man einmal.
//
// Sie gilt für eine Eingabe, die es als Signatur nicht gibt („LMF"): Dann erfasst eine Inventur
// alle, die so beginnen. Eine vorhandene Signatur meint nur sich, in der Liste, beim Öffnen und als
// Bereich einer Inventur (InventurBereich.Genau): In der Systematik der bisherigen Bibliothekssoftware sind „Eng" und „Eng 3" zwei
// Gruppen, die nur gleich anfangen.
//
// spalte ist der qualifizierte Spaltenname (z. B. "t.signatur"); platzhalter die Nummer
// des Bind-Parameters, der den Bereich trägt. Der Platzhalter kommt mehrfach vor, das
// Argument wird trotzdem nur einmal übergeben.
func signaturPraefixBedingung(spalte string, platzhalter int) string {
	return fmt.Sprintf(
		"(btrim(%[1]s) = btrim($%[2]d) OR left(btrim(%[1]s), length(btrim($%[2]d)) + 1) = btrim($%[2]d) || ' ')",
		spalte, platzhalter)
}

// SignaturTrenner steht in einer zweiteiligen Signatur zwischen der Regaladresse und dem
// Kürzel des Titels darin: „LMF Deu 7 / Bie". Die Übernahme aus der bisherigen Bibliothekssoftware setzt die Aufschrift
// des Buchrückens damit zusammen (altsoftware.SignaturAus), die Liste der Signaturen fasst an
// ihm zusammen. Die Leerzeichen gehören dazu: An ihnen endet die Regaladresse für
// signaturPraefixBedingung.
const SignaturTrenner = " / "

// sqlExemplarSignatur ist die Signatur, unter der ein Exemplar steht: seine eigene, sonst die seines
// Titels (Migration 204). Wer ein Exemplar nach Signatur sucht, sortiert, zählt oder druckt, liest
// sie hier; exemplar und titel sind die Aliasse der beiden Tabellen.
func sqlExemplarSignatur(exemplar, titel string) string {
	return "COALESCE(" + exemplar + ".signatur, " + titel + ".signatur)"
}

// sqlSignaturRegaladresse liefert den Ausdruck für die Regaladresse einer Signatur: den Teil
// vor dem ersten Trenner, bei einer einteiligen Signatur sie selbst. In der bisherigen Bibliothekssoftware
// trägt die erste Zeile der Aufschrift nie den Trenner, die zweite manchmal; geteilt wird
// deshalb am ersten.
func sqlSignaturRegaladresse(spalte string) string {
	return fmt.Sprintf("btrim(split_part(btrim(%s), '%s', 1))", spalte, SignaturTrenner)
}

// SignaturZeilen teilt die Aufschrift für das Signaturetikett in Regaladresse und Kürzel, am
// ersten Trenner wie sqlSignaturRegaladresse. Ohne Trenner oder ohne Kürzel ist sie eine Zeile.
func SignaturZeilen(signatur string) []string {
	regal, kuerzel, geteilt := strings.Cut(signatur, SignaturTrenner)
	regal, kuerzel = strings.TrimSpace(regal), strings.TrimSpace(kuerzel)
	if !geteilt || kuerzel == "" {
		return []string{regal}
	}
	return []string{regal, kuerzel}
}
