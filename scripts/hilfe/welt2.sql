-- Ergänzt welt.sql um alles, was die übrigen Seiten zeigen. Nur erfundene Namen.
INSERT INTO system_einstellungen (schluessel, wert) VALUES ('schule_name','Musterschule'), ('schule_strasse','Musterweg 1'), ('schule_plz','12345'), ('schule_ort','Musterstadt'), ('bestellbedarf_warnung_aktiv','true') ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert;
INSERT INTO signatur_namen (signatur, name) VALUES ('Kri','Krimi'), ('Abe','Abenteuer'), ('Nat','Natur'), ('Tie','Tiere') ON CONFLICT DO NOTHING;
UPDATE schlagworte SET ist_filter = true WHERE wort IN ('Krimi','Abenteuer');
UPDATE leser SET eltern_email = lower(vorname) || '@eltern.example', strasse = 'Lindenweg', hausnummer = '3', plz = '12345', ort = 'Musterstadt' WHERE art = 'schueler' AND vorname <> 'Finn';
-- Überfällig: zwei akut, einer lange.
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
SELECT e.id, l.id, now() - interval '30 days', now() - interval '9 days' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Sternenfahrt' AND l.vorname = 'Tim' ORDER BY e.barcode_id LIMIT 1;
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
SELECT e.id, l.id, now() - interval '26 days', now() - interval '5 days' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Das Pferd am Deich' AND l.vorname = 'Ida' ORDER BY e.barcode_id LIMIT 1;
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, mahnstufe, letztes_mahndatum)
SELECT e.id, l.id, now() - interval '70 days', now() - interval '49 days', 1, now() - interval '20 days' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Kommissar Blau ermittelt' AND l.vorname = 'Finn' ORDER BY e.barcode_id LIMIT 1;
-- Laufend: Schulbücher in 07A, dazu eine Freihand-Ausleihe und das Gerät.
WITH ex AS (SELECT e.id, row_number() OVER (ORDER BY e.barcode_id DESC) n FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id WHERE t.titel = 'Mathematik 7'), ki AS (SELECT id, row_number() OVER (ORDER BY nachname) n FROM leser WHERE klasse = '07A')
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist) SELECT ex.id, ki.id, now() - interval '80 days', date '2027-07-31' FROM ex JOIN ki USING (n) WHERE n <= 5;
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
SELECT e.id, l.id, now() - interval '4 days', now() + interval '17 days' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Der Wald im Winter' AND l.vorname = 'Mia' ORDER BY e.barcode_id LIMIT 1;
INSERT INTO ausleihen (geraet_id, schueler_id, ausgeliehen_am, rueckgabe_frist) SELECT g.id, l.id, now() - interval '2 days', now() + interval '12 days' FROM geraete g, leser l WHERE g.barcode_id = 'G-00001' AND l.vorname = 'Karla';
-- Zurückgegeben: für Historie und Statistik.
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
SELECT e.id, l.id, now() - (n * 9 || ' days')::interval, now() - (n * 9 - 21 || ' days')::interval, now() - (n * 9 - 8 || ' days')::interval
FROM generate_series(2, 20) n JOIN LATERAL (SELECT e.id FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id WHERE NOT t.ist_lernmittel ORDER BY e.barcode_id OFFSET (n % 12) LIMIT 1) e ON true JOIN LATERAL (SELECT id FROM leser WHERE art = 'schueler' ORDER BY nachname OFFSET (n % 8) LIMIT 1) l ON true;
-- Forderungen: eine offen, eine bezahlt.
INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art) SELECT e.id, l.id, 'Einband gerissen', 8.50, 'beschaedigt' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Deutsch 9' AND l.vorname = 'Emma' ORDER BY e.barcode_id LIMIT 1;
INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art, ist_bezahlt) SELECT e.id, l.id, 'Verlust', 12.00, 'nicht_zurueckgegeben', true FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Die Insel der Vögel' AND l.vorname = 'Emma' ORDER BY e.barcode_id LIMIT 1;
-- Vormerkung, Ehemalige, Papierkorb, weitere Geräte.
INSERT INTO vormerkungen (titel_id, schueler_id, notiz) SELECT t.id, l.id, 'für ein Referat' FROM buecher_titel t, leser l WHERE t.titel = 'Der Wald im Winter' AND l.vorname = 'Jonas';
INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr, ist_abgaenger, abgaenger_seit, ist_gesperrt, block_reason) VALUES ('S-10012', 'Olga', 'Weide', '10R1', 'schueler', '2009-04-12', 2026, true, now() - interval '40 days', true, 'Ehemalige');
INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr, deleted_at) VALUES ('S-10013', 'Paul', 'Pappel', '08B', 'schueler', '2013-02-02', 2029, now() - interval '3 days');
INSERT INTO geraete (modellname, seriennummer, barcode_id, zubehoer, ist_ausleihbar, zustand_notiz) VALUES ('Laptop 14 Zoll', 'SN-4712', 'G-00002', 'Netzteil', true, NULL), ('Beamer', 'SN-4713', 'G-00003', 'Kabel, Fernbedienung', false, 'Lampe defekt');
-- Kollegium: ein Konto mit Portal, eine Zugangsanfrage.
INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id) SELECT 'Karla', 'Kreide', 'lehrkraft@schule.example', 'kollegium', true, id FROM leser WHERE barcode_id = 'A-10011' ON CONFLICT DO NOTHING;
INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, zugang_beantragt_am) VALUES ('Theo', 'Tafel', 'theo.tafel@schule.example', 'kollegium', false, now() - interval '1 day') ON CONFLICT DO NOTHING;
INSERT INTO klassen_lehrer_mapping (klasse, lehrer_email) VALUES ('07A', 'lehrkraft@schule.example') ON CONFLICT DO NOTHING;
-- Klassensätze, Reservierung, Meldung. Mathematik 7 steht nicht in der Liste der 07A: Fünf ihrer sieben
-- Kinder haben es, so zeigt das Bild den Klassensatz „aus Ausleihen“.
INSERT INTO class_books (class_name, book_id) SELECT '07A', id FROM buecher_titel WHERE titel IN ('Biologie 5/6', 'Sternenfahrt') ON CONFLICT DO NOTHING;
INSERT INTO class_books (class_name, book_id) SELECT '08B', id FROM buecher_titel WHERE titel IN ('Englisch 8') ON CONFLICT DO NOTHING;
INSERT INTO klassensatz_reservierungen (titel_id, klasse, anzahl, notiz, angefordert_von) SELECT t.id, '07A', 3, 'ab Montag', b.id FROM buecher_titel t, benutzer b WHERE t.titel = 'Sternenfahrt' AND b.email = 'lehrkraft@schule.example';
INSERT INTO klassensatz_reservierungen (titel_id, klasse, anzahl, angefordert_von, erledigt, erledigt_am, erledigt_notiz) SELECT t.id, '08B', 3, b.id, true, now() - interval '6 days', 'liegt im Regal vorn' FROM buecher_titel t, benutzer b WHERE t.titel = 'Das Pferd am Deich' AND b.email = 'lehrkraft@schule.example';
INSERT INTO lehrer_anliegen (art, titel_text, titel_id, klasse, kommentar, angefordert_von) SELECT 'meldung', t.titel, t.id, '07A', 'Bei zwei Büchern fehlen Seiten', b.id FROM buecher_titel t, benutzer b WHERE t.titel = 'Mathematik 7' AND b.email = 'lehrkraft@schule.example';
-- Händler und Bestellungen; die Summen stehen nach dem Nachlass des Topfs wie bei jeder neuen Bestellung.
INSERT INTO lieferanten (name, email, kundennummer, ist_hauptlieferant, kundennummer_schultraeger) VALUES ('Buchhandlung Muster', 'bestellung@muster.example', '10020', true, '10021'), ('Buchhaus Beispiel', 'post@beispiel.example', '77', false, '');
INSERT INTO bestellungen_verlauf (lieferant_id, lieferant_name, lieferant_email, kundennummer, bestelldatum, gesamtbetrag, nachlass, anzahl_exemplare, mittel, token_gueltig_bis) SELECT id, name, email, kundennummer, now() - interval '5 days', 72.60, 12, 3, 'land', now() + interval '25 days' FROM lieferanten WHERE ist_hauptlieferant;
INSERT INTO bestellungen_verlauf (lieferant_id, lieferant_name, lieferant_email, kundennummer, bestelldatum, gesamtbetrag, nachlass, anzahl_exemplare, mittel, bestaetigt_am, bestaetigt_durch, etiketten_groesse) SELECT id, name, email, kundennummer, now() - interval '20 days', 28.80, 10, 2, 'schultraeger', now() - interval '19 days', 'lieferant', 'klein' FROM lieferanten WHERE ist_hauptlieferant;
INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, isbn, menge, einzelpreis, mit_vorab_barcode) SELECT b.id, t.id, t.titel, t.isbn, 3, 27.50, true FROM bestellungen_verlauf b, buecher_titel t WHERE b.mittel = 'land' AND t.titel = 'Deutsch 9';
INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, isbn, menge, einzelpreis, mit_vorab_barcode) SELECT b.id, t.id, t.titel, t.isbn, 2, 16.00, true FROM bestellungen_verlauf b, buecher_titel t WHERE b.mittel = 'schultraeger' AND t.titel = 'Der Wald im Winter';
INSERT INTO buecher_exemplare (barcode_id, titel_id, bestellung_id, bestellstatus, ist_ausleihbar, zustand_notiz) SELECT 'B-' || (60000 + g), t.id, b.id, 'im_zulauf', false, 'Im Zulauf' FROM generate_series(1, 3) g, bestellungen_verlauf b, buecher_titel t WHERE b.mittel = 'land' AND t.titel = 'Deutsch 9';
INSERT INTO buecher_exemplare (barcode_id, titel_id, bestellung_id, zugang_am) SELECT 'B-' || (60010 + g), t.id, b.id, now() - interval '12 days' FROM generate_series(1, 2) g, bestellungen_verlauf b, buecher_titel t WHERE b.mittel = 'schultraeger' AND t.titel = 'Der Wald im Winter';
-- Inventuren: eine ist fertig mit Fehlbestand; die laufende entsteht in der Aufnahme.
INSERT INTO inventur_sessions (scope_type, scope_label, gestartet_am, abgeschlossen_am, verloren_gemeldet, erfasst_gemeldet) VALUES ('global', 'Komplette Bibliothek', now() - interval '50 days', now() - interval '49 days', 1, 24);
INSERT INTO inventur_verluste (session_id, exemplar_id, barcode_id, titel, autor, signatur, gebucht_am) SELECT s.id, e.id, e.barcode_id, t.titel, t.autor, t.signatur, now() - interval '49 days' FROM inventur_sessions s, buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id WHERE s.abgeschlossen_am IS NOT NULL AND t.titel = 'Die Insel der Vögel' ORDER BY e.barcode_id DESC LIMIT 1;
UPDATE buecher_exemplare e SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST', ist_ausleihbar = false, ausgesondert_am = now() - interval '49 days' FROM inventur_verluste v WHERE v.exemplar_id = e.id;

-- Für Löschen und Zusammenführen: zwei Kinder ohne Ausleihen, die dieselbe Person sein könnten.
INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) VALUES ('S-10014', 'Uwe', 'Ulme', '08B', 'schueler', '2013-06-06', 2029), ('S-10015', 'Uwe', 'Ulme-Weide', '08B', 'schueler', '2013-06-06', 2029);
-- Angaben für den Bescheid.
INSERT INTO system_einstellungen (schluessel, wert) VALUES ('bescheid_bereich_nr','99'), ('bescheid_schulnummer','9999'), ('bescheid_aufsicht','Musteramt, Musterstraße 1, 12345 Musterstadt'), ('bescheid_schulleitung','Vera Vorbild') ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert;
-- Eine gewonnene Auswahl für den LMF-Plan der Lehrkräfte bleibt leer: Der Plan entsteht in der Aufnahme.
-- Ein überfälliges Schulbuch mit Preis: Daraus entsteht der Bescheid.
INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist) SELECT e.id, l.id, now() - interval '120 days', now() - interval '49 days' FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id, leser l WHERE t.titel = 'Englisch 8' AND l.vorname = 'Finn' ORDER BY e.barcode_id DESC LIMIT 1;
UPDATE buecher_exemplare e SET einkaufspreis = 24.90, erworben_am = current_date - 700 FROM buecher_titel t WHERE t.id = e.titel_id AND t.titel = 'Englisch 8';

-- Die Bestellung an den Händler: Link erzeugt, Mail gescheitert. Dazu eine, die auf den Händler wartet.
UPDATE bestellungen_verlauf SET bestaetigungs_token_hash = md5('muster-land'), mail_gescheitert_am = now() - interval '5 days' WHERE mittel = 'land';
INSERT INTO bestellungen_verlauf (lieferant_id, lieferant_name, lieferant_email, kundennummer, bestelldatum, gesamtbetrag, nachlass, anzahl_exemplare, mittel, bestaetigungs_token_hash, token_gueltig_bis) SELECT id, name, email, kundennummer_schultraeger, now() - interval '2 days', 21.60, 10, 1, 'schultraeger', md5('muster-wartet'), now() + interval '28 days' FROM lieferanten WHERE ist_hauptlieferant;
INSERT INTO bestellungen_positionen (bestellung_id, titel_id, titel_name, menge, einzelpreis, mit_vorab_barcode) SELECT b.id, t.id, t.titel, 1, 24.00, true FROM bestellungen_verlauf b, buecher_titel t WHERE b.bestaetigungs_token_hash = md5('muster-wartet') AND t.titel = 'Das Pferd am Deich';
