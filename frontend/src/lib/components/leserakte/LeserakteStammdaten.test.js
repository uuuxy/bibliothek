import { describe, it, expect, afterEach } from 'vitest';
import { render } from '@testing-library/svelte';
import { authStore } from '../../stores/authStore.svelte.js';
import LeserakteStammdaten from './LeserakteStammdaten.svelte';

// Der Hinweis zum Konto eines Kollegen zeigt auf „Benutzer & Rechte“. Wer den Menüpunkt nicht hat,
// liest dazu das Recht, das ihn öffnet, statt einen Punkt zu suchen, den sein Menü nicht zeigt.
const vorher = authStore.currentUser;
afterEach(() => {
	authStore.currentUser = vorher;
});

describe('Leserakte, Stammdaten: der Hinweis zum Konto', () => {
	it.each([
		[['view_students'], true],
		[['view_students', 'manage_users'], false]
	])('mit %j nennt er das Recht: %s', (permissions, nenntRecht) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions });
		const { container } = render(LeserakteStammdaten, { leser: { id: 'k1', art: 'kollegium' } });
		const text = (container.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('stehen nicht hier, sondern in Benutzer & Rechte.');
		expect(
			text.includes('gepflegt. Die Pflege dort braucht das Recht „Benutzer & Rechte verwalten“.')
		).toBe(nenntRecht);
	});
});

// Jedes Feld der Anschrift ist freiwillig; PLZ und Ort ohne Straße sind trotzdem eine Anschrift.
describe('Leserakte, Stammdaten: die Postanschrift', () => {
	const anschrift = (/** @type {any} */ felder) => {
		authStore.currentUser = /** @type {any} */ ({ rolle: 'mitarbeiter', permissions: [] });
		const { container } = render(LeserakteStammdaten, {
			leser: { id: 's1', art: 'schueler', ...felder }
		});
		return (container.textContent ?? '').replace(/\s+/g, ' ');
	};

	it('zeigt PLZ und Ort auch ohne Straße', () => {
		const text = anschrift({ strasse: '', hausnummer: '', plz: '12345', ort: 'Musterstadt' });
		expect(text).toContain('12345 Musterstadt');
		expect(text).not.toContain('Keine Adresse hinterlegt');
	});

	it('sagt „Keine Adresse hinterlegt“, wenn kein Feld gefüllt ist', () => {
		expect(anschrift({ strasse: '', plz: null, ort: null })).toContain('Keine Adresse hinterlegt');
	});
});
