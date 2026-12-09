import { describe, it, expect } from 'vitest';
import { klassenTreffer } from './klassenSuche.js';

describe('klassenTreffer', () => {
	const gruppen = [{ className: 'Klasse 5f1' }, { className: '5f2' }, { className: '09z1' }];

	it('filtert Vorschläge und Klassen nach einem Teil des Namens, ohne Groß und Klein', () => {
		const t = klassenTreffer(gruppen, ' 5F ');
		expect(t.namen).toEqual(['5f1', '5f2']);
		expect(t.gruppen.map((g) => g.className)).toEqual(['Klasse 5f1', '5f2']);
	});

	it('nennt jeden Namen einmal, auch wenn er doppelt kommt', () => {
		const t = klassenTreffer([...gruppen, { className: '09z1' }], '');
		expect(t.namen).toEqual(['5f1', '5f2', '09z1']);
		expect(t.gruppen).toHaveLength(4);
	});
});
