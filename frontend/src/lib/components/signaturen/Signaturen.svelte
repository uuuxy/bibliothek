<!-- @component Signaturen — der Reiter „Signaturen“ unter „Systematik & Schlagworte“: links jede
     Signatur mit ihrem Namen und der Zahl ihrer Titel, rechts die Bücher der gewählten (M3 Canonical
     layouts, List-detail). -->
<script>
	import { onMount } from 'svelte';
	import { apiDelete, apiGet } from '../../apiFetch.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';
	import { loeschenBestaetigen } from '../../stores/bestaetigung.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { appState } from '../../../inventur/lib/store.svelte.js';
	import { resthoehe } from '../../actions/resthoehe.js';
	import { anzahlText } from '../../utils/format.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { passtZurSuche } from '../../utils/suchnorm.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import Suchpille from '../ui/Suchpille.svelte';
	import SignaturDialog from './SignaturDialog.svelte';
	import SignaturRegal from './SignaturRegal.svelte';

	// Anlegen gehört zum Buch (POST /api/signaturen, edit_books); die Seite öffnet schon mit dem Recht
	// der Pflege (edit_systematik). Ohne edit_books käme der Knopf an eine verschlossene Tür.
	const darfAnlegen = $derived(hatRecht(authStore.currentUser, 'edit_books'));

	let signaturen = $state.raw(/** @type {import('../../utils/signaturen.js').Signatur[]} */ ([]));
	let laedt = $state(true);
	let ladefehler = $state('');
	const suche = $derived(appState.systematikSuche);
	let loescht = $state(false);
	/** @type {import('svelte').ComponentProps<typeof SignaturDialog>['auftrag']} */
	let auftrag = $state(null);

	// Dieselbe Regel wie die übrigen Listen und die Titelsuche im Katalog: jedes Wort für sich, in
	// beliebiger Folge, über Kürzel und Namen.
	const gefiltert = $derived(
		signaturen.filter((s) => passtZurSuche(suche, `${s.signatur} ${s.name}`))
	);
	const gewaehlt = $derived(signaturen.find((s) => s.signatur === appState.systematikSignatur));

	// Kommen die Signaturen nicht, steht der Grund da statt einer leeren Liste. Der Ladekreis steht
	// nur beim ersten Laden: Nach einer Änderung bleibt die Liste stehen.
	async function lade() {
		ladefehler = '';
		try {
			signaturen = (await apiGet('/api/signaturen')) || [];
		} catch (e) {
			ladefehler = fehlertext(e);
		} finally {
			laedt = false;
		}
	}
	onMount(lade);

	/**
	 * Nach dem Anlegen steht die neue gewählt in der Liste, auch wenn die Suche sie ausließe. Ging
	 * der Dialog vor der Antwort zu, lädt nur die Liste neu: Ein neuer Auftrag bleibt offen.
	 * @param {string} signatur @param {boolean} offen
	 */
	async function uebernimm(signatur, offen) {
		if (offen) {
			if (auftrag?.art === 'anlegen') {
				appState.systematikSuche = '';
				appState.systematikSignatur = signatur;
			}
			auftrag = null;
		}
		await lade();
	}

	/** @param {string} signatur */
	async function loesche(signatur) {
		if (loescht || !(await loeschenBestaetigen(`Signatur „${signatur}“ löschen?`))) return;
		loescht = true;
		try {
			await apiDelete(`/api/signaturen?signatur=${encodeURIComponent(signatur)}`);
			snackbars.addToast('Signatur gelöscht', 'success');
			await lade();
		} catch {
			/* Meldung kam bereits aus apiDelete, etwa „steht noch an Büchern“. */
		} finally {
			loescht = false;
		}
	}

	/** Die gewählte Zeile ins Bild, etwa nach dem Rückweg aus der Buchakte. @param {HTMLElement} zeile */
	const insBild = (zeile) => zeile.scrollIntoView?.({ block: 'nearest' });
</script>

<div class="flex flex-col gap-4 pt-4">
	<Suchpille
		id="signaturen-suchfeld"
		bind:wert={appState.systematikSuche}
		etikett="Signatur suchen"
		platzhalter="Signatur oder Name, zum Beispiel Krimi …"
	/>

	{#if laedt}
		<div class="flex justify-center py-6"><Ladekreis etikett="Signaturen laden" /></div>
	{:else if ladefehler && signaturen.length === 0}
		<LadeFehler titel="Signaturen nicht geladen" text={ladefehler} onerneut={lade} />
	{:else}
		<div class="flex flex-wrap items-center gap-2 sm:gap-3">
			<h2 class="shrink-0 text-lg text-on-surface">
				{anzahlText(signaturen.length, 'Signatur', 'Signaturen')}
			</h2>
			{#if darfAnlegen}
				<Button onclick={() => (auftrag = { art: 'anlegen' })}>
					<Icon name="add" />
					Signatur anlegen
				</Button>
			{/if}
		</div>

		<!-- Zwei Bereiche, getrennt durch eine Haarlinie: senkrecht, sobald Platz ist, sonst
		     waagerecht. Nebeneinander rollt jeder für sich bis zum Rand der Seite. -->
		<div
			class="grid grid-cols-1 divide-y divide-outline-variant border-t border-outline-variant lg:grid-cols-[minmax(20rem,2fr)_minmax(0,3fr)] lg:divide-x lg:divide-y-0"
		>
			<div class="py-2 lg:pr-4">
				{#if gefiltert.length === 0}
					<p class="px-3 py-2 text-sm text-on-surface-variant">
						{suche ? `Keine Signatur passt zu „${suche}“` : 'Noch keine Signatur'}
					</p>
				{/if}
				<ul {@attach resthoehe()} class="max-h-112 overflow-y-auto lg:max-h-(--resthoehe)">
					{#each gefiltert as s (s.signatur)}
						{const aktiv = $derived(s.signatur === appState.systematikSignatur)}
						<li>
							<button
								type="button"
								aria-current={aktiv || undefined}
								onclick={() => (appState.systematikSignatur = s.signatur)}
								class="m3-state flex h-12 w-full cursor-pointer items-center gap-4 rounded-2xl px-3 text-left max-sm:gap-3 max-sm:px-2 {aktiv
									? 'bg-secondary-container text-on-secondary-container'
									: 'text-on-surface'}"
								{@attach aktiv && insBild}
							>
								<!-- Wie das Etikett am Buchrücken; in der Breite haben zehn Zeichen Platz. -->
								<span
									class="w-26 shrink-0 truncate rounded-sm border border-outline-variant bg-surface-container-lowest px-1.5 py-1 text-center font-mono text-sm text-on-surface"
								>
									{s.signatur}
								</span>
								<span class="min-w-0 flex-1 truncate text-base" data-tip={s.name || undefined}>
									{s.name || 'Ohne Namen'}
								</span>
								<span class="shrink-0 text-sm text-on-surface-variant">
									{anzahlText(s.titel, 'Titel', 'Titel')}
								</span>
							</button>
						</li>
					{/each}
				</ul>
			</div>

			<SignaturRegal
				gruppe={gewaehlt}
				gesperrt={loescht}
				onbenennen={gewaehlt ? () => (auftrag = { art: 'benennen', ...gewaehlt }) : undefined}
				onloeschen={gewaehlt?.titel === 0 ? () => loesche(gewaehlt.signatur) : undefined}
			/>
		</div>
	{/if}
</div>

<SignaturDialog {auftrag} onclose={() => (auftrag = null)} onfertig={uebernimm} />
