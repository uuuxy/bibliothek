<script>
	/**
	 * Die Einstellungen als Material-3-Liste mit Detailfläche, gespeichert je Kategorie: Jede
	 * schickt nur ihre eigenen Felder (internal/repository/einstellungen_patch.go), und überall gilt
	 * dieselbe Regel. Mit einem Knopf für alles bräuchte jede Sektion eine eigene Notbremse
	 * gegen das Überschreiben der anderen.
	 *
	 * Die Betriebsbereitschaft bleibt hier drin und bekommt keine eigene Route: Ohne
	 * Menüeintrag wäre /betriebsbereitschaft für jeden Angemeldeten offen. Die Berechtigungen
	 * sind ein eigener Menüpunkt, auf den die Drift-Warnung der Selbstprüfung zeigt.
	 */
	import { beginntOben } from '../../actions/beginntOben.js';
	import { apiGet } from '../../apiFetch.js';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { onMount, untrack } from 'svelte';
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import KategorieListe from './KategorieListe.svelte';
	import KategorieDetail from './KategorieDetail.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import { sichtbareKategorien } from './kategorien.js';
	import { hatRecht } from '../../menue.js';
	import { darfVerwerfen } from '../../stores/verlassenSchutz.svelte.js';

	let laedt = $state(true);
	/** @type {Record<string, any>} */
	let daten = $state({});
	// Leere Daten heißen „Vorgabewert" — bei einem Fehlschlag wird deshalb nichts
	// angezeigt, was man speichern könnte (Begründung in LadeFehler.svelte).
	let ladeFehler = $state(false);

	const kategorien = $derived(sichtbareKategorien(authStore.currentUser));
	const sichtbar = $derived(new Set(kategorien.map((k) => k.id)));

	// Die erste SICHTBARE Kategorie, nicht fest „schule": Wer nur import_students hat,
	// sieht Schule/Fristen/Mail gar nicht und stünde sonst vor einer leeren Fläche.
	let aktiv = $state('schule');
	$effect(() => {
		if (!sichtbar.has(aktiv) && kategorien.length > 0) aktiv = kategorien[0].id;
	});
	// Auf schmalen Bildschirmen zeigt die Seite entweder die Liste ODER das Detail
	// (M3 list-detail). Ab lg stehen beide nebeneinander, und dieser Schalter ist
	// bedeutungslos.
	let detailOffen = $state(false);

	// Deep-Link aus einem System-Alert: der Alert nennt die Kategorie, hier wird sie
	// aufgegriffen und zurückgesetzt (gleiche Mechanik wie requestedStudentId).
	$effect(() => {
		const wanted = uiStore.requestedSettingsTab;
		if (!wanted) return;
		if (kategorien.some((k) => k.id === wanted)) untrack(() => waehle(wanted));
		uiStore.requestedSettingsTab = null;
	});

	async function ladeEinstellungen() {
		// /api/einstellungen verlangt eines der Rechte „Schule und Ausleihregeln einstellen“ und
		// „Technik einstellen“. Ohne beide gibt es hier nichts zu laden, und keinen 403-Toast
		// für eine Seite, die nur LUSD-Import oder LMF-Aktionen zeigt.
		const konto = authStore.currentUser;
		if (!hatRecht(konto, 'manage_school_settings') && !hatRecht(konto, 'manage_settings')) return;
		try {
			daten = (await apiGet('/api/einstellungen')) ?? {};
			ladeFehler = false;
		} catch {
			// Den alten Stand NICHT wegwerfen: Nach einem gescheiterten Nachladen
			// (z. B. direkt nach dem Speichern) bleibt das Angezeigte wenigstens das
			// zuletzt Gelesene, statt zu Vorgaben zu werden.
			ladeFehler = true;
		}
	}

	// Eine andere Kategorie baut die offene ab; was darin ungespeichert ist, ginge still verloren.
	/** @param {string} id */
	async function waehle(id) {
		if (id !== aktiv && !(await darfVerwerfen())) return;
		aktiv = id;
		detailOffen = true;
	}

	async function erneutLaden() {
		laedt = true;
		await ladeEinstellungen();
		laedt = false;
	}

	onMount(erneutLaden);
</script>

<Seitenrahmen>
	{#if laedt}
		<div class="flex items-center justify-center py-20">
			<Ladekreis etikett="Einstellungen laden" size="lg" />
		</div>
	{:else if ladeFehler}
		<LadeFehler onerneut={erneutLaden} />
	{:else}
		<div class="flex w-full flex-col gap-8 lg:flex-row lg:gap-12">
			<div class={detailOffen ? 'hidden lg:block' : 'block'}>
				<KategorieListe {kategorien} {aktiv} onwahl={waehle} />
			</div>

			<div
				{@attach beginntOben(() => aktiv)}
				class="min-w-0 flex-1 {detailOffen ? 'block' : 'hidden lg:block'}"
			>
				<div class="flex h-16 items-center lg:hidden">
					<Button
						variant="symbol"
						class="-ml-1.5"
						aria-label="Alle Einstellungen"
						data-tip="Alle Einstellungen"
						onclick={() => (detailOffen = false)}
					>
						<Icon name="arrow_back" />
					</Button>
				</div>

				<KategorieDetail {aktiv} {sichtbar} {daten} onSaved={ladeEinstellungen} />
			</div>
		</div>
	{/if}
</Seitenrahmen>
