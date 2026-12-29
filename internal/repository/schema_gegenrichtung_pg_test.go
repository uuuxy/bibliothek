package repository_test

import (
	"context"
	"sort"
	"strings"
	"testing"

	"bibliothek/internal/pgtest"
)

// Frage 12 „Gegenrichtung Schema" als Ratsche (docs/invarianten.md).
//
// Die anderen elf Fragen sehen vom Code aus auf die Daten. Diese sieht umgekehrt: Was
// TUT die Datenbank, das im Code nirgends steht? Der Anlass sind zwei Funde desselben
// Abends, beide von der DDL und nicht vom Lesen des Go-Codes:
//
//   - `CONSTRAINT check_damage_item` verlangt genau eines von `exemplar_id`/`geraet_id`.
//     Der Geräteschaden ist also vorgesehen — die Rechnung an die Eltern verband per
//     INNER JOIN und hätte ihn verloren.
//   - An `buecher_titel` hängen vier Kinder mit ON DELETE CASCADE; drei davon erwähnte
//     kein Löschpfad, und dahinter standen wartende Schüler und Lehrkräfte.
//
// Beides war jahrelang lesbar und wurde nie gelesen, weil niemand die DDL befragt hat.
//
// Diese Ratsche ist bewusst ein ÄNDERUNGS-Melder, kein Urteil: Sie friert ein, was die
// Datenbank heute tut. Kommt eine Zeile dazu — ein neuer CASCADE, eine neue Bedingung,
// ein neuer Trigger —, wird sie rot und verlangt die Frage: Wer behandelt die Folge?
// Der Bestand ist damit eine Arbeitsliste; die Einträge, die schon befragt sind, tragen
// ihre Antwort als Kommentar.
//
// Bewusst nicht eingefroren: die 96 nullbaren Spalten. Ihre Gefahr (nullbare Spalte in
// nicht-nullbaren Go-Typ) ist die Bugklasse „NULL-Scan", und die hat ihre eigene
// Antwort — echte Postgres-Tests je Lesepfad. Eine Liste von 96 Namen wäre der
// Dateibaum und würde nichts aussagen (dieselbe Begründung wie bei der Farb-Ratsche).

// Fremdschlüssel, die beim Löschen etwas TUN. Jede Zeile ist eine Folge, die jemand
// behandeln muss — oder eine bewusste Entscheidung, sie nicht zu behandeln.
var fkAktionenBestand = []string{
	// Befragt: Diese drei fielen lautlos; jetzt protokolliert sie
	// internal/repository/titel_loeschen_wartende.go, bevor der CASCADE sie nimmt.
	"CASCADE  class_books.book_id -> buecher_titel",
	"CASCADE  klassensatz_reservierungen.titel_id -> buecher_titel",
	"CASCADE  vormerkungen.titel_id -> buecher_titel",
	// Befragt: Der Löschpfad räumt die abhängigen Zeilen selbst und in Reihenfolge ab;
	// der CASCADE auf die Exemplare ist der letzte Schritt.
	"CASCADE  buecher_exemplare.titel_id -> buecher_titel",
	// Befragt: Die Schlagworte eines Titels fallen mit ihm —
	// Absicht. Sie beschreiben nur diesen Titel, niemand wartet auf sie, und das Wort selbst
	// bleibt stehen (ohne Titel fällt es aus den Vorschlägen, FindeSchlagwortVorschlaege). Das
	// Löschen steht im Protokoll (LoescheTitel schreibt vorher einen Schnappschuss des Titels);
	// die Schlagworte stehen nicht darin.
	"CASCADE  titel_schlagworte.titel_id -> buecher_titel",
	// Wird ein Wort gelöscht, verschwindet es aus allen Titeln — wie „Löschen (auch aus
	// allen Medien)" der bisherigen Bibliothekssoftware. Gelöscht wird nur über LoescheSchlagworte (Migration 143, Pflege der
	// Schlagworte); seine Antwort nennt die Zahl der Titel, die Wörter verloren.
	"CASCADE  titel_schlagworte.schlagwort_id -> schlagworte",
	// Migration 143: Fällt ein Wort, fallen die Verweise darauf mit —
	// ein Verweis ohne Ziel hat keine Bedeutung. Wer löscht, ist LoescheSchlagworte; die
	// Antwort nennt die Zahl der Verweise, die mitgingen
	// (internal/api/katalog/schlagworte_pflege_pg_test.go).
	"CASCADE  schlagworte.verweis_auf -> schlagworte",
	// Befragt: „Plan verwerfen" löscht den ganzen Plan samt
	// Zeilen, freien Tagen und Auslassungen — bekannt und als Produktfrage notiert.
	"CASCADE  lmf_plan_ausgelassen.plan_id -> lmf_plaene",
	"CASCADE  lmf_plan_freie_tage.plan_id -> lmf_plaene",
	"CASCADE  lmf_termin_klassen.termin_id -> lmf_termine",
	"CASCADE  lmf_termine.plan_id -> lmf_plaene",
	// Befragt: Derselbe Bezug ein zweites Mal, jetzt über
	// (plan_id, art) — er hält die Art der Zeile an die Art ihres Plans. Die Löschwirkung
	// ist keine zusätzliche: Fällt der Plan, nimmt ihn schon der Fremdschlüssel darüber
	// mit; beide zeigen auf dieselbe Zeile. Die Abfrage listet ihn zweimal, weil er zwei
	// Schlüsselspalten hat.
	"CASCADE  lmf_termine.art -> lmf_plaene",
	// Befragt: Die Erfassungen fielen mit dem Exemplar und senkten damit
	// rückwirkend das Ergebnis abgeschlossener Durchgänge — neben einem
	// verloren_gemeldet, das feststand. Migration 103 friert die Zahl beim Abschluss ein.
	"CASCADE  inventur_erfassungen.exemplar_id -> buecher_exemplare",
	// Befragt: Der Elternteil hat keinen Löschweg — kein DELETE auf
	// bestellungen_verlauf im ganzen Go-Code, keine Route, kein Cron. Der CASCADE ruht.
	// Wer je „Bestellung löschen" baut, muss wissen: Die Positionen gehen mit, die
	// Exemplare verlieren nur ihren Verweis (SET NULL unten).
	"CASCADE  bestellungen_positionen.bestellung_id -> bestellungen_verlauf",
	// Befragt: Ebenfalls ohne Löschweg — die Anwendung löscht nie eine
	// Inventur-Sitzung, auch keine Aufbewahrungsfrist tut es. Beide CASCADEs ruhen. Wer
	// je „Durchgang löschen" baut, löscht damit die Erfassungen und den Fehlbestand
	// dieses Durchgangs — seit Migration 103 auch die eingefrorene Zahl. Das gehört dann
	// gesagt, nicht nur getan.
	"CASCADE  inventur_erfassungen.session_id -> inventur_sessions",
	"CASCADE  inventur_verluste.session_id -> inventur_sessions",
	// Befragt: Das Foto ist PII und muss mit dem Kind fallen; beim
	// Zusammenführen wandert es vorher (das jüngere gewinnt, leser_zusammenfuehren.go).
	"CASCADE  schueler_fotos.schueler_id -> leser",
	// Befragt: Hier ist der CASCADE nur das Netz — die Spuren-Tilgung
	// löscht die Vormerkungen selbst (Freitext-Notiz ist PII). Ihr fehlte das
	// Nachrücken: Ein bereits abholbereit gelegtes Exemplar blieb liegen, statt an den
	// nächsten Wartenden zu gehen (vormerkung_nachruecken.go).
	"CASCADE  vormerkungen.schueler_id -> leser",
	// Befragt: Ein „Nicht doppelt“ gilt einem Paar (Migration 197). Fällt einer der beiden Leser
	// endgültig, beim Zusammenführen oder Löschen aus dem Papierkorb, ist das Nein ohne Gegenstand.
	// Wer die Folge behandelt: niemand muss es; ähnelt das Ziel eines Zusammenführens dem anderen,
	// fragt „Vielleicht doppelt“ neu (TestVielleichtDoppelt_ZusammenfuehrenNimmtDasPaarMit). Wer es
	// merkt: Zusammenführen und endgültiges Löschen stehen selbst im Protokoll; das Nein trägt nur
	// seinen Tag. Die Spuren-Tilgung löscht die Paare selbst (spurTilgungen), der Fremdschlüssel
	// ist das Netz darunter.
	"CASCADE  leser_nicht_doppelt.anderer_leser_id -> leser",
	"CASCADE  leser_nicht_doppelt.leser_id -> leser",
	// Die rechte Seite heisst seit Migration 124 `leser`: Die Tabelle wurde umbenannt,
	// `schueler` ist eine Sicht darauf, und auf eine Sicht kann kein Fremdschluessel
	// zeigen. An der Löschwirkung selbst hat sich dadurch nichts geändert.
	// Befragt: Ein gelöschter Benutzer soll seine Spuren behalten, nur ohne Person —
	// deshalb SET NULL statt RESTRICT. Die Lesepfade zeigen dann „unbekannt".
	// Migration 123: Verschwindet eine Leserzeile endgueltig,
	// verliert das Konto nur seine Verknuepfung — die Anmeldung samt Rechten bleibt, denn
	// sie gehoert der Anlage und nicht dem Leser. Wer die Folge behandelt: niemand muss
	// es, weil ein Konto ohne Leserzeile ein gueltiger Zustand ist (es leiht dann nichts
	// aus). Wer es merkt: die Tilgung setzt die Spalte ohnehin selbst auf NULL
	// (internal/repository/spur_tilgung.go, spurTilgungen) und schreibt das ins Protokoll; der
	// Fremdschluessel ist nur das Netz darunter.
	"SET NULL  benutzer.leser_id -> leser",
	"SET NULL  audit_log.bearbeiter_id -> benutzer",
	"SET NULL  audit_logs.admin_id -> benutzer",
	"SET NULL  ausleihen.bearbeiter_id -> benutzer",
	"SET NULL  ausleihen.rueckgabe_bearbeiter_id -> benutzer",
	"SET NULL  inventur_sessions.gestartet_von -> benutzer",
	"SET NULL  klassensatz_reservierungen.angefordert_von -> benutzer",
	"SET NULL  lehrer_anliegen.angefordert_von -> benutzer",
	"SET NULL  schadensfaelle.storniert_von -> benutzer",
	// Migration 117 (Nachbuch-Meldungen): Fällt eine Person
	// (Benutzer gelöscht, Schüler endgültig gelöscht) oder das Exemplar, bleibt die Meldung
	// als Vorgang mit Barcode und Ergebnis stehen — personenlos bzw. exemplarlos. Die
	// Liste zeigt dann „" statt eines Namens (coalesce in nachbuchMeldungSQL); die
	// Art.-15-Auskunft findet die Zeile danach nicht mehr, was gewollt ist (Tilgung).
	"SET NULL  nachbuch_meldungen.ausleiher_schueler_id -> leser",
	"SET NULL  nachbuch_meldungen.exemplar_id -> buecher_exemplare",
	"SET NULL  nachbuch_meldungen.quittiert_von -> benutzer",
	"SET NULL  nachbuch_meldungen.vorbesitzer_schueler_id -> leser",
	// Befragt: LEFT JOIN mit ausdrücklicher Begründung im Code
	// (bestelldetail.go), beide Geschwister-Pfade halten es genauso.
	"SET NULL  bestellungen_positionen.titel_id -> buecher_titel",
	// Befragt: Ein Werk löscht nur internal/repository/auflagen.go, und
	// erst, nachdem es den letzten Titel daran gelöst hat (raeumeWerkAuf, vereineWerke) —
	// internal/api/katalog/titel_auflagen_pg_test.go zählt danach die Werke. Der SET NULL fängt einen Titel auf, der
	// dabei übersehen würde: Er steht danach allein, wie vor dem Zusammenfassen, und nichts
	// anderes hängt an werk_id. Im Protokoll steht das Zusammenfassen nicht, so wenig wie
	// jede andere Änderung an Titeldaten.
	"SET NULL  buecher_titel.werk_id -> werke",
	// Befragt: Der Fehlbestandsbericht hält eine Abschrift, gerade damit er das Löschen
	// des Exemplars überlebt (internal/api/inventurlauf/inventur_verlust_aktionen.go).
	"SET NULL  inventur_verluste.exemplar_id -> buecher_exemplare",
	// Befragt: Die Vormerkung fällt zurück auf „wartend", wenn ihr bereitgestelltes
	// Exemplar verschwindet (internal/repository/schaden.go).
	"SET NULL  vormerkungen.bereitgestellt_exemplar_id -> buecher_exemplare",
	// Befragt: Die harmlose Hälfte — die Bestellung hält Name und E-Mail
	// des Händlers als eigene Abschrift, die Historie überlebt das Löschen unbeschadet
	// (internal/api/bestellung/bestellbestaetigung.go COALESCEt ausdrücklich dagegen). Der Löschweg
	// daneben war der Fund: Er nahm auch den Hauptlieferanten, an dem Bestellmail,
	// Bestätigungs-Link und Etiketten-Verhalten hängen — ohne Rückfrage und ohne Meldung.
	// Seit 07.09. weist der Handler das ab (internal/api/bestellung/lieferanten.go).
	"SET NULL  bestellungen_verlauf.lieferant_id -> lieferanten",
	// Befragt: Elternteil ohne Löschweg (siehe CASCADE oben) — ruht.
	"SET NULL  buecher_exemplare.bestellung_id -> bestellungen_verlauf",
	// Befragt: Sauber. Der Lesepfad liest Kennung, ISBN und Cover mit COALESCE (kein
	// NULL-Scan), und das Anliegen hält den Titeltext als eigene Abschrift
	// (titel_text) — die Meldung bleibt lesbar, wenn der Titel fällt (anliegen.go).
	"SET NULL  lehrer_anliegen.titel_id -> buecher_titel",
	// Befragt: Genau dieser SET NULL machte die Forderung in der Rechnung
	// unsichtbar, solange dort INNER JOIN stand.
	"SET NULL  schadensfaelle.ausleihe_id -> ausleihen",
	// Befragt: Der Bescheid überlebt die DSGVO-Löschung des
	// Schülers als Beleg ohne Person — Referenznummer und Betrag bleiben (Zahlungen werden
	// über die Nummer zugeordnet), der Klarname im Snapshot wird von der Tilgung geleert
	// (spurTilgungen, „schadensersatz_bescheide"). Die Liste der Bescheide in der
	// Art.-15-Auskunft filtert auf schueler_id, findet die anonyme Hülle also nicht mehr.
	// Ein RESTRICT hätte hier die berechtigte Löschung blockiert.
	// Nachgetragen: Es gibt einen zweiten Löschweg —
	// das Zusammenführen löscht die Quelle. Dort ist SET NULL nicht gewollt, der Bescheid
	// wandert vorher ans Ziel (verschiebeVorgaenge, Gate TestZusammenfuehren_JedeTabelleWandert).
	"SET NULL  schadensersatz_bescheide.schueler_id -> leser",
	// Befragt: Wer den Bescheid erstellt hat, ist eine
	// Angabe über den Vorgang, nicht der Vorgang selbst. Verlässt die Bearbeiterin die
	// Schule und wird ihr Konto gelöscht, bleibt der Brief samt Referenznummer gültig —
	// die Zuordnung der Zahlung hängt an der Nummer, nicht an der Person. Wer ihn
	// erstellt hat, steht zusätzlich im Verwaltungsprotokoll, das die Löschung überlebt.
	// Die Lesepfade nehmen die Spalte als *string (kein NULL-Scan).
	"SET NULL  schadensersatz_bescheide.erstellt_von -> benutzer",
	// Fällt das Konto, fallen seine laufenden Anmeldungen samt dem Prüfwert des Passworts —
	// er gehört der Person. Behandeln muss die Folge niemand: PruefeToken lehnt jedes Token
	// eines gelöschten Kontos ab, und die Zeile endet ohnehin mit Abmelden und Ablauf.
	"CASCADE  sitzungen.benutzer_id -> benutzer",
	// Befragt: Die Forderung überlebt ihren Brief. Im
	// Betrieb wird kein Bescheid gelöscht — SET NULL ist die Zusicherung für den Fall,
	// dass es doch einmal geschieht: Die Forderung trägt Sperre und Löschblockade, sie
	// darf nicht mit dem Brief verschwinden (CASCADE hätte genau das getan). Sie steht
	// danach wieder als „auf keinem Bescheid" in der Liste und kann neu angeschrieben
	// werden. Der Lesepfad nimmt bescheid_id als *string.
	"SET NULL  schadensfaelle.bescheid_id -> schadensersatz_bescheide",
	// Befragt: Fällt ein Titel, fällt seine Zeile im Warenkorb mit; bestellen lässt sich nur, was
	// es gibt. Titel löschen zwei Wege: der Papierkorb (LoescheTitel) und das Zusammenführen, das
	// die Zeile der Quelle vorher dem Ziel gibt (legeWarenkorbZusammen). Der Papierkorb sendet
	// „bestellstand“, das Zusammenführen „warenkorb“, wenn die Quelle im Warenkorb lag; der Warenkorb
	// der übrigen Fenster lädt auf beide neu. Das Protokoll nennt den Titel; die
	// Zeile des Warenkorbs ist ein Merkzettel und steht in keinem Protokoll.
	"CASCADE  warenkorb.titel_id -> buecher_titel",
}

// Bedingungen, die die Datenbank durchsetzt. Der Code muss sie kennen — sonst schreibt
// er Daten, die abgewiesen werden, oder er verlässt sich auf eine Form, die die
// Datenbank ausdrücklich zulässt (check_damage_item war genau das).
//
// Die Antwort auf eine neue Bedingung zählt jeden Schreiber der beteiligten Spalten auf,
// nicht nur die Tür, die gerade entsteht, und sagt je Schreiber, was er bekommt: einen
// Satz (400/409) oder einen Abbruch.
// „Die Datenbank hält sie für jeden anderen Schreiber" ist wahr, aber keine Antwort — so
// stand es an chk_mehrjahresband_spanne, und zwei Schreiber liefen dagegen.
var checkBedingungenBestand = []string{
	"audit_log_akteur_check",
	// Migration 172: Verfahren imap oder ldap, eine Kennung genau bei ldap, nie leer. Schreiber
	// der beiden Spalten: Die Benutzerverwaltung (KontoAbfragen.LegeAn und Aendere) prüft
	// Verfahren und Kennung vorher (pruefeAnmeldeverfahren, 400 mit Satz); nennt eine Änderung nur
	// „ldap" für ein Konto ohne Kennung, übersetzt meldeLDAPKennungFehler die Ablehnung in 400 mit
	// Satz, und Aendere leert die Kennung beim Wechsel zu imap. LegeErstenAdminAn schreibt imap oder
	// ldap mit getrimmter, nicht leerer Kennung. Alle übrigen Schreiber von benutzer nennen die
	// Spalten nicht und bekommen imap ohne Kennung. Gegenfrage: Die Anmeldung sucht eine Kennung
	// nur bei anmeldeverfahren = 'ldap' und verlässt sich damit nicht auf mehr, als die Regel hält
	// (TestAendere_AnmeldeverfahrenUndKennung).
	"benutzer_anmeldeverfahren_bekannt", "benutzer_ldap_kennung_nicht_leer",
	"benutzer_ldap_kennung_nur_bei_ldap",
	// Migration 200: nur buecherei, lernmittel und oberstufe, mindestens einer. Schreiber der
	// Spalte: Die Benutzerverwaltung (KontoAbfragen.LegeAn über setzeZustaendig und Aendere) prüft
	// die Liste vorher (ordneZustaendig, 400 mit Satz für einen unbekannten Bereich und eine leere
	// Liste). Alle übrigen Schreiber von benutzer nennen die Spalte nicht und bekommen die Vorgabe
	// aller drei. Gegenfrage: sqlKontoSiehtTitel verlässt sich nicht darauf, dass die Liste etwas
	// enthält; ein Eintrag ohne Bereich steht jedem Konto offen.
	"benutzer_zustaendig_bekannt",
	// Migration 216: Das Merkmal „mit dem Abgang geschlossen" steht nur an einem inaktiven Konto.
	// Einziger Schreiber beider Spalten an einem bestehenden Konto ist aendereKonto; es setzt das
	// Merkmal aus demselben Wert wie aktiv. Alle übrigen Schreiber von benutzer legen ein Konto neu
	// an und bekommen false.
	"benutzer_mit_abgang_deaktiviert_ist_inaktiv",
	"bestellungen_verlauf_bestaetigt_durch_check",
	"bestellungen_verlauf_etiketten_groesse_check",
	// Befragt: dieselbe Menge wie mitteltopf.IstGueltig — der Code prüft
	// sie an der Tür (400), die Datenbank hält die zweite Tür (internal/api/bestellung/bestellung_mittel_pg_test.go).
	"bestellungen_verlauf_mittel_check", "check_damage_item",
	// Migration 189: Einziger Schreiber ist die Übernahme (altsoftware.schreibeBestellungen); alle übrigen
	// nennen die Spalte nicht und lassen sie leer.
	"bestellungen_verlauf_herkunft_check",
	// Migration 212: Nachlass von 0 bis 100 Prozent. Am Lieferanten schreibt nur die Pflege
	// (LegeLieferantAn, AendereLieferantStammdaten); ihre Tür prüft die Spanne vorher
	// (nachlassGueltig, 400, internal/api/bestellung/lieferant_nachlass_pg_test.go). Die Bestellung
	// übernimmt den Satz des Lieferanten beim Anlegen und beim Topfwechsel, nie eine Eingabe.
	// Gegenfrage: Die Regel lässt NULL an der Bestellung zu; jeder Leser rechnet NULL ohne Abzug
	// (satzDer) und rechnet solche Bestellungen nie neu.
	"bestellungen_verlauf_nachlass_check", "lieferanten_nachlass_land_check",
	"lieferanten_nachlass_schultraeger_check",
	"check_loan_item",
	"check_positive_amount", "check_return_date", "chk_anliegen_art",
	"chk_aussonderung_grund", "chk_cover_status", "chk_einkaufspreis_nonneg",
	// Migration 134: Ein Mehrjahresband nur an einem Lernmittel und nur mit einer Spanne über
	// mehr als einen Jahrgang. Wer gegen die Regel läuft,
	// je Schreiber der vier Spalten: Die Titel-Verwaltung prüft sie an beiden
	// Türen (internal/repository/titel_spanne.go, 400). Die Lernmittel-Tür des Bestellfensters nimmt
	// den Schalter mit, wenn das Kennzeichen fällt (war 500). Listen- und
	// Sammelimport behalten eine vorhandene Spanne und setzen das Kennzeichen nur per OR; die
	// Übernahme aus der bisherigen Bibliothekssoftware legt nur neu an.
	"chk_mehrjahresband_spanne",
	// Migration 138: Ein Schlagwort ist getrimmt, nicht leer und
	// höchstens 80 Zeichen lang. Der Code kennt die Regel: repository.NormalisiereSchlagworte
	// liefert genau diese Form und weist Längeres vorher mit 400 ab (SchlagwortMaxZeichen,
	// an der Grenze getestet). Gegenfrage: Die Regel verbietet doppelte Leerzeichen im Wort
	// nicht — die zieht der Schreibpfad zusammen; ein anderer Schreiber, der das nicht tut,
	// legte „Magische  Tiere" neben „Magische Tiere" an.
	"chk_schlagwort_form",
	// Migration 143: Ein Verweis zeigt nie auf sich selbst und ist nie
	// Filter. Der Code kennt beides — fuehreZusammenIn lehnt „mit sich selbst" vorher ab,
	// SetzeSchlagwortFilter lehnt den Filter an einem Verweis ab, und das Zusammenführen nimmt
	// die Markierung weg, bevor das Wort zum Verweis wird. Am Rückbau rot bewiesen
	// (TestSchlagwortPflege_DatenbankHaeltDieRegeln).
	"chk_schlagwort_verweis_kein_filter",
	"chk_schlagwort_verweis_nicht_selbst",
	"chk_exemplar_bestellstatus",
	// Migration 150: Das ausdrückliche Eigentum am Exemplar hat
	// dasselbe Vokabular wie bestellungen_verlauf.mittel. Einziger Schreiber ist die
	// Übernahme aus der bisherigen Bibliothekssoftware (internal/altsoftware, sqlExemplarEinfuegen); sie schreibt nur Werte aus
	// vermerkeAltsoftware, und TestVermerkeAltsoftware_NurGueltigesEigentum hält jede Zuordnung
	// gegen mitteltopf.IstGueltig. Liefe sie doch dagegen, verlöre sie den Titel samt
	// Exemplaren im Savepoint und meldete ihn als Fehler (Abbruch, kein Satz). Gegenfrage:
	// NULL lässt die Regel zu, und NULL heißt „nicht gesetzt" — ExemplarTopfSQL fällt dann auf
	// die Bestellung und den Titel zurück; kein Lesepfad nimmt NULL als eigenen Topf.
	"chk_exemplar_eigentum",
	// Migration 151: Die Quelle des Eigentums ist altsoftware oder hand und
	// steht genau dann, wenn Eigentum steht. Die Schreiber beider Spalten: die Übernahme aus der bisherigen Bibliothekssoftware
	// (sqlExemplarEinfuegen, setzt beide aus demselben Parameter) und die Buchakte
	// (SetzeExemplarEigentum, setzt beide in einer Anweisung, prüft das Eigentum vorher gegen
	// mitteltopf.IstGueltig → 400). Keiner läuft gegen die Regel; ein dritter Schreiber, der nur
	// eigentum setzt, bekommt einen Abbruch (23514), keinen Satz
	// (internal/api/katalog/exemplar_eigentum_pg_test.go, Schritt 6). Gegenfrage: NULL/NULL ist der Normalfall —
	// exemplarTopfHerkunftSQL liest die Quelle nur, wenn Eigentum steht.
	"chk_exemplar_eigentum_mit_quelle", "chk_exemplar_eigentum_quelle",
	// Migration 158: Ein gesetzter Standort ist nicht leer und höchstens
	// 255 Zeichen lang. Drei Schreiber. Die Übernahme aus der bisherigen Bibliothekssoftware (sqlExemplarEinfuegen) liest
	// getrimmte Werte, schreibt für „kein Standort" NULL und kürzt auf 255 Zeichen mit Vermerk
	// im Protokoll (internal/altsoftware, TestStandortKommtMit und
	// TestUeberlangerStandortWirdGekuerzt). Die Buchakte (SetzeExemplarStandort) kürzt den Rand,
	// schreibt für „entfernen" NULL und weist einen längeren Wert mit 400 ab
	// (internal/api/katalog/exemplar_standort_pg_test.go). Migration 159 kürzt Rand und Länge selbst
	// (standort_am_titel_entfaellt_pg_test.go). Gegenfrage: Die Regel lässt Leerraum am Rand
	// eines nicht leeren Werts zu; jeder Schreiber trimmt selbst. NULL heißt „steht nach der
	// Signatur" und ist der Normalfall.
	"chk_exemplar_standort",
	// Migration 220: Ein Hinweis beim Scannen ist nicht leer und höchstens 255 Zeichen lang, wie der
	// Standort. Titelmaske und Buchakte schreiben ihn über dieselbe Stelle (exemplarFreitext): Sie kürzt
	// den Rand, macht aus einem leeren NULL und weist einen längeren mit 400 ab
	// (internal/api/katalog/exemplar_hinweis_pg_test.go). Die Übernahme aus der bisherigen
	// Bibliothekssoftware schreibt für leer NULL und kürzt auf 255 Zeichen mit Vermerk im Protokoll; die
	// Migration selbst kürzt ebenso und lässt den ganzen Wortlaut in der Notiz
	// (hinweis_am_exemplar_migration_pg_test.go). Gegenfrage: Die Regel verbietet keinen Namen im
	// Text; ihn liest, wer die Theke bedient oder Bücher sehen darf (PII_MATRIX.de.md).
	"chk_exemplar_hinweis",
	// Migration 204: Eine eigene Signatur ist nicht leer und höchstens 255 Zeichen lang, wie die des
	// Titels. Die Übernahme aus der bisherigen Bibliothekssoftware (sqlExemplarEinfuegen) schreibt für „wie der Titel" NULL und
	// kürzt auf 255 Zeichen mit Vermerk im Protokoll (internal/altsoftware, TestEigeneSignaturKommtMit).
	// Die Buchakte (SetzeExemplarSignatur) kürzt den Rand, schreibt für „die des Titels" NULL und
	// weist einen längeren Wert mit 400 ab (internal/api/katalog/exemplar_signatur_pg_test.go).
	// Migration 214 trimmt und kürzt selbst (eigene_signatur_nachgeholt_migration_pg_test.go).
	// Gegenfrage: NULL heißt „trägt die Signatur des Titels" und ist der Normalfall; gelesen wird
	// über sqlExemplarSignatur.
	"chk_exemplar_signatur",
	// Migration 166: Ein altes Etikett in lmf_barcode ist eine LMF-Nummer. Geschrieben wird die
	// Spalte von den Migrationen 167 und 168; beide schreiben die Vorsilbe groß, wie der Scanner sie
	// liefert. Die Leser (FindeExemplar,
	// LadeExemplar der Inventur, FindeThekenExemplare, LadeExemplareDesTitels) vergleichen nur mit
	// dem Scan. Gegenfrage: Die Regel prüft die Vorsilbe, nicht ISBN und laufende Nummer dahinter;
	// gesucht wird die Nummer, wie das Etikett sie liefert (exemplar_lmf_barcode_pg_test.go).
	"chk_exemplar_lmf_barcode",
	// Migration 168: Eine LMF-Nummer ist nie die Nummer eines Exemplars, in keiner Schreibweise.
	// Bestellung, Titelmaske, Listenimport und Übernahme aus der bisherigen Bibliothekssoftware ziehen B-Nummern. Nur der
	// Barcode-Editor nimmt eine Nummer von Hand; seine Tür nennt die Ablehnung mit 400 und Satz
	// (IstLMFNummerAlsBarcode, exemplar_barcode_tuer_pg_test.go). Gegenfrage: barcode_id und
	// lmf_barcode haben damit getrennte Werte, ein Scan trifft höchstens ein Exemplar.
	"chk_exemplar_barcode_keine_lmf_nummer",
	// Migration 111: Wer ein Exemplar freigibt oder aussondert, räumt
	// bestellstatus — Wareneingang, Status-Editor, Aussondern, Ausbuchen, Bestandskorrektur
	// (internal/api/portal/bestellstatus_ausgang_pg_test.go). Ein vergessener Ausgang scheitert hier laut.
	"chk_exemplar_bestellstatus_nur_im_zulauf",
	"chk_inv_session_scope",
	// Migration 162: Die Spanne ist ganz gesetzt oder gar nicht, 1 bis
	// 13, „von" nicht über „bis". Der Code kennt die Regel: PruefeJahrgangsSpanne weist
	// beim Anlegen und beim Ändern mit einem Satz ab (400), beim Ändern am Stand nach der
	// Änderung, weil die Maske nur die geänderten Felder schickt. Die übrigen Schreiber: Listen-
	// und Scanner-Anlage schicken keinen Jahrgang (0 und 0 wird NULL); die Übernahme aus der bisherigen Bibliothekssoftware
	// bekommt ihn aus internal/pkg/lmf, das nur Paare zwischen 5 und 13 liefert oder 0 und 0. Ein
	// Schreiber, der nur eine Seite setzt, bekommt einen Abbruch (23514), keinen Satz. Gegenfrage:
	// Die Regel verbietet eine Spanne unter 5 nicht, die Maske bietet sie nicht an
	// (internal/api/katalog/jahrgang_vorgabe_pg_test.go).
	"chk_jahrgang_spanne",
	// Migration 149: Eine laufende Inventur ist nie verworfen. Die
	// Schreiber der beiden Spalten: LegeLaufAn legt ohne beide an (false, NULL),
	// SchliesseLaufAb setzt nur abgeschlossen_am, VerwerfeLauf setzt beide in
	// einer Anweisung — keiner läuft gegen die Regel. Keiner setzt abgeschlossen_am zurück;
	// wer je „Inventur wieder öffnen" baut und verworfen stehen lässt, bekommt einen Abbruch
	// (23514), keinen Satz (internal/api/inventurlauf/inventur_verworfen_pg_test.go).
	"chk_inv_session_verworfen_beendet",
	// Migration 127: Beide Werte gehen in einen Ersatzbetrag ein,
	// der in einem Bescheid an Erziehungsberechtigte steht. Der Code prüft sie an der Tür
	// (der Listenpreis kommt aus der Maske oder von der DNB, die Abwertung aus einem Feld
	// mit min/max), die Datenbank hält die zweite (internal/db/bedingung_listenpreis_abwertung_pg_test.go).
	//
	// Die Gegenfrage von Frage 12 — verlässt sich der Code auf etwas, das die Regel nicht
	// verbietet? Ja, an einer Stelle: chk_listenpreis_nonneg erlaubt 0, und 0 bedeutet
	// „kostet heute nichts", nicht „nicht erfasst". Dafür ist die Spalte nullbar; wer sie
	// je auf NOT NULL DEFAULT 0 zöge, machte aus jeder Lücke einen Ersatzbetrag von 0,00 €.
	"chk_listenpreis_nonneg", "chk_zustand_abwertung_bereich",
	// Migration 197: Ein Paar steht einmal, die kleinere Kennung vorn, nie ein Leser mit sich
	// selbst. Einziger Schreiber ist MerkeNichtDoppelt: Er ordnet vorher (NichtDoppeltSchluessel),
	// und die Tür weist dieselbe Kennung zweimal mit 400 und Satz ab, bevor die Regel greift.
	// Gegenfrage: findeDoppelte sucht ein Paar in derselben Ordnung. Postgres vergleicht UUIDs nach
	// ihren Bytes, NichtDoppeltSchluessel den kleingeschriebenen Text, und beide ordnen gleich.
	"chk_leser_nicht_doppelt_reihenfolge",
	"chk_ksr_anzahl_positiv", "chk_lmf_plaene_anker", "chk_lmf_plaene_art",
	"chk_lmf_plaene_letzte_stunde",
	// Migration 115: Die letzte Stunde des Rückgabe-Plans liegt im
	// Schultag, den derselbe Plan beschreibt. Der Code prüft es an der Tür (internal/api/lernmittel/lmf_plan.go,
	// pruefeLMFAnker → 400), die Datenbank hält die zweite. Umgekehrt verlässt sich kein
	// Lesepfad darauf, dass sie es nicht verbietet: Der Ausgabe-Plan hat keine letzte
	// Stunde, und NULL lässt der Check ausdrücklich zu.
	"chk_lmf_plaene_letzte_stunde_im_tag",
	// Migration 117: Das Ergebnis einer Nachbuch-Meldung ist eines
	// von sieben Wörtern (internal/repository/nachbuch_meldungen.go, Nachbuch*-Konstanten). Der Code
	// schreibt nur diese; die Datenbank hält die zweite Tür — ein Reparaturskript mit
	// einem Tippfehler bricht laut ab, statt einer Zeile, die keine Liste anzeigt.
	"chk_nachbuch_ergebnis",
	"chk_lmf_plaene_startstunde", "chk_lmf_plaene_stunden",
	"chk_lmf_termine_art", "chk_lmf_termine_stunde",
	"chk_pos_einzelpreis_nonneg", "chk_pos_menge_positiv", "chk_schueler_block_reason",
	// Migration 123 — die drei Regeln der Lesertabelle:
	//
	// chk_leser_art: die sieben Arten aus internal/pkg/leserart (seit Migration 153 auch
	// Praktikum, Sekretariat, U-plus, Fachbereich). Der Code schreibt nur diese (internal/api/...,
	// internal/altsoftware, internal/db/rechte_vorgabe.go; gegen die Datenbank gehalten in
	// internal/pkg/leserart/leserart_pg_test.go); die Datenbank haelt die zweite Tuer fuer Reparaturskripte.
	//
	// chk_leser_schueler_pflichtfelder: Klasse, Abgaengerjahr und Ausweis waren fuer alle
	// Pflicht, solange jede Zeile ein Schueler war. Die Pflicht ist nicht aufgegeben,
	// sondern an die Art gepaart. Verlaesst sich der Code umgekehrt auf etwas, das der
	// Check nicht verbietet? Ja, und zwar bewusst: Jeder Lesepfad, der klasse in einen
	// nicht-nullbaren Go-string scannt, darf das nur mit art='schueler' im WHERE oder mit
	// COALESCE. Genau daran ist der LUSD-Bestand aufgefallen, bevor er eingeschraenkt war
	// (internal/repository/leser_lusd_schutz_pg_test.go).
	//
	// chk_leser_lusd_anonymisierung_nur_schueler: Nur ein Schueler kann anonymisiert sein
	// oder eine LUSD-ID tragen. Das ist der Schutz des Kollegiums vor dem LUSD-Abgleich, der
	// jede ihm unbekannte Zeile als Abgang behandelt, und vor den naechtlichen Laeufen. Der
	// Code kennt die Regel an zwei Stellen (der Bestand des Abgleichs und die Loeschfristen
	// sind auf art='schueler' eingeschraenkt); der Check ist die Schranke dahinter, und
	// er bricht laut ab, statt still Namen zu leeren.
	"chk_leser_art", "chk_leser_lusd_anonymisierung_nur_schueler",
	"chk_leser_schueler_pflichtfelder",
	// Migration 181, chk_leser_anschrift_nur_schueler: Anschrift und Eltern-E-Mail stehen nur am
	// Schüler. Die Tür weist sie am Kollegen mit 400 ab (api.pruefeSchuelerfelder), die Anlage
	// nimmt keine an; der Check ist die Schranke dahinter.
	"chk_leser_anschrift_nur_schueler",
	// Migration 110: Vokabular und Wertebereiche des Bescheids.
	// chk_bescheid_mittel und chk_nummern_mittel sind Land und Schulträger, mitteltopf.IstGueltig
	// ohne die Spende: Einen Bescheid gibt es nur für Lernmittel des Landes, die Tür weist jeden
	// anderen Topf mit 409 ab (pruefeBescheidAnfrage); chk_schaden_art sind genau die zwei
	// Kästchen des Formulars.
	// chk_bescheid_laufende_nr >= 1 hält den Generator davon ab, eine 0 auszugeben — die
	// Referenznummer „… 0000" gibt es nicht. Alle vier prüft der Code an der Tür (400),
	// die Datenbank ist die zweite.
	"chk_bescheid_betrag", "chk_bescheid_laufende_nr", "chk_bescheid_mittel",
	"chk_bescheid_status", "chk_nummern_letzte_nr", "chk_nummern_mittel",
	"chk_schaden_art",
	"chk_verlauf_anzahl_nonneg", "chk_verlauf_gesamtbetrag_nonneg", "chk_vormerkung_status",
	"mail_settings_config_single_row_chk",
	// Migration 177: Der zweite Absender nimmt nur Arten von Mails, die mailservice.Mailarten
	// kennt. Die Tür lehnt eine andere Art schon ab (400); die Datenbank ist die zweite.
	"mail_settings_config_absender_fuer_chk",
	// Migration 146: Eine ausgeschiedene Ausweisnummer ist größer als 0.
	// Frage 12: Einziger Schreiber ist der Trigger trg_leser_ausweisnummer_ausgeschieden, und
	// er lässt „A-0" aus, statt an der Bedingung zu scheitern — sonst bräche das Löschen eines
	// Lesers mit dieser Nummer ab (internal/repository/ausweisnummer_kommt_nie_wieder_pg_test.go).
	"chk_ausweisnummer_ausgeschieden_positiv",
	// Migration 171: Grund und Töpfe der Buchzeile eines gelöschten Exemplars.
	// Frage 12: Es schreiben loescheExemplareMitBuchzeile und die Übernahme. Den Grund übernimmt der
	// erste von einem ausgesonderten Exemplar, wo chk_aussonderung_grund dieselbe Menge verlangt, oder
	// vom Rufer, der ihn an der Tür prüft; die Töpfe kommen aus ExemplarTopfSQL und
	// exemplarTopfBelegtSQL. Scheitert eine Bedingung doch, bricht das Löschen laut ab, statt ein
	// Exemplar ohne Zeile zu entfernen. Die Übernahme nimmt den Grund aus vier festen Werten
	// (altsoftware.abgangsgrund) und den Topf aus mitteltopf.
	"chk_geloeschte_exemplare_grund", "chk_geloeschte_exemplare_topf",
	"chk_geloeschte_exemplare_topf_belegt",
	// Migration 189: die Form der Altdaten. Frage 12: Einziger Schreiber ist die Übernahme
	// (altsoftware.schreibeAltdaten); sie zählt die Teile ab 1 und legt keinen ohne Zeilen an. Es liest sie
	// kein Weg des Programms.
	"chk_altdaten_tabelle", "chk_altdaten_teil", "chk_altdaten_zeilen",
	// Migration 190: die Form der Signatur und ihres Namens. Frage 12: Es schreiben die Tür
	// (katalog.signaturAnfrage nimmt den Rand weg und prüft leer und Trenner) und die Übernahme
	// (altsoftware.signaturNamenAus ebenso). Scheitert eine Bedingung doch, antwortet die Tür mit 500, und
	// die Übernahme hält an, statt eine Signatur anzulegen, die keine Regaladresse ist.
	"chk_signatur_namen_signatur", "chk_signatur_namen_name",
	// Migration 193: der Warenkorb der Bücherei. Frage 12: Es schreiben die Türen unter
	// /api/warenkorb, die Menge, Preis und Topf vorher mit den Grenzen der Bestellung prüfen
	// (bestellung.pruefeWarenkorbWerte) und mit 400 abweisen, und das Zusammenführen zweier Titel,
	// das nur Werte vorhandener Zeilen übernimmt und die Menge bei der Grenze einer Position kappt.
	// Scheitert eine Bedingung doch, antwortet die Tür mit 500, und das Zusammenführen bricht ab.
	"chk_warenkorb_menge", "chk_warenkorb_preis", "chk_warenkorb_preis_vorschlag", "chk_warenkorb_mittel",
	// Migration 207: der angefangene Etikettenbogen je Format. Frage 12: Es schreibt nur der Druck
	// (druck.schreibeBogenstand), mit einem Format, das pruefeBogenParameter kennt, einem Feld ab 1
	// (naechstesFeld) und einer Schriftgröße, die die Tür auf 8 bis 48 pt begrenzt; 0 wird NULL.
	// Scheitert eine Bedingung doch, steht es im Log, und das PDF geht trotzdem hinaus.
	"chk_etikettenboegen_format", "chk_etikettenboegen_feld", "chk_etikettenboegen_schrift",
}

// Trigger ändern Daten, ohne dass eine Zeile Go-Code davon weiß. Hier stehen drei Sorten:
// `aktualisiert_am`-Stempel, die Klassen-Normalisierung (Migration 087, „05F1" statt „5f1")
// und der Wächter, der jedem Konto seine Leserzeile gibt. Ein neuer Trigger
// ist immer eine Frage. (Keine Zahl im Text: Sie veraltet mit jeder Migration, und rot wird
// die Liste, nicht der Satz darüber.)
var triggerBestand = []string{
	"trg_benutzer_aktualisiert_am @ benutzer",
	// Migration 125: schreibt beim Anlegen eines Kontos dessen
	// Leserzeile und trägt deren Kennung in NEW.leser_id ein. Das ist der Zweck — ein Konto
	// ohne Leserzeile fände die Theke nicht, und fünf Einfüge-Pfade einzeln daran zu
	// erinnern hieße, dass der sechste es vergisst. Wer die Folge merkt: jeder Aufrufer,
	// der `RETURNING leser_id` liest (KontoAbfragen.LegeAn, internal/altsoftware).
	//
	// Die Trigger trg_benutzer_ausweis_eindeutig,
	// trg_benutzer_kollegium_personenart (120) und trg_schueler_ausweis_eindeutig (118)
	// sind mit derselben Migration gefallen: Ausweisnummern stehen nur noch in leser, wo
	// uniq_schueler_barcode_active sie ohne Trigger eindeutig hält, und eine Personenart
	// gibt es am Konto nicht mehr.
	"trg_benutzer_hat_leserzeile @ benutzer",
	// Migration 136: Schreibt beim Commit leser.barcode_id eines
	// aktiven Kontos, das keine Nummer hat (Anlegen, Freischaltung). Lesepfade, die mit
	// „Kollege ohne Nummer" rechneten: loescheUnberuehrteLeserzeile (eine Nummer heißt
	// „bleibt stehen") — deshalb bekommt eine offene Zugangsanfrage keine; der Ausleihpfad
	// trägt eine Lehrkraft ohne Nummer weiter (lehrkraft_ohne_ausweis_pg_test.go).
	// Migration 145: feuert auch beim Wechsel von leser_id — das Zusammenführen hängt ein
	// aktives Konto sonst an eine Zeile ohne Nummer (leser_zusammenfuehren_kollegium_pg_test.go).
	"trg_aktives_konto_hat_ausweis @ benutzer",
	// Migration 145: Schreibt leser.barcode_id neu, wenn die Nummer
	// eines aktiven Kontos verschwindet (Akte, Benutzerverwaltung leeren sie). Frage 12: Wer
	// NULL schreibt, findet danach eine Nummer in der Zeile; „Kollege ohne Nummer" gibt es
	// nur noch ohne Konto oder mit inaktivem (internal/repository/ausweisnummer_pg_test.go,
	// TestAusweisnummerLeeren).
	"trg_leser_aktives_konto_behaelt_ausweis @ leser",
	// Migration 146: Schreibt jede A-Nummer, die eine Leserzeile
	// verlässt (Löschen, Anonymisieren, Leeren, Umschreiben), in ausweisnummern_ausgeschieden.
	// Frage 12: Gelesen wird die Tabelle vom Generator (ausweis_nummer_start) und von der
	// Ersatzvergabe der Übernahme aus der bisherigen Bibliothekssoftware (internal/altsoftware, ersatzFrei); eine Nummer, die dort
	// steht, gibt keiner der beiden mehr aus. Von Hand bleibt sie eintragbar
	// (internal/repository/ausweisnummer_kommt_nie_wieder_pg_test.go).
	"trg_leser_ausweisnummer_ausgeschieden @ leser",
	"trg_buecher_exemplare_aktualisiert_am @ buecher_exemplare",
	"trg_buecher_titel_aktualisiert_am @ buecher_titel",
	"trg_class_books_vokabular @ class_books",
	// Migration 128: Schreibt beim Wechsel von ist_ausgesondert das
	// Abgangsdatum (ausgesondert_am) bzw. löscht es beim Zurückholen. Frage 12: Kein
	// Lesepfad rechnete vorher mit dem Wert — die Spalte entsteht mit dem Trigger. Die
	// Folge, die man kennen muss: Ein Schreiber, der das Datum selbst setzt, wird
	// überschrieben; deshalb hält abgangsdatum_ratsche_test.go eine Quelltext-Ratsche
	// dagegen. Zweck ist das Abgangsbuch (Protokoll 1 des Medienzentrums) über alle sechs
	// Aussonder-Türen, auch die, die es noch nicht gibt.
	"trg_exemplar_abgangsdatum @ buecher_exemplare",
	// Migration 129: Setzt zugang_am — beim INSERT außerhalb des
	// Bestellwegs auf erworben_am, beim Wechsel in den Bestand (Wareneingang, Freigeben,
	// Zurückholen) auf CURRENT_DATE. Gestempelt wird nur, solange die Spalte NULL ist.
	// Frage 12: Kein Lesepfad rechnete vorher mit dem Wert — die Spalte entsteht mit dem
	// Trigger; das Zugangsbuch las bis dahin erworben_am und datierte bestellte Bücher
	// deshalb auf den Bestelltag. Die Folge, die man kennen muss: Ein Exemplar im Zulauf
	// trägt NULL und steht in keinem Zugangsbuch — das ist der Zweck, nicht eine Lücke.
	"trg_exemplar_zugangsdatum @ buecher_exemplare",
	"trg_exemplar_zugangsdatum_neu @ buecher_exemplare",
	// Migration 131: Eine Nummer ist entweder Buch oder Ausweis. Die
	// Theke löst einen Scan zuerst als Buch auf; bis dahin prüfte das allein die
	// Übernahme aus der bisherigen Bibliothekssoftware (internal/db/bedingung_nummer_ueber_buch_und_ausweis_pg_test.go).
	"trg_exemplar_nummer_ist_kein_ausweis @ buecher_exemplare",
	"trg_leser_nummer_ist_kein_buch @ leser",
	// Migration 132: Jeder Wechsel von ist_ausgesondert/ist_ausleihbar
	// stempelt letzte_bewegung_am, wenn der Schreiber es nicht selbst tut — die Regel statt
	// der Auswahl (bewegungsstempel_pg_test.go). Frage 12: Der Wächter des Nachbuchens liest
	// den Stempel; ein Schreiber ohne Stempel ließ ihn dort still.
	"trg_exemplar_bewegung_bei_zustandswechsel @ buecher_exemplare",
	// Migration 133: Jede geschriebene ISBN bekommt eine Schreibweise
	// (ohne Bindestriche und Leerzeichen, X groß) — nur, wenn das Ergebnis eine ISBN ist;
	// anderes bleibt wie geschrieben (internal/repository/isbn_normalform_pg_test.go). Seit Migration
	// 157, auch eine Länge: Eine zehnstellige ISBN mit richtigem
	// Prüfzeichen wird dreizehnstellig. Frage 12: Wer eine ISBN vergleicht, vergleicht die
	// Normalform — Go über isbnutil.Normalform, SQL über isbn_normalform()
	// (sqlTitelTraegtISBN; die Suche in beiden Längen über isbnutil.Formen); die Parität prüft
	// internal/repository/isbn_normalform_pg_test.go. Wer eine Zuordnung ISBN → Titel in Go führt (die
	// Importe, die Übernahme), führt sie unter der Normalform, sonst trifft der zweite Titel
	// erst den UNIQUE-Index.
	"trg_titel_isbn_normalform @ buecher_titel",
	// Migration 154: Titel, Untertitel, Autor, Verlag und Beschreibung
	// werden zusammengesetzt gespeichert (NFC) — die DNB liefert Umlaute zerlegt, und zerlegt
	// fand keine eingetippte Suche den Titel (internal/api/portal/opac_nfc_pg_test.go, am Rückbau rot). Frage 12:
	// Wer einen gespeicherten Titeltext mit einem Wert aus Go vergleicht, muss ihn ebenfalls
	// zusammensetzen; die DNB-Antwort tut das in katalogdienste.dekodiereMARC, die Schlagworte in
	// repository.schlagwortNormalform. Die Signatur ist bewusst
	// nicht dabei.
	// Migration 160: Derselbe Trigger, jetzt unter dem Namen der Form,
	// nimmt Leerraum am Rand weg und macht aus Leerraum in Folge ein Leerzeichen
	// (titeltext_normalform) — die bisherige Bibliothekssoftware führt Titel mit zwei Leerzeichen und mit geschütztem
	// Leerzeichen, und die Titel-Verwaltung fand sie mit dem getippten Wortlaut nicht
	// (internal/api/portal/schulbuecher_suche_leerraum_pg_test.go, am Rückbau rot). Frage 12: Wer einen
	// eingegebenen Text mit einem gespeicherten Titeltext vergleicht, bringt ihn in dieselbe
	// Form — die Suchen über repository.TiteltextNormalform,
	// die Dublettenkontrolle der Maske über titeltext_normalform()
	// (internal/repository/dublettenkontrolle_pg_test.go). Dass Go und SQL dieselbe Form bilden, prüft
	// internal/repository/titeltext_normalform_pg_test.go an jedem Zeichen der ersten Unicode-Ebene.
	"trg_titel_text_normalform @ buecher_titel",
	// Migration 143: keine Kette von Verweisen, kein Titel an einem
	// Verweis. Beide Schreib-Türen halten es selbst ein — SetzeSchlagworte hängt über
	// coalesce(verweis_auf, id) das Ziel an, fuehreZusammenIn löst erst Titel und Verweise und
	// macht dann das Wort zum Verweis. Die Trigger sind der Rückhalt; regelFehler übersetzt
	// ihre Ausnahme in 409 (TestSchlagwortPflege_DatenbankHaeltDieRegeln, am Rückbau rot).
	// Migration 144: Die Türen hielten es nur je für sich —
	// überschnitten sich zwei, kamen beide durch (Titel am Verweis, Kette). Seither sperrt
	// jeder Trigger die geprüfte Zeile FOR SHARE (TestSchlagwortPflege_Gleichzeitig…, am
	// Rückbau rot). Wer zu spät kommt, bekommt die Ausnahme; beim Buchformular ist das ein
	// einmaliges „buch konnte nicht aktualisiert werden", das zweite Speichern löst auf.
	"trg_schlagwort_verweis_pruefen @ schlagworte",
	"trg_titel_schlagwort_kein_verweis @ titel_schlagworte",
	// Migration 112: Die Folge (Vormerkung zurück auf „wartend")
	// ist genau der Zweck — ohne den Trigger kennt sie nur SchadensAbfragen.Melde, sechs andere Aussonder- und
	// Löschwege ließen das Kind im Abholfach stehen (internal/repository/vormerkung_abholfach_pg_test.go).
	"trg_exemplar_aus_dem_umlauf @ buecher_exemplare",
	"trg_exemplar_geloescht_abholfach @ buecher_exemplare",
	"trg_klassen_aktualisiert_am @ klassen",
	"trg_klassen_anzeigeform @ klassen",
	"trg_klm_klasse_vokabular @ klassen_lehrer_mapping",
	"trg_lmf_plaene_aktualisiert_am @ lmf_plaene",
	"trg_lmf_plan_ausgelassen_vokabular @ lmf_plan_ausgelassen",
	"trg_lmf_termin_klassen_vokabular @ lmf_termin_klassen",
	"trg_lmf_termine_aktualisiert_am @ lmf_termine",
	"trg_mail_vorlagen_updated_at @ mail_vorlagen",
	"trg_schadensfaelle_aktualisiert_am @ schadensfaelle",
	// Migration 137: Beide stempeln leser.letzter_vorgang_am — die
	// Uhr der Karenz vor der Anonymisierung (repository.sqlKarenzUhr). Frage 12: Der Wert stand
	// vorher nirgends, er entsteht mit diesen Triggern; gerechnet wurde er bis dahin zur
	// Laufzeit über ausleihen.schueler_id, und genau die leert der Lesehistorie-Lauf. Die
	// Folge, die man kennen muss: Der Stempel geht nur nach vorne. Eine stornierte Rückgabe
	// lässt ihn stehen, die Karenz läuft dann länger statt kürzer — unschädlich, weil eine
	// wieder offene Ausleihe die Zeile ohnehin vor der Anonymisierung schützt. Gestempelt
	// wird jeder Leser, gelesen wird der Wert nur bei Abgängern.
	// Der Stempel sperrt die Leserzeile, und zwar nach der Ausleihe — gegen die
	// Sperrreihenfolge Schüler → Ausleihe → Exemplar. Bei der Fremdrückgabe über Kreuz an zwei
	// Theken bricht Postgres eine Transaktion ab (40P01, internal/repository/raster_2309_pg_test.go).
	// Das ist hingenommen: Die Theke meldet den Fehler, erneutes Scannen bucht.
	"trg_leser_stempel_rueckgabe @ ausleihen",
	"trg_leser_stempel_schaden @ schadensfaelle",
	// Migration 137: derselbe Trigger wie vorher, aber eine andere Funktion dahinter
	// (leser_aktualisiert_am statt set_aktualisiert_am) — ändert sich nur
	// letzter_vorgang_am, bleibt aktualisiert_am stehen. Eine Rückgabe ist keine Änderung
	// am Leser, und aktualisiert_am ist der Rückfall von repository.sqlAbgangSeit.
	// Diese Ratsche sieht Namen, nicht Funktionskörper; das Verhalten hält
	// internal/jobs/cron_dsgvo_karenz_lesehistorie_pg_test.go und internal/repository/leser_stempel_pg_test.go.
	"trg_schueler_aktualisiert_am @ leser",
	"trg_schueler_fotos_aktualisiert_am @ schueler_fotos",
	"trg_schueler_klasse_vokabular @ leser",
	"trg_systematik_kategorien_aktualisiert_am @ systematik_kategorien",
}

func leseSchemaFakten(t *testing.T, sql string) []string {
	t.Helper()
	pool := pgtest.Pool(t)
	rows, err := pool.Query(context.Background(), sql)
	if err != nil {
		t.Fatalf("Schema lesen: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("Schema lesen: %v", err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Schema lesen: %v", err)
	}
	sort.Strings(out)
	return out
}

// vergleiche meldet in beide Richtungen: Neues, das niemand befragt hat, und Einträge,
// die es nicht mehr gibt (eine Liste, die Erledigtes weiterführt, verliert ihre Aussage).
func vergleiche(t *testing.T, was string, ist, bestand []string, hinweis string) {
	t.Helper()
	if len(ist) == 0 {
		t.Fatalf("%s: die Abfrage liefert nichts — dieses Gate wäre still grün", was)
	}
	drin := map[string]bool{}
	for _, b := range bestand {
		drin[b] = true
	}
	var neu []string
	for _, i := range ist {
		if !drin[i] {
			neu = append(neu, i)
		}
	}
	hat := map[string]bool{}
	for _, i := range ist {
		hat[i] = true
	}
	var weg []string
	for _, b := range bestand {
		if !hat[b] {
			weg = append(weg, b)
		}
	}
	if len(neu) > 0 {
		t.Errorf("%s — neu in der Datenbank:\n  %s\n\n%s", was, strings.Join(neu, "\n  "), hinweis)
	}
	if len(weg) > 0 {
		t.Errorf("%s — steht im Bestand, gibt es aber nicht (mehr):\n  %s\n\nEintrag austragen.",
			was, strings.Join(weg, "\n  "))
	}
}

func TestSchemaGegenrichtung_FremdschluesselAktionen(t *testing.T) {
	ist := leseSchemaFakten(t, `
		SELECT rc.delete_rule||'  '||tc.table_name||'.'||kcu.column_name||' -> '||ccu.table_name
		FROM information_schema.referential_constraints rc
		JOIN information_schema.table_constraints tc ON tc.constraint_name = rc.constraint_name
		JOIN information_schema.key_column_usage kcu ON kcu.constraint_name = rc.constraint_name
		JOIN information_schema.constraint_column_usage ccu ON ccu.constraint_name = rc.constraint_name
		WHERE rc.delete_rule IN ('CASCADE','SET NULL')`)
	vergleiche(t, "Fremdschlüssel mit Löschwirkung", ist, fkAktionenBestand,
		"Diese Zeilen verschwinden oder werden geleert, wenn ihr Bezug fällt — ohne dass "+
			"eine Zeile Go-Code davon weiß. Frage 12: Wer behandelt die Folge? Wer merkt es? "+
			"Steht sie im Protokoll? Dann hier mit der Antwort eintragen.")
}

func TestSchemaGegenrichtung_CheckBedingungen(t *testing.T) {
	ist := leseSchemaFakten(t, `
		SELECT conname FROM pg_constraint
		WHERE contype = 'c' AND connamespace = 'public'::regnamespace`)
	vergleiche(t, "CHECK-Bedingungen", ist, checkBedingungenBestand,
		"Die Datenbank setzt hier eine Regel durch. Frage 12: Kennt der Code sie — und "+
			"verlässt er sich umgekehrt auf etwas, das sie gar nicht verbietet? "+
			"(check_damage_item erlaubt den Geräteschaden ausdrücklich; die Rechnung an die "+
			"Eltern hat ihn trotzdem verloren.)")
}

func TestSchemaGegenrichtung_Trigger(t *testing.T) {
	ist := leseSchemaFakten(t, `
		SELECT DISTINCT trigger_name||' @ '||event_object_table
		FROM information_schema.triggers WHERE trigger_schema = 'public'`)
	vergleiche(t, "Trigger", ist, triggerBestand,
		"Ein Trigger ändert Daten, ohne dass eine Zeile Go-Code davon weiß. Frage 12: "+
			"Was schreibt er um, und rechnet ein Lesepfad noch mit dem Wert von vorher?")
}
