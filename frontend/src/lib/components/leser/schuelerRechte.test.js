import { describe, it, expect } from 'vitest';
import { schuelerRechte, darfAuskunftUeber } from './schuelerRechte.js';

// Die DSGVO-Auskunft über einen Leser mit Zugangskonto verlangt am Server zusätzlich
// manage_users (internal/api/leser/dsgvo_auskunft.go, TestDSGVOAuskunft_KontoVerlangtKontenrecht). Die Akte
// bietet den Knopf nach derselben Regel an — sonst stünde er bei der Leitung da und endete
// mit 403.
describe('darfAuskunftUeber', () => {
	const leitung = { rolle: 'leitung', permissions: ['view_students', 'disclose_student_data'] };
	const mitKontenrecht = { ...leitung, permissions: [...leitung.permissions, 'manage_users'] };
	const kollegeMitKonto = { email: 'kora@schule.invalid' };
	const ohneKonto = { email: '' };

	it('ohne manage_users nur für Leser ohne Konto', () => {
		const rechte = schuelerRechte(leitung);
		expect(darfAuskunftUeber(rechte, ohneKonto)).toBe(true);
		expect(darfAuskunftUeber(rechte, kollegeMitKonto)).toBe(false);
	});

	it('mit manage_users auch für Leser mit Konto', () => {
		expect(darfAuskunftUeber(schuelerRechte(mitKontenrecht), kollegeMitKonto)).toBe(true);
	});

	// Ein gelöschtes Konto nennt die Auskunft auch; der Server lehnt dann ohne manage_users ab.
	it('zählt ein früheres Konto wie ein bestehendes', () => {
		const frueher = { email: '', fruehere_konten: 1 };
		expect(darfAuskunftUeber(schuelerRechte(leitung), frueher)).toBe(false);
		expect(darfAuskunftUeber(schuelerRechte(mitKontenrecht), frueher)).toBe(true);
	});

	it('ohne das Recht der Route nie', () => {
		const nurKonten = { rolle: 'mitarbeiter', permissions: ['manage_users'] };
		expect(darfAuskunftUeber(schuelerRechte(nurKonten), ohneKonto)).toBe(false);
	});

	// Die Auskunft war Teil von „Leserdatei: Sonderrechte“; das Recht dazu heißt jetzt „Leser
	// endgültig löschen“ und öffnet sie nicht mehr.
	it('das Recht zum endgültigen Löschen öffnet sie nicht', () => {
		const nurLoeschen = {
			rolle: 'mitarbeiter',
			permissions: ['view_students', 'manage_students_admin']
		};
		expect(darfAuskunftUeber(schuelerRechte(nurLoeschen), ohneKonto)).toBe(false);
	});
});

// Mit der Leserzeile eines Kollegen fällt sein Konto; einen Zugang löscht der Server deshalb nur
// mit manage_users (internal/api/leser_loeschen_zugang_pg_test.go). Die Gefahrenzone fragt dasselbe Recht.
describe('loeschenMitZugang', () => {
	const mitarbeiter = { rolle: 'mitarbeiter', permissions: ['view_students', 'delete_students'] };

	it('das Recht der Route allein genügt nicht', () => {
		const rechte = schuelerRechte(mitarbeiter);
		expect(rechte.loeschen).toBe(true);
		expect(rechte.loeschenMitZugang).toBe(false);
	});

	it('mit manage_users, und für den Administrator', () => {
		const mitKontenrecht = {
			...mitarbeiter,
			permissions: [...mitarbeiter.permissions, 'manage_users']
		};
		expect(schuelerRechte(mitKontenrecht).loeschenMitZugang).toBe(true);
		expect(schuelerRechte({ rolle: 'admin', permissions: [] }).loeschenMitZugang).toBe(true);
	});
});

// Das Markieren als ehemalig schließt das Konto, das Zurücksetzen öffnet es: Einen Zugang schaltet der
// Server nur mit manage_users um (internal/api/leser_ehemalig_pg_test.go).
describe('ehemaligMitZugang', () => {
	it('folgt manage_users, nicht edit_students', () => {
		const bearbeiter = { rolle: 'mitarbeiter', permissions: ['view_students', 'edit_students'] };
		expect(schuelerRechte(bearbeiter).ehemaligMitZugang).toBe(false);
		const mitKontenrecht = {
			...bearbeiter,
			permissions: [...bearbeiter.permissions, 'manage_users']
		};
		expect(schuelerRechte(mitKontenrecht).ehemaligMitZugang).toBe(true);
	});
});

// Forderungen erledigen (bezahlt, storniert) hat ein eigenes Recht, getrennt vom Bearbeiten der
// Stammdaten (POST /api/schadensfaelle/{id}/…, internal/api/routen_leser.go), der Bescheid wieder
// eines. Die Gebühren-Karte der Akte fragt beide; wer nur Adressen pflegt, sieht die Knöpfe nicht.
describe('forderungen', () => {
	it('folgt manage_claims, nicht edit_students', () => {
		const nurBearbeiten = { rolle: 'mitarbeiter', permissions: ['view_students', 'edit_students'] };
		expect(schuelerRechte(nurBearbeiten).bearbeiten).toBe(true);
		expect(schuelerRechte(nurBearbeiten).forderungen).toBe(false);
		const mitForderungen = {
			rolle: 'mitarbeiter',
			permissions: ['view_students', 'manage_claims']
		};
		expect(schuelerRechte(mitForderungen).forderungen).toBe(true);
		expect(schuelerRechte(mitForderungen).bescheidErstellen).toBe(false);
	});

	it('der Bescheid folgt issue_notices, nicht manage_claims', () => {
		const rechte = schuelerRechte({ rolle: 'mitarbeiter', permissions: ['issue_notices'] });
		expect([rechte.bescheidErstellen, rechte.forderungen]).toEqual([true, false]);
	});
});

// Sperren und Schaden melden haben je ein eigenes Recht, getrennt vom Bearbeiten der Stammdaten
// (PATCH …/lock, POST /api/damage/report): Wer eine Adresse korrigiert, hebt damit keine Sperre auf.
describe('sperren und schadenMelden', () => {
	it('folgen lock_students und report_damage, nicht edit_students', () => {
		const nurBearbeiten = { rolle: 'mitarbeiter', permissions: ['view_students', 'edit_students'] };
		expect(schuelerRechte(nurBearbeiten).sperren).toBe(false);
		expect(schuelerRechte(nurBearbeiten).schadenMelden).toBe(false);
		const mitBeiden = { rolle: 'mitarbeiter', permissions: ['lock_students', 'report_damage'] };
		expect(schuelerRechte(mitBeiden).sperren).toBe(true);
		expect(schuelerRechte(mitBeiden).schadenMelden).toBe(true);
		expect(schuelerRechte(mitBeiden).bearbeiten).toBe(false);
		expect(schuelerRechte(mitBeiden).hinweisUebergehen).toBe(false);
	});

	it('einen Hinweis übergehen folgt override_warnings, nicht lock_students', () => {
		const rechte = schuelerRechte({ rolle: 'helfer', permissions: ['override_warnings'] });
		expect([rechte.hinweisUebergehen, rechte.sperren]).toEqual([true, false]);
	});
});
