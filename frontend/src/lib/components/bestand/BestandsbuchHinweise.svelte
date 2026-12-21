<!-- @component BestandsbuchHinweise — was unter einem Bestandsbuch steht, weil es in keiner
     Liste darüber steht.

     Was nicht auf der Liste steht, gehört darunter, sonst behauptet der Nachweis eine
     Vollständigkeit, die er nicht hat. Das Feld des jeweils anderen Buchs fehlt in der
     Antwort, und `undefined > 0` ist falsch: Der Hinweis bleibt dann weg. -->
<script>
	import { formatZahl } from '../../utils/format.js';

	/**
	 * @type {{
	 *   buch: any,
	 *   gezeigt: { topf: string, zeilen: any[] }[],
	 *   darfLogs?: boolean
	 * }}
	 */
	let { buch, gezeigt, darfLogs = false } = $props();
</script>

{#if buch.ohne_zeitpunkt > 0}
	<p class="text-sm text-on-surface-variant border-t border-outline-variant pt-3">
		{#if buch.ohne_zeitpunkt !== 1}
			{formatZahl(buch.ohne_zeitpunkt)} weitere Exemplare sind ausgesondert, ohne dass ein Abgangsdatum
			bekannt ist. Sie wurden vor der Einführung des Abgangsbuchs ausgebucht und lassen sich keinem Zeitraum
			zuordnen.
		{:else}
			1 weiteres Exemplar ist ausgesondert, ohne dass ein Abgangsdatum bekannt ist. Es wurde vor der
			Einführung des Abgangsbuchs ausgebucht und lässt sich keinem Zeitraum zuordnen.
		{/if}
	</p>
{/if}
{#if buch.aus_katalog_geloescht > 0}
	<p class="text-sm text-on-surface-variant border-t border-outline-variant pt-3">
		{#if buch.aus_katalog_geloescht !== 1}
			{formatZahl(buch.aus_katalog_geloescht)} Exemplare wurden in diesem Zeitraum aus dem Katalog gelöscht,
			statt ausgesondert zu werden, mit ihrem Titel oder als endgültig entfernter Verlust. Titel, Signatur
			und Abgangsgrund sind mit ihnen gelöscht worden; sie stehen deshalb in keiner Liste oben. Ihre Nummern
			sind in den System-Logs nachschlagbar.
		{:else}
			1 Exemplar wurde in diesem Zeitraum aus dem Katalog gelöscht, statt ausgesondert zu werden,
			mit seinem Titel oder als endgültig entfernter Verlust. Titel, Signatur und Abgangsgrund sind
			mit ihm gelöscht worden; es steht deshalb in keiner Liste oben. Seine Nummer ist in den
			System-Logs nachschlagbar.
		{/if}
		{darfLogs ? '' : ' Das Nachschlagen dort braucht das Recht „System-Logs einsehen“.'}
	</p>
{/if}
<!-- Der Satz erklärt die Liste „ohne Zuordnung"; ist sie nicht zu sehen, erklärt er nichts. -->
{#if gezeigt.some((a) => a.topf === '' && a.zeilen.length > 0)}
	<p class="text-sm text-on-surface-variant border-t border-outline-variant pt-3">
		Zu den Exemplaren unter „ohne Zuordnung“ ist keine Bestellung hinterlegt: Altbestand, Handanlage
		oder Bestandskorrektur. Aus welchen Mitteln sie bezahlt wurden, ist deshalb nicht belegt, und
		ihr Zugangsdatum ist der Tag, an dem sie im Programm angelegt wurden.
	</p>
{/if}
