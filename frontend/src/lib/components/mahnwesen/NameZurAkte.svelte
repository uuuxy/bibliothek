<!-- @component NameZurAkte — der Name eines Lesers in den Listen des Mahnwesens. Die Listen gehen
     mit view_dunning auf, die Akte mit view_students: Wer sie nicht öffnen darf, sieht den Namen
     als Text, sonst führte der Klick zurück auf die Startseite (wie AbgaengerTabelle.svelte). -->
<script>
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { erlaubteBildschirme } from '../../menue.js';

	/** @type {{ id: string, name: string, etikett: string, rolle: string, reiter?: 'ausleihen' | 'gebuehren' }} */
	let { id, name, etikett, rolle, reiter = 'ausleihen' } = $props();

	const akteOffen = $derived(erlaubteBildschirme(authStore.currentUser).has('students_dir'));
</script>

{#if akteOffen}
	<button
		type="button"
		onclick={() => uiStore.oeffneAkte(id, reiter)}
		class="text-on-surface text-left hover:underline cursor-pointer rounded {rolle}"
		aria-label={etikett}
	>
		{name}
	</button>
{:else}
	<span class="text-on-surface {rolle}">{name}</span>
{/if}
