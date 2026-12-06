<!-- @component LeserLoeschenDialog — legt einen Leser in den Papierkorb. Den Namen tippt
     niemand ab: Der Schritt lässt sich im Papierkorb zurücknehmen, und Material Design sagt
     „Confirmation isn't necessary when the consequences of an action are reversible“; der
     Dialog bleibt, weil er sagt, was danach gilt: bis zu 180 Tage wiederherstellbar,
     dann endgültig gelöscht, Schüler wie Kollegium. „Bis zu", weil ein Ehemaliger schon mit
     dem Ende seiner Karenzzeit anonymisiert wird.

     Beim Kollegium fällt mit dem Eintrag der Zugang, und das Wiederherstellen bringt ihn
     nicht zurück. Der Satz steht nur, wenn es einen Zugang gibt — Praktikum und Fachbereich
     haben keinen (Migration 153), eine aus Altsoftware übernommene Lehrkraft nur ein Konto mit
     Ersatzadresse.

     Ein Ehemaliger mit Büchern oder Geräten geht wie in der Liste „Ehemalige“ nur mit dem eigenen
     Kästchen in den Papierkorb, und was er hat, wird dabei als Verlust ausgebucht
     (ehemaligeLoeschen.js, dieselbe Tür und derselbe Wortlaut). Jeder andere Leser mit Büchern
     bleibt, wie er ist. -->
<script>
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { istKollegium } from '../leser/leserArt.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { kaestchenFuerEinen, loescheEhemalige } from '../leser/ehemaligeLoeschen.js';
	import { schuelerRechte } from '../leser/schuelerRechte.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { authStore } from '../../stores/authStore.svelte.js';

	let { open = false, leser, onclose, onsuccess } = $props();

	const kollege = $derived(istKollegium({ art: leser?.art }));
	// Ob sich mit dem Konto jemand anmeldet, sagt der Server (`hat_zugang` der Akte).
	const mitZugang = $derived(!!leser?.hat_zugang);
	const anzahl = $derived(leser?.entliehene_buecher?.length ?? 0);
	const ehemalig = $derived(!!leser?.ist_abgaenger && !kollege && anzahl > 0);
	const zusatz = $derived(
		kaestchenFuerEinen(
			{
				...leser,
				ausgeliehen_count: anzahl,
				geraete_count: (leser?.entliehene_buecher ?? []).filter((a) => a.ist_geraet).length
			},
			schuelerRechte(authStore.currentUser).mitBuechernLoeschen
		)
	);
	// Was das Löschen aufhält, sagt der Dialog vorher, nach der Bedingung des Servers
	// (pruefeLeserLoeschbar): eine unbezahlte Forderung immer, Bücher außer beim Ehemaligen, der sie
	// mit dem Kästchen als Verlust ausbucht.
	const hindernis = $derived(
		leser?.has_open_damages
			? 'Löschen nicht möglich: Dieser Leser hat noch unbezahlte Forderungen'
			: anzahl > 0 && !ehemalig
				? 'Löschen nicht möglich: Dieser Leser hat noch offene Ausleihen'
				: ''
	);
	let verlust = $state(false);

	let fehler = $state('');
	let laeuft = $state(false);

	$effect(() => {
		if (open) {
			fehler = '';
			laeuft = false;
			verlust = false;
		}
	});

	const anfrage = erzeugeDialogAnfrage(() => open);
	const zeigeFehler = (/** @type {string} */ text) => (fehler = text);

	async function loescheLeser() {
		if (hindernis) {
			fehler = hindernis;
			return;
		}
		if (ehemalig) return loescheMitVerlust();
		const { id, vorname, nachname } = leser;
		fehler = '';
		laeuft = true;
		const lauf = anfrage.beginne();
		try {
			const res = await apiFetch(`/api/schueler/${id}`, { method: 'DELETE' });
			if (res.ok) {
				lauf.erfolg(`${vorname} ${nachname} liegt im Papierkorb`);
				onsuccess?.(id);
			} else {
				lauf.fehler(await leseApiFehler(res, 'Fehler beim Löschen des Schülers'), zeigeFehler);
			}
		} catch (err) {
			lauf.fehler('Netzwerkfehler beim Löschen des Schülers', zeigeFehler);
			console.error(err);
		} finally {
			laeuft = false;
		}
	}

	async function loescheMitVerlust() {
		const { id, vorname, nachname } = leser;
		fehler = '';
		laeuft = true;
		const lauf = anfrage.beginne();
		try {
			const ergebnis = await loescheEhemalige([id], true);
			if (ergebnis.geblieben.length > 0) {
				lauf.fehler(`Nicht gelöscht: ${ergebnis.geblieben[0].grund}`, zeigeFehler);
				return;
			}
			lauf.erfolg(`${vorname} ${nachname} liegt im Papierkorb`);
			onsuccess?.(id);
		} catch (err) {
			lauf.fehler(fehlertext(err), zeigeFehler);
		} finally {
			laeuft = false;
		}
	}

	function schliesse() {
		onclose?.();
	}
</script>

{#if open && leser}
	<Dialog open={true} onclose={schliesse} beschriftetDurch="loeschen-titel">
		<div class="p-6 text-on-surface text-left">
			<h3 id="loeschen-titel" class="dialog-titel flex items-center gap-2">
				<Icon name="warning" groesse={24} class="text-error" />
				<span>{kollege ? 'Kollegen löschen' : 'Schüler löschen'}</span>
			</h3>
			{#if hindernis}
				<div
					role="alert"
					class="mt-4 p-4 bg-error-container text-on-error-container rounded-2xl text-body-medium-emphasized"
				>
					{hindernis}
				</div>
				<div class="mt-6 flex justify-end">
					<Button variant="ghost" onclick={schliesse}>Schließen</Button>
				</div>
			{:else}
				<p class="mt-4 text-sm text-on-surface-variant leading-relaxed font-sans">
					<strong>{leser.vorname} {leser.nachname}</strong> kommt in den Papierkorb der Leserdatei und
					lässt sich dort bis zu 180 Tage lang wiederherstellen. Danach wird der Eintrag endgültig gelöscht.
				</p>

				{#if mitZugang}
					<p class="mt-2 text-sm text-on-surface-variant leading-relaxed font-sans">
						Der Zugang zu „Mein Portal“ erlischt dabei. Wird der Eintrag später wiederhergestellt,
						kommt er ohne Zugang zurück, den legt die Schul-E-Mail in der Akte neu an.
					</p>
				{/if}

				{#if ehemalig}
					<div class="mt-4 space-y-2 border-t border-outline-variant pt-4 text-sm">
						<p class="text-on-surface-variant">{zusatz.hinweis}</p>
						<p class="text-on-surface-variant">{zusatz.nachsatz}</p>
						<Kaestchen
							bind:checked={verlust}
							etikett={zusatz.kaestchen}
							disabled={!!zusatz.gesperrt}
							hint={zusatz.gesperrt}
						/>
					</div>
				{/if}

				{#if fehler}
					<div
						role="alert"
						class="mt-4 p-3 bg-error-container text-on-error-container rounded-xl text-body-small-emphasized"
					>
						{fehler}
					</div>
				{/if}
				<div class="mt-6 flex flex-col-reverse sm:flex-row justify-end gap-2">
					<Button variant="ghost" onclick={schliesse} class="w-full sm:w-auto">Abbrechen</Button>
					<Button
						variant="danger-solid"
						onclick={loescheLeser}
						disabled={laeuft || (ehemalig && !verlust)}
						class="w-full sm:w-auto"
					>
						{#if laeuft}Wird verarbeitet...{:else}In den Papierkorb{/if}
					</Button>
				</div>
			{/if}
		</div>
	</Dialog>
{/if}
