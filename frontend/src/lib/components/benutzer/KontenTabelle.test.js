import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent, within } from '@testing-library/svelte';
import KontenTabelle from './KontenTabelle.svelte';
import { authStore } from '../../stores/authStore.svelte.js';

const konto = (/** @type {Record<string, any>} */ felder = {}) => ({
	id: 'u1',
	vorname: 'Kora',
	nachname: 'Muster',
	email: 'kora@test.local',
	barcode_id: 'A-11266',
	rolle: 'kollegium',
	aktiv: true,
	zugang_beantragt_am: null,
	...felder
});

/** @param {any[]} konten @param {Record<string, any>} [rest] */
const tabelle = (konten, rest = {}) =>
	render(KontenTabelle, {
		laedt: false,
		konten,
		oeffneKonto: vi.fn(),
		frageLoeschen: vi.fn(),
		...rest
	});

/** Die Zellen der Zeile, in der `name` steht. */
const zellen = (/** @type {ReturnType<typeof tabelle>} */ screen, /** @type {string} */ name) =>
	within(/** @type {HTMLElement} */ (screen.getByText(name).closest('tr')))
		.getAllByRole('cell')
		.map((z) => z.textContent?.trim());

describe('KontenTabelle', () => {
	it('nennt je Konto Name, E-Mail, Anmeldung, Ausweisnummer, Rolle und Zustand', () => {
		const screen = tabelle([
			konto({ anmeldeverfahren: 'imap', ldap_kennung: '' }),
			konto({
				id: 'u2',
				vorname: 'Ole',
				nachname: 'Ohne',
				barcode_id: '',
				aktiv: false,
				anmeldeverfahren: 'ldap',
				ldap_kennung: 'OOH'
			}),
			konto({
				id: 'u3',
				vorname: 'Anna',
				nachname: 'Antrag',
				aktiv: false,
				zugang_beantragt_am: '2026-08-26T10:00:00Z'
			})
		]);

		expect(zellen(screen, 'Kora Muster').slice(0, 6)).toEqual([
			'Kora Muster',
			'kora@test.local',
			'IMAP',
			'A-11266',
			'Kollegium',
			'Aktiv'
		]);
		expect(zellen(screen, 'Ole Ohne').slice(2, 6)).toEqual([
			'LDAP',
			'Keine',
			'Kollegium',
			'Inaktiv'
		]);
		// Ein Konto aus einem Stand ohne Verfahren ist IMAP, die Vorgabe der Datenbank.
		expect(zellen(screen, 'Anna Antrag').slice(2, 6)).toEqual([
			'IMAP',
			'A-11266',
			'Kollegium',
			'Zugang beantragt'
		]);
	});

	// Grün und Gelb heißen im Programm „in Ordnung" und „Achtung". Die Rolle steht deshalb in
	// einem Abzeichen für alle, mit dem Wort aus dem Bearbeiten-Dialog statt dem Schlüssel.
	it('zeigt jede Rolle mit ihrem Namen im selben Abzeichen', () => {
		const rollen = ['kollegium', 'helfer', 'mitarbeiter', 'leitung', 'admin', 'unbekannt'];
		const screen = tabelle(
			rollen.map((rolle, i) => konto({ id: `u${i}`, vorname: 'Konto', nachname: rolle, rolle }))
		);
		const abzeichen = rollen.map((rolle) => {
			const zeile = /** @type {HTMLElement} */ (screen.getByText(`Konto ${rolle}`).closest('tr'));
			return /** @type {HTMLElement} */ (zeile.querySelector('[data-chip]'));
		});

		expect(abzeichen.map((a) => a.textContent?.trim())).toEqual([
			'Kollegium',
			'Helfer',
			'Mitarbeiter',
			'Leitung',
			'Administrator',
			'unbekannt'
		]);
		expect(new Set(abzeichen.map((a) => a.className)).size, 'eine Form für alle Rollen').toBe(1);
	});

	it('reicht das Konto der Zeile an Bearbeiten und Löschen', async () => {
		const oeffneKonto = vi.fn();
		const frageLoeschen = vi.fn();
		const eins = konto();
		const screen = tabelle([eins], { oeffneKonto, frageLoeschen });

		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster bearbeiten' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Kora Muster löschen' }));

		expect(oeffneKonto).toHaveBeenCalledWith(eins);
		expect(frageLoeschen).toHaveBeenCalledWith(eins);
	});

	// Dieselbe Regel wie an der Theke (utils/suchnorm.js): ohne Akzente, ohne Bindestrich.
	it.each([
		['ozturk', 'Öztürk'],
		['alkahil', 'Al-Kahil'],
		['kahil mehmet', 'Al-Kahil']
	])('findet zu „%s“ %s', (suchtext, gesucht) => {
		const screen = tabelle(
			[
				konto({ id: 'u1', vorname: 'Mehmet', nachname: 'Öztürk', email: 'm@test.local' }),
				konto({ id: 'u2', vorname: 'Mehmet', nachname: 'Al-Kahil', email: 'a@test.local' })
			],
			{ suchtext }
		);
		const namen = screen.getAllByRole('row').map((z) => z.textContent ?? '');
		expect(namen.filter((n) => n.includes('Mehmet'))).toHaveLength(1);
		expect(namen.some((n) => n.includes(gesucht))).toBe(true);
	});

	// Gesucht wird die Rolle, wie die Tabelle sie nennt: „Administrator“ und nicht nur „admin“.
	it('findet die Rolle unter ihrem angezeigten Namen', () => {
		const screen = tabelle(
			[
				konto({
					id: 'u1',
					vorname: 'Ada',
					nachname: 'Admin',
					email: 'ada@test.local',
					rolle: 'admin'
				}),
				konto({ id: 'u2', vorname: 'Kora', nachname: 'Muster', email: 'k@test.local' })
			],
			{ suchtext: 'Administrator' }
		);
		const namen = screen.getAllByRole('row').map((z) => z.textContent ?? '');
		expect(namen.some((n) => n.includes('Ada Admin'))).toBe(true);
		expect(namen.some((n) => n.includes('Kora Muster'))).toBe(false);
	});

	describe('Ordnung nach einem Spaltenkopf', () => {
		// In der Reihenfolge des Servers: nach dem Nachnamen. Öztürk steht im Deutschen vor Zander.
		const liste = [
			konto({ id: 'u1', vorname: 'Zoe', nachname: 'Adam', rolle: 'mitarbeiter', aktiv: false }),
			konto({ id: 'u2', vorname: 'Ben', nachname: 'Öztürk', anmeldeverfahren: 'ldap' }),
			konto({
				id: 'u3',
				vorname: 'Ida',
				nachname: 'Vogt',
				aktiv: false,
				zugang_beantragt_am: '2026-08-26T10:00:00Z'
			}),
			konto({ id: 'u4', vorname: 'Ada', nachname: 'Zander', rolle: 'admin' }),
			konto({ id: 'u5', vorname: 'Ole', nachname: 'Zander', anmeldeverfahren: 'ldap' })
		];
		const namen = (/** @type {ReturnType<typeof tabelle>} */ screen) =>
			screen
				.getAllByRole('row')
				.slice(1)
				.map((z) => z.querySelector('td')?.textContent?.trim());
		const kopf = (/** @type {ReturnType<typeof tabelle>} */ screen, /** @type {RegExp} */ name) =>
			screen.getByRole('button', { name });

		it('zeigt am Kopf „Name“, dass die Liste nach dem Nachnamen steht, und dreht sie mit einem Klick', async () => {
			const screen = tabelle(liste);
			const spalte = /** @type {HTMLElement} */ (kopf(screen, /^Nach Name /).closest('th'));
			expect(spalte.getAttribute('aria-sort')).toBe('ascending');
			expect(namen(screen)).toEqual([
				'Zoe Adam',
				'Ben Öztürk',
				'Ida Vogt',
				'Ada Zander',
				'Ole Zander'
			]);

			await fireEvent.click(kopf(screen, /^Nach Name /));
			expect(spalte.getAttribute('aria-sort')).toBe('descending');
			expect(namen(screen)).toEqual([
				'Ole Zander',
				'Ada Zander',
				'Ida Vogt',
				'Ben Öztürk',
				'Zoe Adam'
			]);
		});

		// Geordnet wird nach dem Wort in der Spalte. Wer dasselbe Wort trägt, steht auch nach dem
		// Umdrehen in der Reihenfolge des Nachnamens, wie in der Leserdatei.
		it.each([
			[
				'Anmeldung',
				['Zoe Adam', 'Ida Vogt', 'Ada Zander', 'Ben Öztürk', 'Ole Zander'],
				['Ben Öztürk', 'Ole Zander', 'Zoe Adam', 'Ida Vogt', 'Ada Zander']
			],
			[
				'Rolle',
				['Ada Zander', 'Ben Öztürk', 'Ida Vogt', 'Ole Zander', 'Zoe Adam'],
				['Zoe Adam', 'Ben Öztürk', 'Ida Vogt', 'Ole Zander', 'Ada Zander']
			],
			[
				'Status',
				['Ben Öztürk', 'Ada Zander', 'Ole Zander', 'Zoe Adam', 'Ida Vogt'],
				['Ida Vogt', 'Zoe Adam', 'Ben Öztürk', 'Ada Zander', 'Ole Zander']
			]
		])('ordnet nach „%s“, beim zweiten Klick umgekehrt', async (spalte, auf, ab) => {
			const screen = tabelle(liste);
			const knopf = new RegExp(`^Nach ${spalte} `);
			await fireEvent.click(kopf(screen, knopf));
			expect(namen(screen)).toEqual(auf);
			await fireEvent.click(kopf(screen, knopf));
			expect(namen(screen)).toEqual(ab);
		});

		it('behält die Ordnung, wenn die Liste neu geladen oder durchsucht wird', async () => {
			const screen = tabelle(liste);
			await fireEvent.click(kopf(screen, /^Nach Status /));
			await screen.rerender({ konten: liste.slice(1), suchtext: 'zander' });
			expect(namen(screen)).toEqual(['Ada Zander', 'Ole Zander']);
			await screen.rerender({ suchtext: '' });
			expect(namen(screen)).toEqual(['Ben Öztürk', 'Ada Zander', 'Ole Zander', 'Ida Vogt']);
		});
	});

	describe('fällt ein Konto weg', () => {
		const eins = konto();
		const zwei = konto({ id: 'u2', vorname: 'Ole', nachname: 'Ohne' });

		it('bleibt jede andere Zeile die Zeile ihres Kontos', async () => {
			const screen = tabelle([eins, zwei]);
			const ole = screen.getByRole('button', { name: 'Ole Ohne bearbeiten' });
			await screen.rerender({ konten: [zwei] });
			expect(screen.getByRole('button', { name: 'Ole Ohne bearbeiten' })).toBe(ole);
		});

		// Nicht auf die nächste Zeile: Dort stünde er auf „Löschen“ eines anderen Kontos.
		it('rückt der Fokus einer gelöschten Zeile auf den Anfang des Inhalts', async () => {
			const anfang = document.createElement('main');
			anfang.id = 'hauptinhalt';
			anfang.tabIndex = -1;
			document.body.append(anfang);
			try {
				const screen = tabelle([eins, zwei]);
				screen.getByRole('button', { name: 'Kora Muster löschen' }).focus();
				await screen.rerender({ konten: [zwei] });
				expect(document.activeElement).toBe(anfang);
			} finally {
				anfang.remove();
			}
		});
	});

	it('sagt ohne Sinnbild, dass niemand gefunden wurde', () => {
		const screen = tabelle([]);
		expect(screen.container.textContent?.trim()).toBe('Keine Benutzer gefunden');
	});

	// Das eigene Konto löscht niemand: Der Server lehnt es ab, der Knopf ist deshalb schon in der
	// Liste abgeschaltet und sagt, warum.
	it('schaltet das Löschen des eigenen Kontos ab', () => {
		authStore.currentUser = { user_id: 'u1' };
		try {
			const screen = tabelle([konto(), konto({ id: 'u2', vorname: 'Ole', nachname: 'Ohne' })]);
			const eigen = screen.getByRole('button', { name: 'Kora Muster löschen' });
			const fremd = screen.getByRole('button', { name: 'Ole Ohne löschen' });
			expect(eigen.hasAttribute('disabled')).toBe(true);
			expect(eigen.getAttribute('data-tip')).toBe('Das eigene Konto lässt sich nicht löschen');
			expect(fremd.hasAttribute('disabled')).toBe(false);
		} finally {
			authStore.currentUser = null;
		}
	});

	// Das Konto eines Administrators bearbeitet nur ein Administrator (admin_schutz.go): Wer
	// manage_users ohne die Rolle hat, sieht beide Knöpfe abgeschaltet, mit dem Satz des Servers.
	it('schaltet die Knöpfe eines Administrators für Nicht-Administratoren ab', () => {
		const ada = konto({ id: 'u9', vorname: 'Ada', nachname: 'Admin', rolle: 'admin' });
		const satz = 'Das Konto eines Administrators bearbeitet nur ein Administrator';
		for (const [rolle, gesperrt] of /** @type {const} */ ([
			['leitung', true],
			['admin', false]
		])) {
			authStore.currentUser = { user_id: 'u1', rolle };
			try {
				const screen = tabelle([konto(), ada]);
				for (const name of ['Ada Admin bearbeiten', 'Ada Admin löschen']) {
					const knopf = screen.getByRole('button', { name });
					expect(knopf.hasAttribute('disabled'), `${rolle}: ${name}`).toBe(gesperrt);
					expect(knopf.getAttribute('data-tip') === satz, `${rolle}: ${name}`).toBe(gesperrt);
				}
				expect(
					screen.getByRole('button', { name: 'Kora Muster bearbeiten' }).hasAttribute('disabled')
				).toBe(false);
				screen.unmount();
			} finally {
				authStore.currentUser = null;
			}
		}
	});
});
