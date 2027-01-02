<!--
  @component
  LeserAvatar — das runde Passbild einer Listenzeile, sonst die Initialen.

  Eigene Datei wegen der 200-Zeilen-Regel (docs/ARCHITEKTUR.md, 5.3): AktiveLeserListe hat
  mit der Spalte „Art" die Grenze erreicht, und das Bild ist das Stück, das nichts mit
  dem Führen der Liste zu tun hat.
-->
<script>
	import { initialen } from '../leserakte/avatarKachel.js';

	/**
	 * `farbig` für eine Liste auf getöntem Grund, in der auch anderes steht (Trefferliste der Theke):
	 * Der graue Kreis hätte dort die Farbe des Grunds. Die Rollen nennt M3 für das Bild einer
	 * Listenzeile (ItemLeadingAvatarColor: primary container).
	 * @type {{ leser: any, farbig?: boolean }}
	 */
	let { leser, farbig = false } = $props();
</script>

<div
	class="relative w-8 h-8 rounded-full overflow-hidden flex items-center justify-center shrink-0 {farbig
		? ''
		: 'border border-outline-variant bg-surface'}"
>
	{#if leser.foto_url}
		<!-- Leerer Alternativtext: Der Name steht in der Zelle daneben, M3 Alt text: „Don’t repeat
		     the caption in alt text“. -->
		<img src={leser.foto_url} alt="" class="w-full h-full object-cover" />
	{:else}
		<div
			class="w-full h-full flex items-center justify-center {farbig
				? 'bg-primary-container text-label-large text-on-primary-container'
				: 'bg-surface-container text-on-surface-variant font-medium text-sm'}"
			aria-hidden="true"
		>
			{initialen(leser)}
		</div>
	{/if}
</div>
