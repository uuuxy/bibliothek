import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, fireEvent, cleanup } from '@testing-library/svelte';
import PassbildZuschnitt from './PassbildZuschnitt.svelte';

// Ein angehaltenes Bild einer Kamera mit 1920 × 1080. Der Rahmen beginnt am hellen Ausschnitt des
// Suchers: 864 × 1080 in der Mitte (passbildAusschnitt.js). Ein Pfeil bewegt um 1920 / 50 = 38,4.
const BILD = { url: 'data:image/jpeg;base64,QQ==', breite: 1920, hoehe: 1080 };

afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

function oeffne(speichert = false) {
	const onSpeichern = vi.fn();
	const onNeu = vi.fn();
	const screen = render(PassbildZuschnitt, { bild: BILD, speichert, onSpeichern, onNeu });
	const rahmen = screen.getByRole('button', { name: 'Ausschnitt verschieben' });
	const speichern = () => fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
	return { screen, rahmen, onSpeichern, onNeu, speichern };
}

describe('PassbildZuschnitt', () => {
	// Der Handscanner tippt blind und endet mit Enter; auf dem Rahmen löst das nichts aus.
	it('beginnt am hellen Ausschnitt des Suchers, mit dem Fokus auf dem Rahmen', async () => {
		const { rahmen, onSpeichern, speichern } = oeffne();
		expect([rahmen.style.left, rahmen.style.width, rahmen.style.height]).toEqual([
			'27.5%',
			'45%',
			'100%'
		]);
		expect(document.activeElement).toBe(rahmen);
		await fireEvent.keyDown(rahmen, { key: 'Enter' });
		expect(onSpeichern).not.toHaveBeenCalled();

		await speichern();
		expect(onSpeichern).toHaveBeenCalledWith({ x: 528, y: 0, breite: 864, hoehe: 1080 });
	});

	// Google-Hilfe: „Use the arrow keys to change the position of the crop square.“
	it('verschiebt den Rahmen mit den Pfeiltasten und hält am Bildrand an', async () => {
		const { rahmen, onSpeichern, speichern } = oeffne();
		await fireEvent.keyDown(rahmen, { key: 'ArrowLeft' });
		await speichern();
		expect(onSpeichern).toHaveBeenLastCalledWith({ x: 490, y: 0, breite: 864, hoehe: 1080 });

		for (let i = 0; i < 40; i++) await fireEvent.keyDown(rahmen, { key: 'ArrowRight' });
		await speichern();
		expect(onSpeichern).toHaveBeenLastCalledWith({ x: 1056, y: 0, breite: 864, hoehe: 1080 });
	});

	// Google-Hilfe: „Navigate to select the corner of your photo. Use the arrow keys to crop the photo.“
	it('zieht eine Ecke mit den Pfeiltasten, die gegenüberliegende bleibt stehen', async () => {
		const { screen, onSpeichern, speichern } = oeffne();
		const ecke = screen.getByRole('button', { name: 'Ecke unten rechts ziehen' });
		await fireEvent.keyDown(ecke, { key: 'ArrowUp' });
		await fireEvent.keyDown(ecke, { key: 'ArrowLeft' });
		await speichern();
		expect(onSpeichern).toHaveBeenLastCalledWith({ x: 528, y: 0, breite: 830, hoehe: 1038 });
	});

	it('folgt dem Zeiger am Rahmen und an einer Ecke', async () => {
		// Die Anzeige ist 480 Punkte breit: Ein Punkt auf dem Bildschirm sind vier Bildpunkte.
		vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(
			/** @type {DOMRect} */ ({ width: 480, height: 270 })
		);
		const { screen, rahmen, onSpeichern, speichern } = oeffne();
		await fireEvent.pointerDown(rahmen, { button: 0, clientX: 100, clientY: 100 });
		await fireEvent.pointerMove(rahmen, { clientX: 90, clientY: 100 });
		await fireEvent.pointerUp(rahmen);
		await speichern();
		expect(onSpeichern).toHaveBeenLastCalledWith({ x: 488, y: 0, breite: 864, hoehe: 1080 });

		// Entlang der Diagonale liegt die Ecke danach unter dem Zeiger; losgelassen folgt sie nicht mehr.
		const ecke = screen.getByRole('button', { name: 'Ecke oben links ziehen' });
		await fireEvent.pointerDown(ecke, { button: 0, clientX: 0, clientY: 0 });
		await fireEvent.pointerMove(ecke, { clientX: 20, clientY: 25 });
		await fireEvent.pointerUp(ecke);
		await fireEvent.pointerMove(ecke, { clientX: 200, clientY: 250 });
		await speichern();
		expect(onSpeichern).toHaveBeenLastCalledWith({ x: 568, y: 100, breite: 784, hoehe: 980 });
	});

	it('„Neu aufnehmen“ geht an den Aufrufer und speichert nichts', async () => {
		const { screen, onNeu, onSpeichern } = oeffne();
		await fireEvent.click(screen.getByRole('button', { name: 'Neu aufnehmen' }));
		expect(onNeu).toHaveBeenCalledTimes(1);
		expect(onSpeichern).not.toHaveBeenCalled();
	});

	it('sperrt beim Speichern beide Knöpfe', () => {
		const { screen } = oeffne(true);
		const knoepfe = [/Wird gespeichert/, 'Neu aufnehmen'].map(
			(name) => /** @type {HTMLButtonElement} */ (screen.getByRole('button', { name }))
		);
		expect(knoepfe.map((k) => k.disabled)).toEqual([true, true]);
	});

	// Über einem Kamerabild zeichnet Google helle Linien auf dunklem Schleier (ML Kit Material
	// Showcase). Im dunklen Schema ist on-surface fast weiß, in beiden Designs gleich. Rahmen und
	// Ecken selbst bleiben im Schema der Seite: Ihr Fokusring reicht über das Bild hinaus.
	it('zeichnet die Linien hell auf dunklem Grund und den Fokusring in den Farben der Seite', () => {
		const { screen, rahmen } = oeffne();
		const ecken = screen.getAllByRole('button', { name: /^Ecke/ });
		const linien = [...rahmen.children, ...ecken.map((e) => e.lastElementChild)];
		const bild = screen.getByRole('img', { name: 'Aufnahme' });

		expect(ecken).toHaveLength(4);
		expect(linien.map((l) => l?.matches('.schema-dunkel.border-on-surface'))).toEqual(
			linien.map(() => true)
		);
		expect(bild.parentElement?.matches('.schema-dunkel.bg-surface')).toBe(true);
		expect([rahmen, ...ecken].map((k) => k.closest('.schema-dunkel'))).toEqual(
			[rahmen, ...ecken].map(() => null)
		);
		// Der Ring unter den Linien ist so dicht wie Googles Schleier über dem Kamerabild
		// (#99000000, 60 %): Mit 32 % verschwänden die Linien vor einer hellen Wand.
		expect(rahmen.children[1].classList.contains('outline-scrim/60')).toBe(true);
		expect(ecken.map((e) => e.firstElementChild?.classList.contains('border-scrim/60'))).toEqual(
			ecken.map(() => true)
		);
	});
});
