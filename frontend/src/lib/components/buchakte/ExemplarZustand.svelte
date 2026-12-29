<!-- @component ExemplarZustand — was die Exemplar-Karte über den Zustand sagt:
     Menschentext (`zustand_notiz`), der erfasste Wertverlust in Prozent
     (`zustand_abwertung_prozent`, Migration 127) und der heutige Ersatzwert.

     Eigenes Bauteil, weil die Karte an der 200-Zeilen-Ratsche steht: Die Zustandszeile
     wächst mit jeder neuen Angabe, die Karte darf es nicht.

     Auf der Karte steht nur der BETRAG. Die Herleitung („3. Verleihjahr → 60 % von
     41,50 €, abzüglich 20 % für den Zustand") steht im Zustands-Dialog — bei einem
     Klassensatz mit 30 Bänden wären 30 solche Sätze eine Textwand, und nachgerechnet
     wird der Betrag dort, wo man ihn ändert.

     Die Zahl wird hier NICHT gerechnet. Sie kommt fertig vom Server, aus derselben
     Funktion wie der Vorschlag im Melde-Dialog — zwei Rechnungen an zwei Orten wären
     zwei Beträge für dasselbe Buch, und einer davon stünde in einem Bescheid.

     Darunter das Eigentum (4.24, Stufe 3, ExemplarEigentum): Es hängt am Ersatzwert —
     wem das Buch gehört, entscheidet, nach welcher Regel er gerechnet wird.

     Zuoberst die eigene Signatur und der Standort (5.53), wenn das Exemplar nicht nach der
     Signatur des Titels steht. Geändert werden beide wie das Eigentum über die Markierung
     („Signatur ändern“, „Standort ändern"). Darunter der Hinweis, den die Theke beim Scannen
     zeigt; geändert wird er im Status-Dialog oder für alle Exemplare in der Titelmaske. -->
<script>
	import { formatEuro } from '../../utils/format.js';
	import { ersatzwertBekannt } from './exemplarErsatzwert.js';
	import ExemplarEigentum from './ExemplarEigentum.svelte';

	/** @type {{ ex: { signatur?: string, standort?: string, hinweis?: string, zustand_notiz?: string, zustand_abwertung_prozent?: number, ersatzwert?: number, ersatzwert_herleitung?: string, ersatzwert_bekannt?: boolean, eigentum?: string, eigentum_herkunft?: string, altsoftware_eigentumsvermerk?: string } }} */
	let { ex } = $props();

	const notiz = $derived(ex.zustand_notiz || '');
	const prozent = $derived(ex.zustand_abwertung_prozent ?? 0);
	const zeigeWert = $derived(ersatzwertBekannt(ex));
</script>

<!-- Nur eine eigene: Die des Titels steht im Kopf der Akte. -->
{#if ex.signatur}
	<p class="text-xs text-on-surface-variant">
		<span class="text-body-small-emphasized">Signatur:</span>
		<span class="font-mono text-on-surface text-body-small-emphasized">{ex.signatur}</span>
	</p>
{/if}
{#if ex.standort}
	<p class="text-xs text-on-surface-variant">
		<span class="text-body-small-emphasized">Standort:</span>
		<span class="text-on-surface text-body-small-emphasized">{ex.standort}</span>
	</p>
{/if}
{#if ex.hinweis}
	<p class="text-xs text-on-surface-variant">
		<span class="text-body-small-emphasized">Hinweis:</span>
		{ex.hinweis}
	</p>
{/if}
{#if notiz || prozent > 0}
	<p class="text-xs text-on-surface-variant">
		<span class="text-body-small-emphasized">Zustand:</span>
		{notiz}
		{#if prozent > 0}
			<span class="text-on-surface text-body-small-emphasized">
				{notiz ? '· ' : ''}{prozent} % Wertverlust
			</span>
		{/if}
	</p>
{/if}
{#if zeigeWert}
	<p class="text-xs text-on-surface-variant">
		<span class="text-body-small-emphasized">Ersatzwert heute:</span>
		<span class="text-on-surface text-body-small-emphasized">{formatEuro(ex.ersatzwert ?? 0)}</span>
	</p>
{/if}
<ExemplarEigentum {ex} />
