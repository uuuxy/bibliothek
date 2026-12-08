-- Mitarbeiter sehen „Mein Portal“ ab Werk nicht (docs/FACHKONZEPT.md, Rollen); das Portal hängt
-- ganz an create_reservations. Bestehende Anlagen trugen dort die alte Vorgabe true, keine
-- Entscheidung eines Admins. Wer einem Mitarbeiter das Portal danach gibt, tut es unter
-- Benutzer & Rechte; die Migration läuft nur einmal und dreht das nicht zurück.
--
-- Ohne Messung: Die Anweisung trifft höchstens eine Zeile, role_permissions ist je Rolle und Recht
-- eindeutig; wer davon betroffen ist, sind alle Konten mit der Rolle Mitarbeiter.
DO $$
BEGIN
    IF to_regclass('public.role_permissions') IS NULL THEN
        RETURN;
    END IF;

    UPDATE role_permissions
       SET allowed = false
     WHERE role = 'MITARBEITER'
       AND permission = 'create_reservations'
       AND allowed;
END $$;
