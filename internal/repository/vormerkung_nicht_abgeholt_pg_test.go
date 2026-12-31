package repository

import (
	"testing"
	"time"

	"bibliothek/internal/pgtest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5"
)

// legeInsAbholfach legt das Exemplar für den Schüler ins Abholfach; die Frist läuft noch zwei Tage.
func (f regalFall) legeInsAbholfach(t *testing.T, name string, exemplar int) {
	t.Helper()
	f.setze(t, `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '2 days')`, f.titel, f.leser[name], f.exemplare[exemplar])
}

// lasseVerfallen lässt die Frist aller Bücher im Abholfach enden und den stündlichen Lauf kommen.
func (f regalFall) lasseVerfallen(t *testing.T) {
	t.Helper()
	f.setze(t, `UPDATE vormerkungen SET bereitgestellt_bis = now() - interval '1 minute' WHERE status = 'abholbereit'`)
	if _, _, err := f.abfragen.LasseAbgelaufeneVerfallen(t.Context()); err != nil {
		t.Fatalf("LasseAbgelaufeneVerfallen: %v", err)
	}
}

// nichtAbgeholt nennt die Nummern auf der Liste „Zurück ins Regal“ und verlangt, dass die Zahl am
// Menüpunkt dazu passt.
func (f regalFall) nichtAbgeholt(t *testing.T) []string {
	t.Helper()
	liste, err := f.abfragen.LadeNichtAbgeholte(t.Context(), f.konto)
	if err != nil || liste == nil {
		t.Fatalf("LadeNichtAbgeholte = %v, %v; erwartet eine Liste, nie nil", liste, err)
	}
	if anzahl, err := f.abfragen.ZaehleNichtAbgeholte(t.Context(), f.konto); err != nil || anzahl != len(liste) {
		t.Errorf("ZaehleNichtAbgeholte = %d, %v; erwartet %d wie die Liste", anzahl, err, len(liste))
	}
	nummern := []string{}
	for _, e := range liste {
		nummern = append(nummern, e.Barcode)
	}
	return nummern
}

// verlangeNichtAbgeholt vergleicht die Liste „Zurück ins Regal“ mit den erwarteten Nummern.
func (f regalFall) verlangeNichtAbgeholt(t *testing.T, wann string, nummern ...string) {
	t.Helper()
	if diff := cmp.Diff(nummern, f.nichtAbgeholt(t), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("%s: Zurück ins Regal (-erwartet +ist):\n%s", wann, diff)
	}
}

// fuerWen nennt den Schüler, für den das Exemplar im Abholfach liegt, leer ohne.
func (f regalFall) fuerWen(t *testing.T, exemplar int) string {
	t.Helper()
	liegt, _, err := FindeVormerkungAmExemplar(t.Context(), f.pool, f.exemplare[exemplar])
	if err != nil {
		t.Fatalf("FindeVormerkungAmExemplar: %v", err)
	}
	return liegt.Vorname
}

// Wird ein Buch im Abholfach frei, ohne dass es jemand mitnimmt, steht es auf der Liste „Zurück ins
// Regal“, gleich auf welchem Weg.
func TestLadeNichtAbgeholte_JederWegAusDemAbholfach(t *testing.T) {
	inTx := func(tu func(*testing.T, regalFall, pgx.Tx) error) func(*testing.T, regalFall) {
		return func(t *testing.T, f regalFall) {
			t.Helper()
			pgtest.InTx(t, f.pool, func(tx pgx.Tx) error { return tu(t, f, tx) })
		}
	}
	for _, fall := range []struct {
		name string
		tu   func(*testing.T, regalFall)
	}{
		{"nicht abgeholt", func(t *testing.T, f regalFall) { f.lasseVerfallen(t) }},
		{"Vormerkung gelöscht", func(t *testing.T, f regalFall) {
			var id string
			if err := f.pool.QueryRow(t.Context(), `SELECT id FROM vormerkungen`).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if _, err := f.abfragen.Loesche(t.Context(), id); err != nil {
				t.Fatalf("Loesche: %v", err)
			}
		}},
		{"Schüler geht ab", inTx(func(t *testing.T, f regalFall, tx pgx.Tx) error {
			_, err := LoescheVormerkungenUndRueckeNach(t.Context(), tx, []string{f.leser["Mia"]})
			return err
		})},
		{"Schüler im Papierkorb", inTx(func(t *testing.T, f regalFall, tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `UPDATE leser SET deleted_at = now() WHERE id = $1`, f.leser["Mia"]); err != nil {
				return err
			}
			return gibAbholfachFrei(t.Context(), tx, f.leser["Mia"])
		})},
		{"anderes Exemplar genommen", inTx(func(t *testing.T, f regalFall, tx pgx.Tx) error {
			bereit, err := LoescheErfuellteVormerkung(t.Context(), tx, f.titel, f.leser["Mia"])
			if err != nil {
				return err
			}
			_, err = RueckeNachMitExemplar(t.Context(), tx, *bereit, f.titel, time.Now())
			return err
		})},
	} {
		t.Run(fall.name, func(t *testing.T) {
			f := legeRegalFallAn(t, 2)
			f.legeInsAbholfach(t, "Mia", 1)
			f.verlangeNichtAbgeholt(t, "solange es für Mia bereitliegt")

			fall.tu(t, f)
			f.verlangeNichtAbgeholt(t, "danach", "BC-REGAL-1")
			// Bekommen kann es trotzdem jeder.
			if frei, _ := f.verfuegbar(t); frei != 2 {
				t.Errorf("verfügbar = %d, erwartet 2", frei)
			}

			fuer, err := f.abfragen.StelleZurueckInsRegal(t.Context(), f.exemplare[1])
			if err != nil || fuer != "" {
				t.Fatalf("StelleZurueckInsRegal = %q, %v; erwartet keinen Wartenden", fuer, err)
			}
			f.verlangeNichtAbgeholt(t, "zurückgestellt")
		})
	}
}

// Bewegt sich das Buch, liegt es nicht mehr nicht abgeholt im Abholfach, und auch später kommt es von
// selbst nicht wieder auf die Liste.
func TestLadeNichtAbgeholte_JedeBewegungBeendetEs(t *testing.T) {
	jetzt := func(t *testing.T, f regalFall) {
		t.Helper()
		if err := StempleBewegungZum(t.Context(), f.pool, f.exemplare[0], nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, fall := range []struct {
		name     string
		tu       func(*testing.T, regalFall)
		hebtsAuf func(*testing.T, regalFall)
	}{
		{"verliehen und zurück", func(t *testing.T, f regalFall) {
			f.setze(t, `INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist) VALUES ($1, $2, now() + interval '14 days')`,
				f.exemplare[0], f.leser["Zoe"])
			jetzt(t, f)
		}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE ausleihen SET rueckgabe_am = now()`)
			jetzt(t, f)
		}},
		{"gesperrt und wieder frei", func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, f.exemplare[0])
		}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE buecher_exemplare SET ist_ausleihbar = true WHERE id = $1`, f.exemplare[0])
		}},
		{"ausgesondert und wieder da", func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`, f.exemplare[0])
		}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE buecher_exemplare SET ist_ausgesondert = false, aussonderung_grund = NULL WHERE id = $1`, f.exemplare[0])
		}},
	} {
		t.Run(fall.name, func(t *testing.T) {
			f := legeRegalFallAn(t, 1)
			f.legeInsAbholfach(t, "Mia", 0)
			f.lasseVerfallen(t)
			f.verlangeNichtAbgeholt(t, "vorher", "BC-REGAL-0")
			fall.tu(t, f)
			f.verlangeNichtAbgeholt(t, "danach")
			fall.hebtsAuf(t, f)
			f.verlangeNichtAbgeholt(t, "wieder frei")
		})
	}
}

// Merkt jemand ein Buch vor, das noch im Abholfach liegt, bleibt es gleich für ihn dort, mit neuer
// Abholfrist: an der Theke wie im Schülerkonto. Wer danach kommt, bekommt das aus dem Regal.
func TestLegeAn_NimmtWasNochImAbholfachLiegt(t *testing.T) {
	for _, fall := range []struct {
		name  string
		merke func(*testing.T, regalFall) error
	}{
		{"Theke", func(t *testing.T, f regalFall) error {
			_, err := f.abfragen.LegeAn(t.Context(), f.titel, "", f.leser["Ben"])
			return err
		}},
		{"Schülerkonto", func(t *testing.T, f regalFall) error {
			_, err := f.abfragen.LegeEigeneAn(t.Context(), f.titel, f.leser["Ben"], 5)
			return err
		}},
	} {
		t.Run(fall.name, func(t *testing.T) {
			f := legeRegalFallAn(t, 2)
			f.legeInsAbholfach(t, "Mia", 1)
			f.lasseVerfallen(t)
			f.abfragen.jetzt = func() time.Time { return time.Now().Add(time.Second) }
			if err := fall.merke(t, f); err != nil {
				t.Fatalf("Ben merkt vor: %v", err)
			}
			if fuer := f.fuerWen(t, 1); fuer != "Ben" {
				t.Errorf("das Buch im Abholfach ist für %q, erwartet Ben", fuer)
			}
			f.verlangeNichtAbgeholt(t, "für Ben bereit")
			if liste := f.liste(t); liste != "" {
				t.Errorf("Für Schüler zurücklegen: %q, erwartet nichts: Es liegt schon da", liste)
			}
			want, err := BestimmeAbholfrist(t.Context(), f.pool, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			var frist time.Time
			if err := f.pool.QueryRow(t.Context(), `SELECT bereitgestellt_bis FROM vormerkungen`).Scan(&frist); err != nil || !frist.Equal(want) {
				t.Errorf("Abholfrist %v, %v; erwartet %v wie bei jeder Zuteilung", frist, err, want)
			}

			f.merkeVor(t, "Tom")
			if liste := f.liste(t); liste != "Tom 1" {
				t.Errorf("Für Schüler zurücklegen: %q, erwartet Tom mit dem Buch im Regal", liste)
			}

			// Holt auch Ben es nicht ab, ist es wieder nicht abgeholt. Tom wartet noch und bekommt es.
			f.lasseVerfallen(t)
			if fuer := f.fuerWen(t, 1); fuer != "Tom" {
				t.Errorf("nach Ben ist das Buch für %q, erwartet Tom", fuer)
			}
		})
	}
}

// Liegen zwei nicht abgeholte da und merkt einer vor, bekommt er das länger freie; das andere bleibt auf
// der Liste. Ein Buch eines anderen Titels geht niemanden etwas an.
func TestLegeAn_VonZweiNichtAbgeholtenBleibtEinsAufDerListe(t *testing.T) {
	f := legeRegalFallAn(t, 2)
	f.legeInsAbholfach(t, "Mia", 1)
	f.lasseVerfallen(t)
	f.legeInsAbholfach(t, "Zoe", 0)
	f.lasseVerfallen(t)
	f.verlangeNichtAbgeholt(t, "das am längsten freie zuerst", "BC-REGAL-1", "BC-REGAL-0")

	fremd := legeSignaturMitExemplarenAn(t, f.pool, "Fremd", 1)
	if _, err := f.abfragen.LegeAn(t.Context(), titelIDVonExemplar(t, f.pool, fremd[0]), "", f.leser["Ben"]); err != nil {
		t.Fatal(err)
	}
	f.verlangeNichtAbgeholt(t, "Ben merkt einen anderen Titel vor", "BC-REGAL-1", "BC-REGAL-0")

	var vorher, nachher time.Time
	const frei = `SELECT abholfach_freigegeben_am FROM buecher_exemplare WHERE id = $1`
	if err := f.pool.QueryRow(t.Context(), frei, f.exemplare[0]).Scan(&vorher); err != nil {
		t.Fatal(err)
	}
	f.merkeVor(t, "Tom")
	f.verlangeNichtAbgeholt(t, "Tom hat eins", "BC-REGAL-0")
	if fuer := f.fuerWen(t, 1); fuer != "Tom" {
		t.Errorf("das länger freie Buch ist für %q, erwartet Tom", fuer)
	}
	if err := f.pool.QueryRow(t.Context(), frei, f.exemplare[0]).Scan(&nachher); err != nil || !nachher.Equal(vorher) {
		t.Errorf("das übrige Buch gilt als frei seit %v, %v; erwartet unverändert %v", nachher, err, vorher)
	}
}

// Wer beim Ablauf nicht abholen durfte und es jetzt darf, bekommt das liegen gebliebene Buch mit dem
// nächsten stündlichen Lauf. Sonst schickte die eine Liste ans Regal, und die andere stellte dasselbe Buch
// zurück.
func TestLasseAbgelaufeneVerfallen_LiegenGebliebenesGehtAnDenDerJetztAbholenDarf(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.legeInsAbholfach(t, "Mia", 0)
	f.merkeVor(t, "Tom")
	f.setze(t, `UPDATE leser SET ist_gesperrt = true, block_reason = 'Test' WHERE id = $1`, f.leser["Tom"])
	f.lasseVerfallen(t)
	f.verlangeNichtAbgeholt(t, "Tom ist gesperrt", "BC-REGAL-0")
	stuendlich := func(wann string, zugeteilt int) {
		t.Helper()
		verfallen, neuBereit, err := f.abfragen.LasseAbgelaufeneVerfallen(t.Context())
		if err != nil || verfallen != 0 || neuBereit != zugeteilt {
			t.Errorf("%s: LasseAbgelaufeneVerfallen = %d, %d, %v; erwartet keinen Verfall und %d Zuteilungen", wann, verfallen, neuBereit, err, zugeteilt)
		}
	}
	stuendlich("Tom ist gesperrt", 0)

	f.setze(t, `UPDATE leser SET ist_gesperrt = false, block_reason = NULL WHERE id = $1`, f.leser["Tom"])
	stuendlich("Tom darf abholen", 1)
	if fuer := f.fuerWen(t, 0); fuer != "Tom" {
		t.Errorf("das Buch ist für %q, erwartet Tom", fuer)
	}
	f.verlangeNichtAbgeholt(t, "Tom darf abholen")
}

// Die Zeile sagt, welches Buch es ist und wohin es gehört. Jedes Konto sieht, was zu seinen Bereichen
// gehört, wie bei „Für Schüler zurücklegen“.
func TestLadeNichtAbgeholte_ZeileUndBereiche(t *testing.T) {
	f := legeRegalFallAn(t, 2)
	f.setze(t, `UPDATE buecher_titel SET isbn = '9783551551672', cover_url = '/uploads/covers/regal.webp' WHERE id = $1`, f.titel)
	f.setze(t, `UPDATE buecher_exemplare SET standort = 'Raum 12', signatur = 'Eng' WHERE id = $1`, f.exemplare[0])
	for i, name := range []string{"Mia", "Tom"} {
		f.legeInsAbholfach(t, name, i)
		f.lasseVerfallen(t)
	}
	liste, err := f.abfragen.LadeNichtAbgeholte(t.Context(), f.konto)
	if err != nil {
		t.Fatalf("LadeNichtAbgeholte: %v", err)
	}
	zeile := NichtAbgeholtesExemplar{Titel: "Regalbuch", ISBN: "9783551551672", CoverURL: "/uploads/covers/regal.webp"}
	eigen, normal := zeile, zeile
	eigen.ID, eigen.Barcode, eigen.Signatur, eigen.Standort = f.exemplare[0], "BC-REGAL-0", "Eng", "Raum 12"
	normal.ID, normal.Barcode, normal.Signatur = f.exemplare[1], "BC-REGAL-1", "Rega"
	if diff := cmp.Diff([]NichtAbgeholtesExemplar{eigen, normal}, liste); diff != "" {
		t.Errorf("LadeNichtAbgeholte (-erwartet +ist):\n%s", diff)
	}

	f.setze(t, `UPDATE benutzer SET zustaendig = ARRAY[$2]::text[] WHERE id = $1`, f.konto, BereichLernmittel)
	f.verlangeNichtAbgeholt(t, "nur für Lernmittel zuständig")
}

// Hat es inzwischen jemand vorgemerkt, nennt der Klick ihn, und das Buch bleibt für ihn bereit. Ist es
// verliehen, schon zurückgestellt oder gelöscht, ist nichts zu tun.
func TestStelleZurueckInsRegal_InzwischenVergeben(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.legeInsAbholfach(t, "Mia", 0)
	f.lasseVerfallen(t)
	klick := func(wann, exemplar, erwartet string) {
		t.Helper()
		if fuer, err := f.abfragen.StelleZurueckInsRegal(t.Context(), exemplar); err != nil || fuer != erwartet {
			t.Errorf("%s: StelleZurueckInsRegal = %q, %v; erwartet %q", wann, fuer, err, erwartet)
		}
	}
	f.merkeVor(t, "Ben")
	klick("für Ben vorgemerkt", f.exemplare[0], "Ben Test, 06B")
	if fuer := f.fuerWen(t, 0); fuer != "Ben" {
		t.Errorf("nach dem Klick ist das Buch für %q, erwartet weiter Ben", fuer)
	}

	f.lasseVerfallen(t)
	klick("nicht abgeholt", f.exemplare[0], "")
	klick("schon zurückgestellt", f.exemplare[0], "")
	klick("gelöscht", "00000000-0000-4000-8000-000000000001", "")
	f.verlangeNichtAbgeholt(t, "am Ende")
}

// Darf ein Wartender erst abholen, seit das Buch frei ist, bekommt er es mit dem Klick, wie beim Scan an der
// Theke. Sonst stünde es im Regal, und „Für Schüler zurücklegen“ schickte gleich danach dorthin.
func TestStelleZurueckInsRegal_EinWartenderDarfJetztAbholen(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.legeInsAbholfach(t, "Mia", 0)
	f.merkeVor(t, "Tom")
	f.setze(t, `UPDATE leser SET ist_gesperrt = true, block_reason = 'Test' WHERE id = $1`, f.leser["Tom"])
	f.lasseVerfallen(t)
	f.setze(t, `UPDATE leser SET ist_gesperrt = false, block_reason = NULL WHERE id = $1`, f.leser["Tom"])
	f.verlangeNichtAbgeholt(t, "vor dem Klick", "BC-REGAL-0")
	if fuer, err := f.abfragen.StelleZurueckInsRegal(t.Context(), f.exemplare[0]); err != nil || fuer != "Tom Test, 06B" {
		t.Errorf("StelleZurueckInsRegal = %q, %v; erwartet Tom", fuer, err)
	}
	if fuer := f.fuerWen(t, 0); fuer != "Tom" {
		t.Errorf("nach dem Klick ist das Buch für %q, erwartet Tom", fuer)
	}
	f.verlangeNichtAbgeholt(t, "nach dem Klick")
}

// Ging die Uhr des Servers vor, als das Buch frei wurde, bleibt der Stempel stehen, denn er läuft nie
// rückwärts. Zurückgestellt ist das Buch trotzdem.
func TestStelleZurueckInsRegal_UhrGingVor(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.legeInsAbholfach(t, "Mia", 0)
	f.setze(t, `UPDATE buecher_exemplare SET letzte_bewegung_am = now() + interval '1 hour' WHERE id = $1`, f.exemplare[0])
	f.lasseVerfallen(t)
	f.verlangeNichtAbgeholt(t, "vorher", "BC-REGAL-0")
	if fuer, err := f.abfragen.StelleZurueckInsRegal(t.Context(), f.exemplare[0]); err != nil || fuer != "" {
		t.Fatalf("StelleZurueckInsRegal = %q, %v", fuer, err)
	}
	f.verlangeNichtAbgeholt(t, "zurückgestellt")
}

// Merkt Ben das Buch in dem Augenblick vor, in dem jemand „Im Regal“ klickt, erfährt es, wer klickt: Der
// Klick sieht erst nach, wenn Bens Vormerkung steht.
func TestStelleZurueckInsRegal_WartetAufDieVormerkung(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.legeInsAbholfach(t, "Mia", 0)
	f.lasseVerfallen(t)
	vormerken := halteOffen(t, f.pool, func(tx pgx.Tx) error {
		_, err := schreibeVormerkung(t.Context(), tx, f.titel, "", f.leser["Ben"], time.Now())
		return err
	})
	var fuer string
	if err := warteUndGibFrei(t, f.pool, vormerken, func() (err error) {
		fuer, err = f.abfragen.StelleZurueckInsRegal(t.Context(), f.exemplare[0])
		return err
	}); err != nil || fuer != "Ben Test, 06B" {
		t.Errorf("StelleZurueckInsRegal = %q, %v; erwartet Ben Test, 06B", fuer, err)
	}
}

// Stellt jemand das Buch gerade zurück, wartet das Vormerken nicht auf ihn: Ben steht dann auf der Liste
// „Für Schüler zurücklegen“.
func TestLegeAn_BuchWirdGeradeZurueckgestellt(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.legeInsAbholfach(t, "Mia", 0)
	f.lasseVerfallen(t)
	klick := halteOffen(t, f.pool, func(tx pgx.Tx) error {
		_, err := NimmAusDemAbholfach(t.Context(), tx, f.exemplare[0])
		return err
	})
	f.merkeVor(t, "Ben")
	if err := klick.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if liste := f.liste(t); liste != "Ben 1" {
		t.Errorf("Für Schüler zurücklegen: %q, erwartet Ben", liste)
	}
	f.verlangeNichtAbgeholt(t, "zurückgestellt")
}

// Kommt ein Buch in den Bestand, während ein anderer Platz den einzigen Wartenden bedient, geht es ins
// Regal. Auf „Zurück ins Regal“ steht es nicht: Im Abholfach lag es nie.
func TestHoleExemplarZurueck_DenWartendenBedientGeradeEinAnderer(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.setze(t, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, f.exemplare[0])
	f.merkeVor(t, "Ben")
	bedient := halteOffen(t, f.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `SELECT FROM vormerkungen FOR UPDATE`)
		return err
	})
	befund, err := HoleExemplarZurueck(t.Context(), f.pool, f.exemplare[0], f.konto)
	if err != nil || befund.AbholfachFuer != "" {
		t.Fatalf("HoleExemplarZurueck = %+v, %v; erwartet niemanden im Abholfach", befund, err)
	}
	if err := bedient.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.verlangeNichtAbgeholt(t, "eingegangen")
}
