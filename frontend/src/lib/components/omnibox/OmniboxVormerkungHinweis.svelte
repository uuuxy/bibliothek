<script>
	import { omniboxStore } from '../../stores/omnibox.svelte.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import { escapeSchliesst } from '../ui/escapeSchliesst.js';
	import { fokusFalle } from '../ui/fokusFalle.js';
</script>

{#if omniboxStore.vormerkungHinweis}
	<!-- Der rote Schleier gehört zum Alarm: der dunkelste Ton der Fehlerfarbe statt des
	     schwarzen scrim. -->
	<div
		class="fixed inset-0 bg-scrim-alarm/80 backdrop-blur-sm z-100 flex items-center justify-center p-4"
	>
		<!-- alertdialog + Fokusfalle: Der Alarm unterbricht die Theke — der
		     Screenreader liest ihn sofort, Tab bleibt drin, Escape gibt den Fokus ans
		     Scanfeld zurück. -->
		<div
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="omnibox-vormerkung-titel"
			class="bg-surface-container-lowest rounded-3xl p-8 max-w-md w-full max-h-full overflow-y-auto text-center shadow-level3 border-4 border-error"
			{@attach fokusFalle}
			{@attach escapeSchliesst(() => (omniboxStore.vormerkungHinweis = null))}
		>
			<Icon name="notifications_active" groesse={48} class="text-error mx-auto mb-4 block" />
			<h2 id="omnibox-vormerkung-titel" class="text-2xl text-error mb-2">Achtung! Vorgemerkt!</h2>
			<p class="text-on-surface-variant mb-2">Ein Leser wartet auf dieses Buch</p>
			<p class="text-on-surface mb-6 text-body-large-emphasized">
				Achtung: Exemplar nicht ins Regal stellen!
			</p>
			{#if omniboxStore.vormerkungHinweis.titel}
				<p class="text-sm text-on-surface-variant mb-2">„{omniboxStore.vormerkungHinweis.titel}“</p>
			{/if}
			{#if omniboxStore.vormerkungHinweis.user}
				<p
					class="bg-error-container text-on-error-container py-3 px-4 rounded-xl mb-6 text-body-large-emphasized"
				>
					Vorgemerkt für: {omniboxStore.vormerkungHinweis.user}
				</p>
			{/if}
			<Button
				variant="danger-solid"
				size="lg"
				onclick={() => {
					omniboxStore.vormerkungHinweis = null;
				}}
				class="w-full sm:w-auto text-lg"
			>
				Verstanden
			</Button>
		</div>
	</div>
{/if}
