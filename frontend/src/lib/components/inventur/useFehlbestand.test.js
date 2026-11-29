import { describe, it, expect, vi, beforeEach } from 'vitest';
import { useFehlbestand } from './useFehlbestand.svelte.js';
import { loescheVerlustEndgueltig, meldeVerlustGefunden } from './inventurApi.js';
import { snackbars } from '../../stores/snackbars.svelte.js';

vi.mock('./inventurApi.js', () => ({
	ladeFehlbestand: vi.fn(),
	meldeVerlustGefunden: vi.fn(),
	loescheVerlustEndgueltig: vi.fn()
}));
vi.mock('../../stores/snackbars.svelte.js', () => ({ snackbars: { addToast: vi.fn() } }));

// Ein als Verlust gebuchtes Buch taucht beim Absuchen der Regale wieder auf. Der Fund beendet
// auch die Forderung, die das Buch abgerechnet hatte; die Meldung nennt den Betrag.
describe('Fehlbestand: als gefunden verbuchen', () => {
	beforeEach(() => vi.clearAllMocks());

	it('nennt den stornierten Betrag mit Komma und zwei Nachkommastellen', async () => {
		vi.mocked(meldeVerlustGefunden).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				data: { stornierte_forderungen: 1, stornierter_betrag: 1234.5 }
			})
		);

		await useFehlbestand().fehlbestandGefunden('ex-1');

		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Als gefunden verbucht, das Exemplar ist wieder verfügbar. Die Forderung über 1.234,50\u00a0€ wurde storniert.',
			'success'
		);
	});

	// Zwei Meldungen hintereinander: Die zweite ersetzt die erste, und vom Betrag erführe niemand.
	it('sagt Betrag und Hinweis in einer Meldung', async () => {
		vi.mocked(meldeVerlustGefunden).mockResolvedValue(
			/** @type {any} */ ({
				ok: true,
				data: {
					stornierte_forderungen: 1,
					stornierter_betrag: 5,
					hinweis: 'Der Bescheid 7 liegt schon bei der Aufsicht'
				}
			})
		);

		await useFehlbestand().fehlbestandGefunden('ex-1');

		expect(snackbars.addToast).toHaveBeenCalledOnce();
		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Als gefunden verbucht, das Exemplar ist wieder verfügbar. Die Forderung über 5,00\u00a0€ wurde storniert. Der Bescheid 7 liegt schon bei der Aufsicht.',
			'warning'
		);
	});

	it('nennt ohne stornierte Forderung keinen Betrag', async () => {
		vi.mocked(meldeVerlustGefunden).mockResolvedValue(
			/** @type {any} */ ({ ok: true, data: { stornierte_forderungen: 0 } })
		);

		await useFehlbestand().fehlbestandGefunden('ex-1');

		expect(snackbars.addToast).toHaveBeenCalledWith(
			'Als gefunden verbucht, das Exemplar ist wieder verfügbar',
			'success'
		);
	});
});

// Die Meldung sagt, was geschah, nicht, was verlangt wurde.
describe('Fehlbestand: endgültig löschen', () => {
	beforeEach(() => vi.clearAllMocks());

	it.each([
		[[], 'Nichts gelöscht', 'warning'],
		[['ex-1'], '1 endgültig gelöscht, 1 übersprungen', 'warning'],
		[['ex-1', 'ex-2'], '2 Exemplare endgültig gelöscht', 'success']
	])('%j von zwei Exemplaren', async (geloeschte_ids, text, art) => {
		vi.mocked(loescheVerlustEndgueltig).mockResolvedValue(
			/** @type {any} */ ({ ok: true, data: { geloeschte_ids } })
		);

		await useFehlbestand().fehlbestandEndgueltigLoeschen(['ex-1', 'ex-2']);

		expect(snackbars.addToast).toHaveBeenCalledWith(expect.stringContaining(text), art);
	});
});

// Ein gelöschter Lauf nimmt nur seinen eigenen Bericht mit; ein offener Bericht zu einem anderen
// Lauf bleibt stehen.
describe('Fehlbestand: ein Lauf wird gelöscht', () => {
	it('schließt nur den Bericht dieses Laufs', () => {
		const bericht = useFehlbestand();
		bericht.setzeFehlbestand([{ id: 'ex-1' }], 'Inventur 2026', 'lauf-a');

		bericht.schliesseBerichtVon('lauf-b');
		expect(bericht.fehlbestandBezeichnung).toBe('Inventur 2026');

		bericht.schliesseBerichtVon('lauf-a');
		expect(bericht.fehlbestandBezeichnung).toBe('');
	});
});
