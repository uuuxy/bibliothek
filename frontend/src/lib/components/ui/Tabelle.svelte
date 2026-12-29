<!-- @component Tabelle — die Datentabelle der Anwendung (Material 3 Data Table, dicht).

     Ein Rezept, hier in <style> festgeschrieben, damit die Zellen nichts über ihr Aussehen
     sagen müssen und es auch nicht können sollen (Ratsche frontend-hygiene-tabellen.test.js):
     Tabellen mit eigenen Abständen und Farben lesen sich nebeneinander als drei Programme.
       - Kopfzelle: 40 px hoch, title-small 14 px medium in `on-surface-variant` (Googles Token
         md.comp.data-table.header-headline-size und -weight = title-small), Trennlinie
         `outline-variant` (typo-rollen.spec.js: th 14, td 14).
       - Zelle: 14 px in `on-surface`, py-2 → Zeilen von 36–40 px, unsere Dichte.
       - Trennlinien zwischen den Zeilen in `outline-variant` (M3 Divider), keine
         Zebrastreifen, kein Rahmen um die Tabelle (edge-to-edge, siehe MahnwesenTabelle).
       - Gruppen: `data-gruppe-weiter` an der Zeile nimmt die Linie darunter weg; dann trennt
         die Linie nur Gruppen (M3 Lists: „Limit dividers … only when a stronger visual
         separation is necessary"). Im LMF-Plan (Planer und Portal) ist ein Tag eine Gruppe.
       - Hover: State-Layer 8 % `on-surface` — dieselbe Regel wie bei den Knöpfen.
       - Gewählt: `aria-selected="true"` an der Zeile → `secondary-container`, wie in
         M3-Listen.
       - Heute: `aria-current="date"` an der Zeile (LMF-Plan im Portal) → dieselbe Fläche, nur auf
         dem Bildschirm: die Zeile, die jetzt gilt. Eine Tabelle mit beiden Zuständen gibt es nicht.
       - Waagerechter Innenabstand 16 px; die erste und letzte Zelle bekommen ihn auch,
         damit Text und Kopf am Seitenrand auf einer Linie stehen.
     Was die Zellen noch selbst bestimmen: Breite (w-*), Ausrichtung (text-right; senkrecht
     align-top an Zeile oder Zelle, sonst mittig), Umbruch (whitespace-nowrap, truncate),
     Zahlen (tabular-nums, font-mono).

     `sticky` hält den Kopf beim Scrollen oben (Etikettenliste, Statistik). Er haftet am nächsten
     Vorfahren mit eigenem Überlauf; der muss selbst rollen, sonst bleibt der Kopf mit ihm stehen.
     Der Aufrufer schreibt <thead>/<tbody>/<tr>/<th>/<td> wie gehabt — nur ohne Optik.

     Barrierefreiheit (Gate e2e/barrierefreiheit-dialog.spec.js):
       - `beschriftung` ist Pflicht (Ratsche frontend-hygiene-tabellen.test.js) und wird
         als unsichtbare <caption> gesetzt: Ein Screenreader nennt beim Betreten der
         Tabelle, was hier steht; sehende Nutzer brauchen den Titel nicht, die Seite sagt es.
       - Jede <th> bekommt ihren `scope` (col im Kopf, row im Rumpf) von der Aktion
         unten, damit 147 Kopfzellen ihn nicht einzeln tragen müssen; ein selbst
         gesetzter scope bleibt stehen. Ein MutationObserver hält das auch für Zeilen,
         die später kommen. -->
<script>
	/** @type {{ beschriftung: string, sticky?: boolean, class?: string, children: import('svelte').Snippet, [rest: string]: any }} */
	let { beschriftung, sticky = false, class: klasse = '', children, ...rest } = $props();

	/**
	 * scope="col" für Kopfzellen im <thead>, scope="row" für <th> im Rumpf.
	 * @param {HTMLTableElement} tabelle
	 */
	function kopfzellenScope(tabelle) {
		const setze = () => {
			for (const th of tabelle.querySelectorAll('th')) {
				if (!th.hasAttribute('scope'))
					th.setAttribute('scope', th.closest('thead') ? 'col' : 'row');
			}
		};
		setze();
		const beobachter = new MutationObserver(setze);
		beobachter.observe(tabelle, { childList: true, subtree: true });
		return () => beobachter.disconnect();
	}
</script>

<table
	class="w-full border-collapse text-left text-sm text-on-surface {klasse} {sticky ? 'sticky' : ''}"
	{@attach kopfzellenScope}
	{...rest}
>
	<caption class="sr-only">{beschriftung}</caption>
	{@render children()}
</table>

<style>
	/* Bezugsrahmen für die unsichtbare Beschriftung: Sie ist absolut gesetzt, hinge sonst an
	   einem fernen Vorfahren und verlängerte die Seite, sobald die Tabelle unter dem
	   Fensterrand liegt. */
	table {
		position: relative;
	}
	/* Der Rand nimmt auf, was die 40 px eines Kästchens unter einer einzeiligen letzten Zeile
	   hervorragen: Sonst rollte die Hülle, die nur in der Breite rollen soll, auch in der Höhe.
	   In der Schicht base weicht er dem Abstand des Behälters (space-y-*); ohne sie schlüge er ihn. */
	@layer base {
		table {
			margin-bottom: 0.25rem;
		}
	}
	table :global(th) {
		height: 2.5rem;
		padding: 0 1rem;
		font-size: var(--text-title-small);
		line-height: var(--text-title-small--line-height);
		font-weight: var(--text-title-small--font-weight);
		letter-spacing: var(--text-title-small--letter-spacing);
		color: var(--color-on-surface-variant);
		border-bottom: 1px solid var(--color-outline-variant);
		white-space: nowrap;
		vertical-align: middle;
	}
	table.sticky :global(th) {
		position: sticky;
		top: 0;
		z-index: 10;
		background-color: var(--color-surface);
	}
	/* Ohne vertical-align: Mittig ist der Browser-Standard, und eine Regel hier schlüge jedes
	   align-top des Aufrufers, weil Bauteil-Stile außerhalb der Tailwind-Schichten stehen. */
	table :global(td) {
		padding: 0.5rem 1rem;
		border-bottom: 1px solid var(--color-outline-variant);
	}
	/* Durchsichtig statt weg: Jede Zeile bleibt gleich hoch, ob mit Linie oder ohne. */
	table :global(tbody tr[data-gruppe-weiter] > td) {
		border-bottom-color: transparent;
	}
	table :global(tbody tr) {
		transition: background-color 100ms var(--default-transition-timing-function);
	}
	table :global(tbody tr:hover) {
		background-color: color-mix(in oklab, var(--color-on-surface) 8%, transparent);
	}
	table :global(tbody tr[aria-selected='true']),
	table :global(tbody tr[aria-current='date']) {
		background-color: var(--color-secondary-container);
	}
	table :global(tbody tr[aria-selected='true']:hover),
	table :global(tbody tr[aria-current='date']:hover) {
		background-color: color-mix(
			in oklab,
			var(--color-on-surface) 8%,
			var(--color-secondary-container)
		);
	}
	@media print {
		table :global(tbody tr[aria-current='date']) {
			background-color: transparent;
		}
	}
</style>
