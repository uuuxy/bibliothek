<script>
	// Blasse Bildmarke für den freien Bereich unter einer Suchleiste.
	//
	// Bewusst reine Dekoration: alt="" plus aria-hidden halten sie aus dem Screenreader
	// heraus, pointer-events-none aus jeder Klickfläche. Die Deckkraft bleibt so niedrig,
	// dass Fließtext darüber seinen Kontrast behält (mindestens 7,4:1, verlangt sind 4,5:1) —
	// die Marke darf den Inhalt nie tragen, nur den Leerraum füllen.
	//
	// Gemeinsame Komponente, weil beide Suchbildschirme (Katalog und Kiosk-Omnibox) dasselbe
	// Bild zeigen sollen. Zweimal derselbe Block im Markup wäre beim nächsten Feinschliff an
	// genau einer Stelle nachgezogen worden.
	import logoUrl from '../../../assets/logo.png';

	/**
	 * amFenster: Die Marke läuft bis zum Rand des Fensters. An der Theke endet der Rollbereich
	 * 24 px darüber, und sie stünde dort abgeschnitten in der Fläche. Im Katalog rollt die ganze
	 * Seite; dort steht sie an deren Ende und zieht nicht hinter den Büchern mit.
	 * @type {{ amFenster?: boolean }}
	 */
	let { amFenster = false } = $props();
</script>

<!-- Die Bildmarke bleibt, der Schriftzug wird abgeschnitten.
     logo.png ist 975×910 px und trägt unter dem Sechseck den Schriftzug „Bibliosys"; zwischen
     beiden liegen die Zeilen 619 bis 668 frei. Beim Anschneiden am Bildschirmrand blieb vom
     Schriftzug „bliosys" bzw. „Biblios" stehen — ein angeschnittenes Zeichen wirkt gewollt, ein
     angeschnittenes Wort wirkt wie ein Fehler. Der Rahmen im Seitenverhältnis 975:644 zeigt
     deshalb nur das Sechseck; der Schriftzug liegt außerhalb und kann gar nicht erst halb im
     Bild landen. -->
<!-- Eine Marke, nicht zwei: Zwei Marken auf derselben Fläche lesen sich nicht als Signatur,
     sondern als Textur, und eine gedrehte macht aus der Dekoration ein zweites Motiv, das um
     Aufmerksamkeit konkurriert. Eine große, gerade gesetzte Marke ist ruhiger.
     Unten rechts verankert, damit sie aus dem Weg bleibt: Suchfeld und Trefferliste wachsen
     von oben links nach unten. -->
<div
	class="{amFenster
		? 'fixed'
		: 'absolute'} inset-0 z-0 pointer-events-none no-print overflow-hidden"
	aria-hidden="true"
>
	<div class="absolute -bottom-16 -right-20 w-96 md:w-150 aspect-975/644 overflow-hidden">
		<img src={logoUrl} alt="" aria-hidden="true" class="marke w-full select-none" />
	</div>
</div>

<style>
	/* Das Blau des Logos, nur blasser. Auf dunkler Fläche braucht dasselbe Blau mehr Deckkraft,
	   um so deutlich zu sein wie auf heller; ein Schatten wäre dort nicht zu sehen. */
	.marke {
		opacity: 0.12;
	}
	:global(.schema-dunkel) .marke {
		opacity: 0.28;
	}
</style>
