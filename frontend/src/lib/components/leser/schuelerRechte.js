// Welche Aktionen die Schüler-Ansichten anbieten, entscheidet das Recht — dasselbe,
// das der Server an der jeweiligen Route verlangt (internal/api/routen_leser.go).
//
// Ein Schalter auf der Berechtigungsseite wirkt nur, wenn die Oberfläche ihn liest, statt
// `role === 'admin'` zu fragen. Die Zuordnung steht einmal hier, damit Profil und
// Verzeichnis nicht auseinanderlaufen (Ratsche: frontend-hygiene-rechte.test.js).
import { hatRecht } from '../../menue.js';

/**
 * @param {any} user  authStore.currentUser
 * @returns {{ einsehen: boolean, anlegen: boolean, bearbeiten: boolean, sperren: boolean, hinweisUebergehen: boolean, schadenMelden: boolean, forderungen: boolean, bescheidErstellen: boolean, ehemaligMitZugang: boolean, zusammenfuehrenMitZugang: boolean, loeschen: boolean, loeschenMitZugang: boolean, endgueltigLoeschen: boolean, mitBuechernLoeschen: boolean, auskunft: boolean, auskunftMitKonto: boolean, foto: boolean, frist: boolean, zusammenfuehren: boolean }}
 */
export function schuelerRechte(user) {
	return {
		// Kontoauszug, Ersatzforderung, Ausweisdruck (GET /api/print/…)
		einsehen: hatRecht(user, 'view_students'),
		// POST /api/schueler
		anlegen: hatRecht(user, 'create_students'),
		// Stammdaten, Abgangsjahr und einen Kollegen als ehemalig markieren (PATCH /api/schueler/{id})
		bearbeiten: hatRecht(user, 'edit_students'),
		// Hängt am Kollegen ein Zugang (`hat_zugang`), verlangt das Markieren zusätzlich manage_users:
		// Es schließt das Konto, und „Wieder aktiv setzen“ öffnet es (internal/api/leser/leser_ehemalig.go).
		ehemaligMitZugang: hatRecht(user, 'manage_users'),
		// Sperren und Aufheben (PATCH /api/admin/students/{id}/lock)
		sperren: hatRecht(user, 'lock_students'),
		// Einen Hinweis an der Theke einmalig übergehen (override_block beim Scan)
		hinweisUebergehen: hatRecht(user, 'override_warnings'),
		// Verlust oder Schaden melden (POST /api/damage/report, GET …/ersatzwert-vorschlag)
		schadenMelden: hatRecht(user, 'report_damage'),
		// Forderungen als bezahlt buchen oder stornieren (POST /api/schadensfaelle/{id}/…)
		forderungen: hatRecht(user, 'manage_claims'),
		// Einen Bescheid über den Schaden erstellen (POST /api/schueler/{id}/bescheide)
		bescheidErstellen: hatRecht(user, 'issue_notices'),
		// Papierkorb: DELETE /api/schueler/{id}, GET …/deleted, POST …/restore
		loeschen: hatRecht(user, 'delete_students'),
		// Hängt am Leser ein Zugang (`hat_zugang`), verlangt das Löschen zusätzlich manage_users:
		// Mit ihm fällt das Konto (internal/api/leser/papierkorb.go, kontoregel).
		loeschenMitZugang: hatRecht(user, 'manage_users'),
		// DELETE /api/schueler/deleted/{id} — sofortiges endgültiges Löschen aus dem
		// Papierkorb (Art.-17-Löschverlangen), nicht dasselbe Recht wie der Soft-Delete
		endgueltigLoeschen: hatRecht(user, 'manage_students_admin'),
		// Ehemalige samt Büchern löschen, die Bücher als Verlust (ehemaligeLoeschen.js).
		mitBuechernLoeschen: hatRecht(user, 'manage_students_admin'),
		// GET /api/schueler/{id}/dsgvo-auskunft — über einen Leser mit Zugangskonto nur
		// zusammen mit auskunftMitKonto (darfAuskunftUeber)
		auskunft: hatRecht(user, 'disclose_student_data'),
		// Zeigt auf den Leser ein Zugangskonto, verlangt der Server zusätzlich manage_users: Die
		// Auskunft nennt dann Konto, Kontoereignisse und selbst bearbeitete Vorgänge mit
		// IP-Adresse (internal/api/leser/dsgvo_auskunft.go, dsgvoKontoRecht).
		auskunftMitKonto: hatRecht(user, 'manage_users'),
		// POST /api/schueler/{id}/photo
		foto: hatRecht(user, 'upload_photos'),
		// POST /api/ausleihen/{id}/verlaengern, PATCH /api/admin/ausleihen/{id}/faelligkeit
		frist: hatRecht(user, 'extend_loans'),
		// POST /api/schueler/{id}/zusammenfuehren — zwei Datensätze, ein Mensch (Umbenennung
		// ohne Schüler-ID, Dublette). Unumkehrbar, deshalb ein eigenes Recht, das der Admin
		// einzeln delegieren kann.
		zusammenfuehren: hatRecht(user, 'merge_students'),
		// Hat eine der beiden Personen einen Zugang (`hat_zugang`), verlangt der Server zusätzlich
		// manage_users (leser_zusammenfuehren.go); die Akte sperrt den Knopf deshalb vorher.
		zusammenfuehrenMitZugang: hatRecht(user, 'manage_users')
	};
}

/**
 * Bietet die Akte DIESES Lesers die DSGVO-Auskunft an? `profil.email` ist die Adresse am
 * Zugangskonto (internal/api/leser/leserakte.go); leer heißt: kein Konto. `fruehere_konten`
 * zählt gelöschte Konten; auch sie nennt die Auskunft, und der Server verlangt dafür manage_users.
 * @param {ReturnType<typeof schuelerRechte>} rechte
 * @param {{ email?: string, fruehere_konten?: number } | null | undefined} profil
 * @returns {boolean}
 */
export function darfAuskunftUeber(rechte, profil) {
	const konto = !!profil?.email || (profil?.fruehere_konten ?? 0) > 0;
	return rechte.auskunft && (!konto || rechte.auskunftMitKonto);
}
