<script>
	/**
	 * @file Druckvorschau.svelte
	 * Versteckte Druck-Ausgabe-Sektionen (Ausweis-Designer, Stapeldruck der Schülerdatei),
	 * die von der Druck-Engine gerendert werden. Der Auslöser setzt data-print-mode/-side
	 * am <body>; die CSS unten und styles/druck-ausweise.css zeigen die passende Sektion.
	 *
	 *   print-section-card      → Kartendrucker, Vorderseite
	 *   print-section-back-card → Kartendrucker, Rückseite
	 *
	 * Nur die zwei Karten: Der Etikettenbogen entsteht serverseitig als PDF
	 * (schuelerEtiketten.js) und nicht über die Druck-CSS des Browsers.
	 *
	 * Jede Sektion rendert pro Schüler eine Karte über Kartenseite — dieselbe Render-Quelle
	 * wie der profilseitige Einzeldruck (Ausweiskarte).
	 */
	import { idStore } from './idDesignerStore.svelte.js';
	import Kartenseite from './Kartenseite.svelte';
	import { kartenStil } from './kartenFarben.js';

	/**
	 * `platzhalter` reicht der Ausweis-Designer durch: Sein Testdruck soll leere Bild- und
	 * Passbildfelder als Rahmen zeigen, der echte Stapeldruck aus der Schuelerdatei
	 * niemals (siehe Kartenseite.svelte).
	 *
	 * @type {{ leserListe: any[], barcodeType: 'code39'|'qr', timestamp: number, platzhalter?: boolean }}
	 */
	const { leserListe, barcodeType, timestamp, platzhalter = false } = $props();
</script>

<!-- Kartendrucker: Vorderseite -->
<div class="print-rendered-output print-section-card hidden print:block">
	{#each leserListe as student (student.id)}
		<div class="print-card-box" style={kartenStil(idStore.front.theme)}>
			<Kartenseite side="front" leser={student} {barcodeType} {timestamp} {platzhalter} />
		</div>
	{/each}
</div>

<!-- Kartendrucker: Rückseite (statische Elemente; kein personenbezogener Inhalt) -->
<div class="print-rendered-output print-section-back-card hidden">
	{#each leserListe as _student (_student.id)}
		<div class="print-card-box" style={kartenStil(idStore.back.theme)}>
			<Kartenseite side="back" leser={null} {barcodeType} {timestamp} {platzhalter} />
		</div>
	{/each}
</div>

<style>
	@media print {
		:global(html, body) {
			margin: 0 !important;
			padding: 0 !important;
			background: white !important;
		}
		/* Nur im Kartendruck. Sonst schneidet body, der dann keine Höhe hat, die Quittung der Leserakte
		   ab, und das Blatt bleibt leer. */
		:global(html:has(body[data-print-mode]), body[data-print-mode]) {
			overflow: hidden !important;
		}
		/* Nicht auf der Karte: Dort verschöbe die Regel den Strichcode und legte Weiß hinter jedes
		   Bild. :where zählt nicht zum Gewicht; schwerer als .no-print zeigte sie Verstecktes. */
		:global(main, .min-h-screen, .flex:not(:where(.print-card-box *))) {
			margin: 0 !important;
			padding: 0 !important;
			display: block !important;
			background: white !important;
			border: none !important;
			box-shadow: none !important;
		}
		:global(.no-print) {
			display: none !important;
		}
		:global(body[data-print-mode='card']) .print-section-card {
			display: block !important;
		}
		:global(body[data-print-mode='card'][data-print-side='back']) .print-section-card {
			display: none !important;
		}
		:global(body[data-print-mode='card'][data-print-side='back']) .print-section-back-card {
			display: block !important;
		}
	}
</style>
