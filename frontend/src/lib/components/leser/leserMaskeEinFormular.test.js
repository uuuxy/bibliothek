import { describe, it, expect } from 'vitest';
import { render, fireEvent, cleanup } from '@testing-library/svelte';
import LeserakteFelder from './LeserakteFelder.svelte';
import { LESER_ARTEN } from './leserArt.js';

// EINE Maske für jeden Leser.
//
// Der erste Bau blendete die Felder je nach Art ein und aus: Ein Kollege bekam vier
// Felder weniger und einen anderen Abschnittstitel. Absprache vom 16.09.2026, beim Blick
// darauf: „warum eine andere maske als bei schülern? das ist doch schon wieder viel zu
// kompliziert." Zwingend ist nur, was die Datenbank verbietet oder was fachlich falsch
// wäre — nicht, was mir vorsichtig erschien.
//
// Dieser Test prüft die FORM, nicht die Werte: dieselben Felder, an derselben Stelle, in
// derselben Reihenfolge. Verschlossen (disabled) darf etwas sein, verschwinden nicht; nur die
// zwei Felder des Zugangs fehlen beim Schüler, denn er bekommt keinen.
// Ein Render-Test ist hier richtig und kein Quelltext-Vergleich: Die Frage ist, was am
// Ende im Browser steht, und ein `{#if}` mehr fiele in einer Quelltext-Prüfung nicht auf.
describe('Leser-Maske hat für jeden dieselbe Form', () => {
	/** @param {string} art */
	const formular = (art) => ({
		vorname: 'Testkind',
		nachname: 'Beispiel',
		art,
		geburtsdatum: '',
		lusd_id: '',
		klasse: '',
		barcode_id: '',
		abgaenger_jahr: '',
		strasse: '',
		hausnummer: '',
		plz: '',
		ort: '',
		eltern_email: '',
		telefon: '',
		bemerkung: '',
		email: ''
	});

	/** Die ids der verschlossenen Felder, sortiert. @param {string} art @returns {string[]} */
	function verschlossen(art) {
		const screen = render(LeserakteFelder, { eingaben: formular(art) });
		return [...screen.container.querySelectorAll('input, textarea, [role="combobox"]')]
			.filter((e) => /** @type {HTMLInputElement} */ (e).disabled)
			.map((e) => e.id)
			.sort();
	}

	/** @param {string} art @returns {string[]} */
	function felderVon(art) {
		const screen = render(LeserakteFelder, { eingaben: formular(art) });
		// Seit dem 30.09.2026 ist die Klasse ein Auswahlfeld (Knopf mit role="combobox").
		return [...screen.container.querySelectorAll('input, textarea, [role="combobox"]')]
			.map((e) => e.id || e.getAttribute('value') || '')
			.filter(Boolean);
	}

	const ZUGANG = ['schul_email', 'ldap_kennung'];

	it('zeigt einem Kollegen dieselben Felder wie einem Schüler und dazu die zwei des Zugangs', () => {
		const schueler = felderVon('schueler');
		for (const art of LESER_ARTEN.filter((a) => a !== 'schueler')) {
			const felder = felderVon(art);
			expect(
				felder.filter((f) => !ZUGANG.includes(f)),
				`Felder bei art=${art}`
			).toEqual(schueler);
			expect(
				felder.filter((f) => ZUGANG.includes(f)),
				`Zugang bei art=${art}`
			).toEqual(ZUGANG);
		}
	});

	it('nennt die Abschnitte für jeden gleich', () => {
		for (const art of LESER_ARTEN) {
			const text = render(LeserakteFelder, { eingaben: formular(art) }).container.textContent ?? '';
			expect(text, `Abschnitte bei art=${art}`).toContain('Persönliche Daten');
			expect(text).toContain('Schuldaten');
			expect(text).toContain('Kontaktdaten');
		}
	});

	// Die Ausnahmen, und warum es genau diese sind:
	//   klasse/abgangsjahr — „eine klasse muss ja keinem lehrer/liv zugeordnet werden"
	//   lusd_id            — chk_leser_nur_schueler_werden_abgaenger verbietet sie
	//   eltern_email       — ein Kollege hat keine Eltern. Offen wäre dieses Feld die
	//                        Falle, in die seine SCHUL-Adresse wandert: Bis zum 16.09.2026
	//                        war es das einzige E-Mail-Feld der Maske, mit dem Platzhalter
	//                        „eltern@schule.de", auch in der Akte einer Lehrkraft.
	//   strasse/hausnummer/plz/ort — für das Kollegium führt das Programm keine Anschrift
	//                        (chk_leser_anschrift_nur_schueler).
	//   ldap_kennung       — öffnet ein Konto wie die Schul-Adresse und wird in der
	//                        Benutzerverwaltung geändert (ARCHITEKTUR A30); offen ist sie nur
	//                        bei „Leser anlegen“, mit Konto steht sie hier lesbar.
	// Verschlossen heisst hier disabled: sichtbar an derselben Stelle, aber nicht zu füllen.
	const VERSCHLOSSEN_IM_KOLLEGIUM = [
		'abgangsjahr',
		'eltern_email',
		'hausnummer',
		'klasse',
		'ldap_kennung',
		'lusd_id',
		'ort',
		'plz',
		'strasse'
	];
	it('verschliesst dem Kollegen Klasse, Abgangsjahr, LUSD-ID, Anschrift, Eltern-Adresse und LDAP-Kennung — mehr nicht', () => {
		expect(verschlossen('lehrkraft')).toEqual(VERSCHLOSSEN_IM_KOLLEGIUM);
	});

	// Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal" (30.09.2026): Ihnen ist
	// zusätzlich die Schul-Adresse verschlossen. Sekretariat und U-plus behalten sie wie eine
	// Lehrkraft.
	it('verschliesst Praktikum und Fachbereich auch die Schul-Adresse', () => {
		for (const art of ['praktikum', 'fachbereich']) {
			expect(verschlossen(art), `art=${art}`).toEqual(
				[...VERSCHLOSSEN_IM_KOLLEGIUM, 'schul_email'].sort()
			);
		}
		for (const art of ['sekretariat', 'uplus']) {
			expect(verschlossen(art), `art=${art}`).toEqual(verschlossen('lehrkraft'));
		}
	});

	// Die Gegenrichtung: Dem Schüler ist nichts verschlossen, und die zwei Felder des Zugangs,
	// Schul-Adresse und LDAP-Kennung, fehlen ganz. Sie sind keine Kontaktfelder, sondern das
	// Konto, und das bekommt ein Schüler nie: „Ein Schüler bekommt kein Konto und keine
	// E-Mail-Adresse" weist auch der Server ab (pruefeSchulEmail). Ein gesperrtes Feld dafür
	// erklärte in seiner Maske nichts.
	it('zeigt dem Schüler die Felder des Zugangs nicht und verschliesst ihm nichts', () => {
		expect(felderVon('schueler').filter((f) => ZUGANG.includes(f))).toEqual([]);
		expect(verschlossen('schueler')).toEqual([]);
	});

	// Die Art selbst: Die Grenze zum Schüler ist in BEIDE Richtungen zu, und zwar als
	// abgeschalteter Eintrag statt als fehlender. Wer die Liste öffnet, soll sehen, dass es
	// die anderen Arten gibt und dass sie hier nicht offen stehen. Seit dem 30.09.2026 eine
	// Auswahlliste mit sieben Einträgen statt drei Knöpfen.
	it('sperrt die Schüler-Wahl beim Kollegen und die Kollegen-Wahl beim Schüler', async () => {
		/** @param {string} art */
		async function eintraege(art) {
			// Die Liste hängt am Dokument, nicht am Container: vorher aufräumen, sonst fände die
			// Abfrage die Liste der ersten Maske ein zweites Mal.
			cleanup();
			const screen = render(LeserakteFelder, { eingaben: formular(art) });
			await fireEvent.click(screen.getByRole('combobox', { name: 'Art des Lesers' }));
			return [...screen.getByRole('listbox').querySelectorAll('[role="option"]')].map((o) => ({
				text: o.textContent?.trim(),
				zu: o.getAttribute('aria-disabled') === 'true'
			}));
		}

		const beimKollegen = await eintraege('lehrkraft');
		expect(beimKollegen, 'alle sieben Arten stehen da').toHaveLength(7);
		expect(beimKollegen.filter((e) => e.zu).map((e) => e.text)).toEqual(['Schüler']);

		const beimSchueler = await eintraege('schueler');
		expect(beimSchueler).toHaveLength(7);
		expect(beimSchueler.filter((e) => !e.zu).map((e) => e.text)).toEqual(['Schüler']);
	});
});
