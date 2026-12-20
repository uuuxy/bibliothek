import { describe, it, expect, vi } from 'vitest';
import { render, fireEvent } from '@testing-library/svelte';
import BuchKarte from './BuchKarte.svelte';

// Zwei Kommentare widersprachen sich: BuchKarte.svelte sagte, der Stift
// öffne trotz stopPropagation auch die Akte, weil der Flächen-Handler „als direkter
// Listener vor Sveltes Delegation feuert"; e2e/cover-aendern.spec.js sagte, der Stift
// öffne die Titel-Verwaltung, nicht die Akte. Gemessen am gebauten Bauteil: Welche der
// beiden Rückrufe feuern bei einem Klick auf den Stift?
const buch = {
	id: 'b-1',
	isbn: '9783123456789',
	title: 'Mathematik Neue Wege 9',
	author: 'Lergenmüller',
	subject: 'Mathematik',
	coverUrl: '',
	gesamt: 28,
	verfuegbar: 27
};

describe('BuchKarte — wohin die Klicks gehen', () => {
	it('der Stift öffnet NUR die Bearbeitung, nicht auch die Akte', async () => {
		const akte = vi.fn();
		const bearbeiten = vi.fn();
		const { getByRole } = render(BuchKarte, {
			titel: buch,
			onclick: akte,
			onEditClick: bearbeiten
		});

		await fireEvent.click(getByRole('button', { name: 'Buch schnell bearbeiten' }));

		expect(bearbeiten).toHaveBeenCalledTimes(1);
		expect(akte).not.toHaveBeenCalled();
	});

	it('der Titel öffnet die Akte über die Fläche — genau einmal', async () => {
		const akte = vi.fn();
		const { getByRole } = render(BuchKarte, { titel: buch, onclick: akte });

		await fireEvent.click(getByRole('button', { name: buch.title }));

		expect(akte).toHaveBeenCalledTimes(1);
	});

	// WCAG 2.5.3: Ohne Bild zeigt der Platzhalter Fach und Titel. Im Knopf, der nur den Titel als
	// Namen trägt, wäre der sichtbare Text mehr als der Name (axe: label-content-name-mismatch).
	it('ohne Bild liegt der Text des Platzhalters unter dem Knopf, nicht in ihm', () => {
		const { getByRole, getByText } = render(BuchKarte, { titel: { ...buch, isbn: '' } });

		expect(getByText('Mathematik', { selector: '[data-platzhalter] p' })).toBeTruthy();
		expect(getByRole('button', { name: buch.title }).textContent?.trim()).toBe(buch.title);
	});
});

// Stehen Exemplare unter einer eigenen Signatur, führt die des Titels allein nur zu einem Teil von
// ihnen. Der Chip kürzt, die Sprechblase nennt alle.
describe('BuchKarte — Signaturen', () => {
	const chip = (/** @type {any} */ felder) =>
		render(BuchKarte, { titel: { ...buch, ...felder } }).container.querySelector(
			'[data-tip^="Signatur"]'
		);

	it('nennt alle Signaturen der Exemplare, die häufigste zuerst', () => {
		const eine = chip({ signatur: 'Pa / Fri' });
		expect(eine?.textContent?.trim()).toBe('Pa / Fri');
		expect(eine?.getAttribute('data-tip')).toBe('Signatur Pa / Fri');

		const zwei = chip({
			signatur: 'Pa / Fri',
			signaturen: [{ signatur: 'KS 11 / Fri', gesamt: 5 }]
		});
		expect(zwei?.textContent?.trim()).toBe('Pa / Fri · KS 11 / Fri');
		expect(zwei?.getAttribute('data-tip')).toBe('Signaturen Pa / Fri · KS 11 / Fri');
	});

	it('nimmt bei mehreren Auflagen die Signaturen des ganzen Buchs', () => {
		const zahlen = { gesamt: 46, verfuegbar: 41, imZulauf: 0, auflagen: [] };
		const summe = chip({
			signatur: 'LMF Ma 7 / Lam',
			buch: { ...zahlen, signaturen: ['KS 3 / Lam', 'LMF Ma 7 / Lam'] }
		});
		expect(summe?.textContent?.trim()).toBe('KS 3 / Lam · LMF Ma 7 / Lam');
	});
});

// Ankreuzen für die Bücherliste. M3, Selection: ein Kästchen beim Zeigen, nach dem ersten an allen;
// läuft die Auswahl, kreuzt ein Klick auf das Cover an. Ein Klick aufs Kästchen öffnet nie die Akte.
describe('BuchKarte — ankreuzen', () => {
	const dazu = (/** @type {any} */ felder = {}) => {
		const akte = vi.fn();
		const waehlen = vi.fn();
		const bild = render(BuchKarte, { titel: buch, onclick: akte, onwaehlen: waehlen, ...felder });
		return { akte, waehlen, ...bild };
	};

	it('das Kästchen wählt aus, ohne die Akte zu öffnen', async () => {
		const { akte, waehlen, getByRole } = dazu();
		await fireEvent.click(getByRole('checkbox', { name: `${buch.title} auswählen` }));
		expect(waehlen).toHaveBeenCalledTimes(1);
		expect(akte).not.toHaveBeenCalled();
	});

	it('läuft die Auswahl, ist das Cover das Etikett des Kästchens', async () => {
		const { akte, waehlen, container } = dazu({ auswahlLaeuft: true });
		const etikett = /** @type {Element} */ (container.querySelector('label'));
		expect(etikett.className).toContain('size-full');
		await fireEvent.click(etikett);
		expect(waehlen).toHaveBeenCalledTimes(1);
		expect(akte).not.toHaveBeenCalled();
	});

	it('unsichtbar nimmt das Kästchen keinen Finger an und deckt das Cover nicht', () => {
		const ruhend = dazu().container.querySelector('label');
		expect(ruhend?.className).toMatch(/\bpointer-events-none\b.*\bopacity-0\b/);
		expect(ruhend?.className).not.toContain('size-full');
	});

	it('gewählt ist das Kästchen angekreuzt, und das Cover trägt Ring und Tönung', () => {
		const { getByRole, container } = dazu({ gewaehlt: true, auswahlLaeuft: true });
		const kaestchen = /** @type {HTMLInputElement} */ (getByRole('checkbox'));
		expect(kaestchen.checked).toBe(true);
		expect(container.querySelector('.ring-primary')).not.toBeNull();
	});

	it('ohne onwaehlen gibt es weder Kästchen noch Platz dafür', () => {
		const { container, queryByRole } = render(BuchKarte, { titel: buch });
		expect(queryByRole('checkbox')).toBeNull();
		expect(container.querySelector('[data-waehlbar]')).toBeNull();
		expect(container.querySelector('.ring-primary')).toBeNull();
	});
});

// Ein Buch in mehreren Auflagen: Die Kachel zählt die Summe
// (book.buch, aus buecherJeBuch) und sagt darunter, woraus sie besteht.
describe('BuchKarte — ein Buch in mehreren Auflagen', () => {
	it('zeigt die Summe und die Aufschlüsselung', () => {
		const { getByText } = render(BuchKarte, {
			titel: {
				...buch,
				auflage: '3. Aufl.',
				buch: {
					gesamt: 46,
					verfuegbar: 41,
					imZulauf: 0,
					signaturen: [],
					auflagen: [
						{ id: 'neu', auflage: '4. Aufl.', erscheinungsjahr: 2023, gesamt_bestand: 4 },
						{ id: 'b-1', auflage: '3. Aufl.', erscheinungsjahr: 2019, gesamt_bestand: 42 }
					]
				}
			}
		});
		expect(getByText('41 von 46 verfügbar')).toBeTruthy();
		expect(
			getByText(
				'Bestand aus 2 Auflagen: 4 Exemplare der 4. Aufl. · 2023, 42 Exemplare der 3. Aufl. · 2019'
			)
		).toBeTruthy();
	});

	it('ohne weitere Auflagen bleibt es bei den eigenen Zahlen', () => {
		const { getByText, queryByText } = render(BuchKarte, { titel: buch });
		expect(getByText('27 von 28 verfügbar')).toBeTruthy();
		expect(queryByText(/Bestand aus/)).toBeNull();
	});
});

// Unter dem Cover steht nur die Fußzeile in fester Höhe. Die ISBN steht in der Einblendung auf
// dem Cover; kopiert wird sie in der Akte (BuchakteKopf), die Kachel hat dafür keinen Knopf.
describe('BuchKarte — ISBN, Prüfdatum und Bestand', () => {
	it('die ISBN steht in der Einblendung, in Festbreite; unter dem Cover nur die Fußzeile', () => {
		const { container, queryByRole } = render(BuchKarte, { titel: buch });
		const nummer = container.querySelector('[data-einblendung] [data-nummer]');
		expect(nummer?.textContent?.replace(/\s+/g, ' ').trim()).toBe('ISBN 9783123456789');
		expect(nummer?.querySelector('.font-mono')?.textContent).toBe('9783123456789');
		expect(queryByRole('button', { name: /kopieren/i })).toBeNull();
		expect(container.querySelector('[data-kachel]')?.children).toHaveLength(2);
	});

	it('bei CD und DVD heißt die Nummer EAN', () => {
		const { container } = render(BuchKarte, { titel: { ...buch, medientyp: 'CD' } });
		expect(container.querySelector('[data-nummer]')?.textContent).toContain('EAN');
	});

	it('ohne ISBN steht keine Nummer und kein „Keine ISBN"', () => {
		const { container, queryByText } = render(BuchKarte, { titel: { ...buch, isbn: '' } });
		expect(container.querySelector('[data-nummer]')).toBeNull();
		expect(queryByText(/Keine ISBN/)).toBeNull();
	});

	it('das Prüfdatum steht mit Häkchen; ohne Datum steht dort nichts', () => {
		const mit = render(BuchKarte, { titel: { ...buch, lastCounted: '2026-03-26' } });
		expect(mit.getByText('26.03.2026')).toBeTruthy();
		mit.unmount();

		const ohne = render(BuchKarte, { titel: buch });
		expect(ohne.queryByText(/geprüft/i)).toBeNull();
	});

	it('der Bestand steht kurz im Chip und als Satz für Hilfstechnik', () => {
		const { getByText } = render(BuchKarte, { titel: buch });
		expect(getByText('27 von 28')).toBeTruthy();
		expect(getByText('27 von 28 verfügbar')).toBeTruthy();
	});
});
