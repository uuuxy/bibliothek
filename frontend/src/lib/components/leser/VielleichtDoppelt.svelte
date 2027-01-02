<!-- @component VielleichtDoppelt — der Reiter „Vielleicht doppelt“ der Leserdatei: je Paar eine
     Karte mit beiden Datensätzen, „Nicht doppelt“ und „Zusammenführen“. Zusammengeführt wird im
     Dialog der Akte, mit dem Paar vorbelegt; vorn steht der ältere Datensatz, er bleibt
     vorgewählt. M3 Cards: „Use a card to display content and actions on a single topic“. -->
<script>
	import Button from '../ui/Button.svelte';
	import ZusammenfuehrenKandidat from './ZusammenfuehrenKandidat.svelte';
	import SchuelerZusammenfuehrenDialog from './SchuelerZusammenfuehrenDialog.svelte';

	/** @type {{ doppelt: ReturnType<typeof import('./vielleichtDoppelt.svelte.js').erzeugeVielleichtDoppelt>, onZusammengefuehrt: () => void }} */
	let { doppelt, onZusammengefuehrt } = $props();

	/** @type {{ a: any, b: any } | null} */
	let paar = $state(null);
	let offen = $state(false);
</script>

<ul class="w-full space-y-3 animate-fade-in">
	{#each doppelt.paare as p (p.a.id + p.b.id)}
		<li
			class="flex flex-col gap-4 rounded-xl border border-outline-variant bg-surface-container-lowest px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
		>
			<div class="min-w-0 space-y-3">
				<ZusammenfuehrenKandidat kandidat={p.a} rahmenlos />
				<ZusammenfuehrenKandidat kandidat={p.b} rahmenlos />
			</div>
			<!-- Im schmalen Fenster rechts unter den Namen; passen beide nicht nebeneinander, steht
			     „Zusammenführen“ oben (M3 Dialogs: „Confirming actions appear above dismissive actions“). -->
			<div class="flex shrink-0 flex-wrap-reverse items-center justify-end gap-2">
				<Button variant="ghost" onclick={() => doppelt.nichtDoppelt(p)}>Nicht doppelt</Button>
				<Button
					variant="tonal"
					onclick={() => {
						paar = p;
						offen = true;
					}}
				>
					Zusammenführen
				</Button>
			</div>
		</li>
	{/each}
</ul>

{#if paar}
	<SchuelerZusammenfuehrenDialog
		bind:open={offen}
		leser={paar.a}
		vorgeschlagen={paar.b}
		onMerged={() => {
			doppelt.lade();
			onZusammengefuehrt();
		}}
	/>
{/if}
