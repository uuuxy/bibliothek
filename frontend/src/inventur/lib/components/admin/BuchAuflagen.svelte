<!-- @component BuchAuflagen — „Andere Auflagen" in der Gruppe „An der Schule" der Titelmaske.
     Eine neue Auflage ist ein eigener Titel mit eigener ISBN; hier
     ordnet man die Titel zu, die dasselbe Schulbuch sind, und löst sie wieder. Die Regeln
     stehen im Server (internal/repository/auflagen.go).

     Sichtbar bei jedem Lernmittel und bei jedem Titel, der schon zu einem Buch gehört: Sonst
     ließe er sich nicht mehr lösen. Aufbau wie ein Feld (Beschriftung, Liste und Knopf,
     Hinweis), weil das Zuordnen selten ist und ein eigener Abschnitt dafür zu viel Platz nähme.
     Lösen fragt nicht nach: Es löscht nichts und lässt sich über den Knopf zurücknehmen. -->
<script>
	import { onMount } from 'svelte';
	import Icon from '../../../../lib/components/ui/Icon.svelte';
	import { apiFetch, leseApiFehler } from '../../../../lib/apiFetch.js';
	import { melde } from '$lib/store.svelte.js';
	import { fehlertext } from '../../../../lib/utils/fehlertext.js';
	import { bestandSatz } from '../../../../lib/utils/format.js';
	import Button from '../../../../lib/components/ui/Button.svelte';
	import Ladekreis from '../../../../lib/components/ui/Ladekreis.svelte';
	import AuflagenZeile from './AuflagenZeile.svelte';
	import AuflageZuordnenDialog from './AuflageZuordnenDialog.svelte';
	import { auflagenBeschriftung } from '../../../../lib/utils/auflagenText.js';

	/** @type {{ formular: any }} */
	let { formular } = $props();

	/** @type {any[]} */
	let auflagen = $state([]);
	let geladen = $state(false);
	let fehler = $state('');
	let dialogOffen = $state(false);
	let loest = $state('');

	onMount(() => {
		laden();
	});

	async function laden() {
		if (!formular.id) return;
		try {
			const res = await apiFetch(`/api/buecher/titel/${formular.id}/auflagen`);
			if (!res.ok) {
				fehler = await leseApiFehler(res);
				return;
			}
			auflagen = (await res.json()).auflagen ?? [];
			fehler = '';
		} catch {
			fehler = 'Netzwerkfehler: Die Auflagen ließen sich nicht laden';
		} finally {
			geladen = true;
		}
	}

	/** @param {any} a */
	async function loesen(a) {
		if (loest) return;
		loest = a.id;
		try {
			const res = await apiFetch(`/api/buecher/titel/${a.id}/auflagen`, { method: 'DELETE' });
			if (!res.ok) {
				melde(await leseApiFehler(res), 'error');
				return;
			}
			// Die Antwort gilt dem gelösten Titel; die Liste DIESES Titels wird neu gelesen,
			// denn mit dem vorletzten fällt auch der letzte heraus.
			await laden();
			melde(`Gelöst: ${auflagenBeschriftung(a)}`, 'success');
		} catch (err) {
			// Ob der Server gelöst hat, sagt ein Netzfehler nicht; die neu gelesene Liste zeigt es.
			// Ein zweites Lösen schadet nicht (repository.LoeseAuflage).
			melde(fehlertext(err), 'error');
			await laden();
		} finally {
			loest = '';
		}
	}

	const sichtbar = $derived(formular.istLernmittel || auflagen.length > 1);
	const zusammen = $derived(
		bestandSatz(
			auflagen.reduce((n, a) => n + a.gesamt, 0),
			auflagen.reduce((n, a) => n + a.verfuegbar, 0),
			auflagen.reduce((n, a) => n + a.im_zulauf, 0)
		)
	);
</script>

{#if sichtbar}
	<div role="group" aria-labelledby="buch-auflagen-titel">
		<p id="buch-auflagen-titel" class="text-sm font-medium text-on-surface-variant">
			Andere Auflagen
		</p>
		{#if !geladen}
			<div class="flex justify-center py-4"><Ladekreis etikett="Auflagen laden" /></div>
		{:else if fehler}
			<p class="mt-1.5 text-sm text-error" role="alert">{fehler}</p>
		{:else}
			{#if auflagen.length > 1}
				<ul class="mt-1.5 space-y-2" aria-label="Auflagen dieses Buchs">
					{#each auflagen as a (a.id)}
						<li class="flex items-center gap-3 rounded-lg border border-outline-variant p-3">
							<AuflagenZeile
								auflage={a.auflage}
								erscheinungsjahr={a.erscheinungsjahr}
								titel={a.titel}
								isbn={a.isbn}
								verlag={a.verlag}
								gesamt={a.gesamt}
								verfuegbar={a.verfuegbar}
								imZulauf={a.im_zulauf}
								diese={a.id === formular.id}
							/>
							<Button
								variant="symbol"
								size="sm"
								loeschen
								type="button"
								data-tip="Aus den Auflagen lösen"
								aria-label={`${auflagenBeschriftung(a)} aus den Auflagen lösen`}
								disabled={loest !== ''}
								onclick={() => loesen(a)}
							>
								<Icon name="link_off" />
							</Button>
						</li>
					{/each}
				</ul>
				<p class="mt-2 text-sm text-on-surface-variant">Zusammen: {zusammen}</p>
			{/if}
			<div class="mt-1.5">
				<Button variant="secondary" onclick={() => (dialogOffen = true)}>
					<Icon name="add" />
					Andere Auflage zuordnen
				</Button>
			</div>
		{/if}
		<p class="mt-1.5 text-xs text-on-surface-variant">
			Andere Auflagen desselben Buchs, jede behält ihre ISBN und ihre Exemplare
		</p>
	</div>

	<AuflageZuordnenDialog
		bind:open={dialogOffen}
		titelId={formular.id}
		bekannte={auflagen.map((a) => a.id)}
		onZugeordnet={(liste) => (auflagen = liste)}
	/>
{/if}
