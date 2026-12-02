INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv) VALUES ('Erika', 'Muster', 'mitarbeit@schule.example', 'mitarbeiter', true), ('Hanna', 'Beispiel', 'helfer@schule.example', 'helfer', true) ON CONFLICT DO NOTHING;
INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('DEU','Deutsch'), ('MAT','Mathematik'), ('ENG','Englisch'), ('BIO','Biologie') ON CONFLICT DO NOTHING;
INSERT INTO schlagworte (wort) VALUES ('Tierwelt'), ('Winter'), ('Natur'), ('Krimi'), ('Abenteuer'), ('Weltraum');
INSERT INTO schlagworte (wort, verweis_auf) SELECT 'Zootiere', id FROM schlagworte WHERE wort = 'Tierwelt';
INSERT INTO buecher_titel (titel, untertitel, autor, verlag, erscheinungsjahr, signatur, subject, ist_lernmittel, isbn, cover_url, cover_status, last_counted, listenpreis) VALUES
 ('Der Wald im Winter', 'Spuren, Tiere, Geschichten', 'Beispiel, Anna', 'Musterverlag', 2019, 'Nat / Bei', 'Biologie', false, '9783161484100', '/uploads/muster-wald.png', 'FOUND', '2026-10-12', 16.00),
 ('Kommissar Blau ermittelt', NULL, 'Muster, Karl', 'Musterverlag', 2021, 'Kri / Mus', NULL, false, NULL, '/uploads/muster-blau.png', 'FOUND', '2026-10-12', NULL),
 ('Sternenfahrt', NULL, 'Vorlage, Lea', 'Musterverlag', 2022, 'Abe / Vor', NULL, false, NULL, '/uploads/muster-stern.png', 'FOUND', '2026-10-12', NULL),
 ('Das Pferd am Deich', NULL, 'Beispiel, Jan', 'Nordbuch', 2018, 'Tie / Bei', NULL, false, NULL, '/uploads/muster-pferd.png', 'FOUND', NULL, NULL),
 ('Die Insel der Vögel', NULL, 'Muster, Mara', 'Nordbuch', 2020, 'Nat / Mus', 'Biologie', false, NULL, '/uploads/muster-insel.png', 'FOUND', NULL, NULL),
 ('Deutsch 9', 'Sprach- und Lesebuch', 'Schulbuchhaus', 'Schulbuchhaus', 2020, 'LMF Deu 9', 'Deutsch', true, '9783161484117', '/uploads/muster-deutsch9.png', 'FOUND', '2026-09-03', 27.50),
 ('Mathematik 7', NULL, 'Schulbuchhaus', 'Schulbuchhaus', 2021, 'LMF Mat 7', 'Mathematik', true, NULL, '/uploads/muster-mathe7.png', 'FOUND', '2026-09-03', NULL),
 ('Englisch 8', NULL, 'Schulbuchhaus', 'Schulbuchhaus', 2022, 'LMF Eng 8', 'Englisch', true, NULL, '/uploads/muster-englisch8.png', 'FOUND', '2026-09-03', NULL),
 ('Biologie 5/6', NULL, 'Schulbuchhaus', 'Schulbuchhaus', 2019, 'LMF Bio 5', 'Biologie', true, NULL, '/uploads/muster-bio5.png', 'FOUND', NULL, NULL);
INSERT INTO titel_schlagworte SELECT t.id, s.id FROM buecher_titel t, schlagworte s WHERE (t.titel = 'Der Wald im Winter' AND s.wort IN ('Tierwelt', 'Winter', 'Natur')) OR (t.titel = 'Deutsch 9' AND s.wort IN ('Abenteuer', 'Natur'));
INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv) VALUES ('Paula', 'Muster', 'leitung@schule.example', 'leitung', true) ON CONFLICT DO NOTHING;
INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
SELECT t.id, 'B-' || (40000 + row_number() over (order by t.titel, g))::text, true FROM buecher_titel t, generate_series(1, 3) g;
INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) VALUES
 ('S-10001', 'Mia', 'Sommer', '07A', 'schueler', '2014-03-11', 2030), ('S-10002', 'Jonas', 'Winter', '08B', 'schueler', '2013-05-20', 2029);
-- Die Welt der Theke: eine Klasse, eine Lehrkraft, ein Gerät, eine Vormerkung, eine Sperre.
INSERT INTO leser (barcode_id, vorname, nachname, klasse, art, geburtsdatum, abgaenger_jahr) VALUES
 ('S-10003', 'Lea', 'Linde', '07A', 'schueler', '2014-01-09', 2030), ('S-10004', 'Tim', 'Tanne', '07A', 'schueler', '2014-06-30', 2030),
 ('S-10005', 'Ida', 'Birke', '07A', 'schueler', '2014-08-17', 2030), ('S-10006', 'Ben', 'Buche', '07A', 'schueler', '2013-12-02', 2030),
 ('S-10007', 'Nora', 'Eiche', '07A', 'schueler', '2014-02-21', 2030), ('S-10008', 'Max', 'Ahorn', '07A', 'schueler', '2014-04-05', 2030),
 ('S-10009', 'Finn', 'Fichte', '08B', 'schueler', '2013-03-14', 2029), ('S-10010', 'Emma', 'Esche', '08B', 'schueler', '2013-10-28', 2029);
INSERT INTO leser (barcode_id, vorname, nachname, art) VALUES ('A-10011', 'Karla', 'Kreide', 'lehrkraft');
INSERT INTO geraete (modellname, seriennummer, barcode_id, zubehoer) VALUES ('Tablet 10 Zoll', 'SN-4711', 'G-00001', 'Ladekabel, Stift, Hülle');
-- Mathematik 7: eine zweite Auflage ist hier nicht nötig, aber genug Exemplare für die Klasse.
INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
SELECT t.id, 'B-' || (50000 + row_number() over (order by t.titel, g))::text, true FROM buecher_titel t, generate_series(1, 9) g WHERE t.titel IN ('Mathematik 7', 'Englisch 8');
