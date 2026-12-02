-- =============================================================================
-- Migration 193: Ein Warenkorb für die ganze Bücherei, auf dem Server
-- =============================================================================
-- Der Warenkorb des Bestellwesens lag nur im Speicher des Fensters: Schließen, Neuladen oder ein
-- Absturz nahmen ihn mit, und jedes Fenster hatte seinen eigenen. Jetzt gibt es einen für die
-- Bücherei, eine Zeile je Titel (repository/warenkorb.go). Was bestellt wird, verlässt ihn in
-- derselben Transaktion wie die Bestellung (service.BestellDienst.LegeAn).
--
-- Idempotent: CREATE TABLE IF NOT EXISTS.
-- =============================================================================

CREATE TABLE IF NOT EXISTS warenkorb (
    -- Ein Titel steht nur einmal im Warenkorb; ein zweites Hineinlegen erhöht die Menge. Fällt
    -- der Titel weg, fällt seine Zeile mit; das Zusammenführen zweier Titel legt sie vorher zusammen.
    titel_id        UUID PRIMARY KEY REFERENCES buecher_titel(id) ON DELETE CASCADE,
    menge           INTEGER NOT NULL
        CONSTRAINT chk_warenkorb_menge CHECK (menge >= 1),
    preis           NUMERIC(10,2) NOT NULL DEFAULT 0
        CONSTRAINT chk_warenkorb_preis CHECK (preis >= 0),
    -- Der DNB-Ladenpreis, mit dem die Zeile kam: Er unterscheidet einen übernommenen Preis von
    -- einem getippten.
    preis_vorschlag NUMERIC(10,2) NOT NULL DEFAULT 0
        CONSTRAINT chk_warenkorb_preis_vorschlag CHECK (preis_vorschlag >= 0),
    -- Etiketten dieser Position auf dem Barcodebogen an den Lieferanten.
    mit_etiketten   BOOLEAN NOT NULL DEFAULT true,
    -- Der Topf, dasselbe Vokabular wie bestellungen_verlauf.mittel.
    mittel          TEXT NOT NULL
        CONSTRAINT chk_warenkorb_mittel CHECK (mittel IN ('land', 'schultraeger', 'spende')),
    -- Die Reihenfolge der Anzeige: wie hineingelegt.
    angelegt_am     TIMESTAMPTZ NOT NULL DEFAULT now()
);
