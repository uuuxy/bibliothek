import { describe, it, expect, afterEach, beforeEach } from 'vitest';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import { uiStore } from '../../stores/uiStore.svelte.js';
import Hilfe from './Hilfe.svelte';

const ADMIN = { rolle: 'admin', permissions: ['*'] };

/** @param {string} davor @param {any} [benutzer] */
function oeffne(davor, benutzer = ADMIN) {
	authStore.currentUser = benutzer;
	uiStore.activeTab = davor;
	uiStore.activeTab = 'hilfe';
	return render(Hilfe);
}

const kapitel = () => screen.getByRole('navigation', { name: 'Kapitel der Hilfe' });
const ueberschrift = () => screen.getByRole('heading', { level: 2 }).textContent;
/** @param {string} text */
const suche = (text) =>
	fireEvent.input(screen.getByRole('searchbox', { name: 'In der Hilfe suchen' }), {
		target: { value: text }
	});

beforeEach(() => {
	uiStore.verlassenSperre = null;
});
afterEach(() => {
	cleanup();
	authStore.currentUser = null;
	uiStore.activeTab = 'kiosk';
});

describe('Seite „Hilfe“', () => {
	it('öffnet das Kapitel der Seite, von der man kommt', () => {
		oeffne('media_catalog');
		expect(ueberschrift()).toBe('Medienkatalog');
		expect(within(kapitel()).getByRole('button', { name: 'Medienkatalog' })).toHaveProperty(
			'ariaCurrent',
			'page'
		);
	});

	it('öffnet aus der Buchakte das Kapitel Medienkatalog', () => {
		oeffne('book_detail');
		expect(ueberschrift()).toBe('Medienkatalog');
	});

	it('beginnt jedes Kapitel oben und lässt das offene beim Rollen in Ruhe', async () => {
		const bereich = document.createElement('main');
		bereich.style.overflowY = 'auto';
		document.body.append(bereich);
		uiStore.activeTab = 'hilfe';
		authStore.currentUser = ADMIN;
		render(Hilfe, { target: bereich });

		bereich.scrollTop = 500;
		await fireEvent.scroll(bereich);
		expect(bereich.scrollTop).toBe(500);

		await fireEvent.click(within(kapitel()).getByRole('button', { name: 'Medienkatalog' }));
		expect(ueberschrift()).toBe('Medienkatalog');
		expect(bereich.scrollTop).toBe(0);
		bereich.remove();
	});

	it('beginnt auf einer Seite ohne Kapitel mit dem ersten', () => {
		oeffne('seite-ohne-kapitel');
		expect(ueberschrift()).toBe('Erste Schritte');
	});

	it('sagt beim Öffnen und im Kapitel Ausleihe zuerst, dass der Scanner auf Deutsch muss', () => {
		for (const [davor, titel] of [
			['seite-ohne-kapitel', 'Erste Schritte'],
			['kiosk', 'Ausleihe (Theke)']
		]) {
			oeffne(davor);
			expect(ueberschrift()).toBe(titel);
			const satz = screen.getByText('Achtung:').parentElement?.textContent;
			expect(satz).toContain('Achtung: Stell einen neuen Scanner zuerst auf deutsche Tastatur.');
			// Erst für jeden Scanner, dann Datalogic als Beispiel: Nicht jede Schule hat einen.
			expect(satz).toMatch(/frag den Hersteller\. Bei Datalogic zum Beispiel:/);
			expect(satz).toContain(
				'der Kurzanleitung von Datalogic (PDF, öffnet in neuem Tab) nacheinander'
			);
			const link = screen.getByRole('link', { name: /Kurzanleitung von Datalogic/ });
			expect(link.getAttribute('href')).toMatch(/^https:\/\/www\.datalogic\.com\/.+\.pdf#page=25$/);
			expect(link.getAttribute('target')).toBe('_blank');
			cleanup();
		}
	});

	it('zeigt einem Helfer nur seine Kapitel und nur seine Blätter', () => {
		oeffne('kiosk', { rolle: 'helfer', permissions: ['perform_actions', 'view_books'] });
		expect(
			within(kapitel())
				.getAllByRole('button')
				.map((b) => b.textContent?.trim())
		).toEqual([
			'Erste Schritte',
			'Suchen und finden',
			'Ausleihe (Theke)',
			'Medienkatalog',
			'Klassensätze',
			'Schülerkonto',
			'Ohne Anmeldung',
			'Was das Programm von selbst macht',
			'Was mache ich, wenn …',
			'Wörter erklärt'
		]);
		expect(screen.getByRole('button', { name: /^Ein Buch ausleihen/ })).toBeTruthy();
		expect(screen.queryByRole('button', { name: /^Verlängern/ })).toBeNull();
	});

	it('nennt über dem Bild mit Zahlen die Überschrift aus dem Blatt', async () => {
		oeffne('seite-ohne-kapitel');
		await fireEvent.click(within(kapitel()).getByRole('button', { name: 'Schülerkonto' }));
		await fireEvent.click(screen.getByRole('button', { name: /^Eigene Bücher ansehen/ }));
		expect(screen.getByRole('heading', { name: 'Das sieht ein Kind' })).toBeTruthy();
	});

	it('führt vom Blatt mit dem Pfeil zurück zum Kapitel', async () => {
		oeffne('kiosk');
		await fireEvent.click(screen.getByRole('button', { name: /^Verlängern/ }));
		expect(ueberschrift()).toBe('Verlängern');
		await fireEvent.click(screen.getByRole('button', { name: 'Kapitel Ausleihe (Theke)' }));
		expect(ueberschrift()).toBe('Ausleihe (Theke)');
	});

	it('nennt im Blatt das nötige Recht mit dem Namen aus „Benutzer & Rechte“', async () => {
		oeffne('kiosk');
		await fireEvent.click(screen.getByRole('button', { name: /^Verlust oder Schaden melden/ }));
		expect(screen.getByText(/„Schaden melden“/)).toBeTruthy();
	});

	it('überschreibt das Bild mit Zahlen nach dem, was darin steht: einstellen oder tun', async () => {
		oeffne('settings');
		await fireEvent.click(screen.getByRole('button', { name: /^Ausleihe & Fristen/ }));
		expect(screen.getByText('Was du hier einstellen kannst')).toBeTruthy();
		expect(screen.getByAltText('So sieht es im Programm aus')).toBeTruthy();
		cleanup();
		oeffne('mahnwesen');
		await fireEvent.click(screen.getByRole('button', { name: /^Wer ist überfällig/ }));
		expect(screen.getByText('Was du hier tun kannst')).toBeTruthy();
		expect(screen.getByAltText('So sieht es im Programm aus')).toBeTruthy();
	});

	it('findet ein Blatt über die Suche und öffnet es mit seinem Kapitel', async () => {
		oeffne('kiosk');
		await suche('ISBN');
		const treffer = within(screen.getByRole('list', { name: 'Treffer' })).getAllByRole('button');
		await fireEvent.click(treffer[0]);
		expect(ueberschrift()).toBe('Titel anlegen');
		expect(screen.getByRole('searchbox')).toHaveProperty('value', '');
	});

	it('sagt es, wenn die Suche nichts findet', async () => {
		oeffne('kiosk');
		await suche('Raumschiff');
		expect(screen.getByText('Nichts gefunden')).toBeTruthy();
	});

	it('geht die Strecke mit „Weiter“ durch und beginnt am Ende von vorn', async () => {
		oeffne('kiosk');
		await fireEvent.click(screen.getByRole('button', { name: /^Ein Buch ausleihen/ }));
		const strecke = within(screen.getByRole('region', { name: 'Zum Durchklicken' }));
		const zurueck = strecke.getByRole('button', { name: 'Voriger Schritt' });
		expect(zurueck).toHaveProperty('disabled', true);
		expect(strecke.getByText('Scanne den Ausweis. Die Akte öffnet sich.')).toBeTruthy();
		for (let n = 0; n < 10 && !strecke.queryByRole('button', { name: 'Von vorn' }); n++)
			await fireEvent.click(strecke.getByRole('button', { name: 'Weiter' }));
		expect(strecke.getByText('Fertig. Jetzt ist Jonas dran.')).toBeTruthy();
		await fireEvent.click(strecke.getByRole('button', { name: 'Von vorn' }));
		expect(strecke.getByText('Scanne den Ausweis. Die Akte öffnet sich.')).toBeTruthy();
	});
});
