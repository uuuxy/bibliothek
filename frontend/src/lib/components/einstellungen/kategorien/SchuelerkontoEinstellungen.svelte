<script>
	/**
	 * @component SchuelerkontoEinstellungen
	 * Das Schülerkonto im Katalog in „Ausleihe & Fristen“: der Schalter und, solange es an ist, wie oft
	 * und um wie viele Tage ein Schüler selbst verlängert.
	 *
	 * @prop {boolean} aktiv
	 * @prop {number} hoechstens - Verlängerungen je Ausleihe, 0 überlässt es der Theke
	 * @prop {number} tage - je Verlängerung
	 */
	import { onMount } from 'svelte';
	import Feld from '../../ui/Feld.svelte';
	import Switch from '../../ui/Switch.svelte';
	import { apiFetch } from '../../../apiFetch.js';

	/** @type {{ aktiv: boolean, hoechstens: number, tage: number }} */
	let { aktiv = $bindable(), hoechstens = $bindable(), tage = $bindable() } = $props();

	// Die Schüler melden sich am Verzeichnisdienst an: Ohne ihn lässt sich der Schalter nur ausschalten.
	let mitVerzeichnisdienst = $state(true);
	onMount(async () => {
		const res = await apiFetch('/api/auth/domain').catch(() => null);
		if (res?.ok) mitVerzeichnisdienst = (await res.json()).ldap === true;
	});
</script>

<div class="flex flex-col gap-4 border-t border-outline-variant pt-6">
	<div class="flex items-start justify-between gap-4">
		<div class="flex flex-col gap-1">
			<span class="text-sm font-medium text-on-surface">Schülerkonto im Katalog</span>
			<span class="text-sm text-on-surface-variant">
				{mitVerzeichnisdienst
					? 'Der Katalog geht dann nur mit den Zugangsdaten vom Schulportal auf; Schüler sehen darin auch ihre Ausleihen, verlängern sie und merken verliehene Bücher vor'
					: 'Dafür braucht der Server den Verzeichnisdienst der Schule (LDAP)'}
			</span>
		</div>
		<Switch
			bind:checked={aktiv}
			etikett="Schülerkonto im Katalog umschalten"
			disabled={!mitVerzeichnisdienst && !aktiv}
		/>
	</div>
	{#if aktiv}
		<div class="grid grid-cols-2 gap-x-8 gap-y-6 md:grid-cols-4">
			<Feld
				type="number"
				bind:value={hoechstens}
				etikett="Max. Verlängerungen"
				min={0}
				max={20}
				hint="0 = nur an der Theke"
			/>
			<Feld
				type="number"
				bind:value={tage}
				etikett="Verlängerung um"
				min={1}
				max={365}
				nachlaufend={einheit}
			/>
		</div>
	{/if}
</div>

{#snippet einheit()}Tage{/snippet}
