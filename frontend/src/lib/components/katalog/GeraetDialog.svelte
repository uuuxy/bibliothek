<!-- @component GeraetDialog — ein Gerät anlegen oder seine Angaben ändern. Die Form kommt von
     benutzer/KontoBearbeitenDialog: mehr Felder, als ui/EingabeDialog fasst. Steht nur da, solange
     es offen ist, und gehört deshalb zu einem Gerät. Der Barcode klebt am Gerät und bleibt beim
     Bearbeiten fest; die Seriennummer bleibt änderbar (geraetFormular.js). -->
<script>
	import { tick, untrack } from 'svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { scanSchutz } from '../../utils/scanErkennung.js';
	import { leeresGeraetFormular, geraetFormularAus, geraetNutzlast } from './geraetFormular.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import Dialog from '../ui/Dialog.svelte';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';

	/** geraet: das vorhandene, null legt ein neues an. ladeNeu liest die Liste dahinter.
	 * @type {{ geraet: any, onclose: () => void, ladeNeu: () => void }} */
	let { geraet: angabe, onclose, ladeNeu } = $props();
	const geraet = untrack(() => angabe);

	let formular = $state(geraet ? geraetFormularAus(geraet) : leeresGeraetFormular());
	let speichert = $state(false);
	let verlangt = $state(false);
	/** @type {HTMLFormElement | undefined} */
	let maske = $state();
	const ohneModell = $derived(!formular.modellname.trim());
	// „G-“ steht beim Anlegen schon da und ist noch keine Nummer.
	const ohneBarcode = $derived(/^(G-?)?$/i.test(formular.barcode_id.trim()));

	// „Gibt es schon“ kann meinen, was der erste Versuch angelegt hat, wenn nur seine Antwort verloren
	// ging: Nach einer Ablehnung liest die Liste beim Schließen neu.
	let abgelehnt = false;
	function schliesse() {
		onclose();
		if (abgelehnt) ladeNeu();
	}

	const anfrage = erzeugeDialogAnfrage(() => true);

	/** @param {SubmitEvent} [e] */
	async function speichere(e) {
		e?.preventDefault();
		if (speichert) return;
		verlangt = true;
		if (ohneModell || ohneBarcode) {
			await tick();
			/** @type {HTMLElement | null | undefined} */ (
				maske?.querySelector('[aria-invalid="true"]')
			)?.focus();
			return;
		}
		speichert = true;
		const lauf = anfrage.beginne();
		const nicht = geraet ? 'Nicht gespeichert' : 'Nicht angelegt';
		try {
			// Ein vorhandenes Gerät schickt nur das Geänderte (geraetFormular.js).
			const res = geraet
				? await apiClient.put(`/api/geraete/${geraet.id}`, geraetNutzlast(formular, true))
				: await apiClient.post('/api/geraete', geraetNutzlast(formular, false));
			if (!res.ok) {
				abgelehnt = true;
				lauf.scheitert(await leseApiFehler(res, 'Speichern fehlgeschlagen'), nicht, speichere);
				return;
			}
			snackbars.addToast(geraet ? 'Gerät gespeichert' : 'Gerät angelegt', 'success');
			if (lauf.nochOffen()) onclose();
			ladeNeu();
		} catch {
			lauf.scheitert('Netzwerkfehler beim Speichern', nicht, speichere);
		} finally {
			speichert = false;
		}
	}
</script>

<Dialog open={true} onclose={schliesse} size="md" beschriftetDurch="geraet-titel">
	{#snippet header()}
		<h3 id="geraet-titel" class="dialog-titel">{geraet ? 'Gerät bearbeiten' : 'Gerät anlegen'}</h3>
	{/snippet}
	<!-- Ein Scan in ein Feld hinge sich an dessen Text, und sein Enter speicherte ihn. Nur der
	     Barcode nimmt ihn an, statt des „G-“, das dort schon steht; gespeichert wird auch er erst
	     mit dem Knopf. -->
	<form bind:this={maske} onsubmit={speichere} {@attach scanSchutz()} class="space-y-4 p-6">
		<Pflichthinweis />
		<Feld
			etikett="Modellname"
			aria-required="true"
			bind:value={formular.modellname}
			placeholder="z. B. iPad 9. Gen"
			ungueltig={verlangt && ohneModell}
			hint={verlangt && ohneModell ? 'Bitte einen Modellnamen eintragen' : ''}
		/>
		<Feld
			etikett="Barcode"
			aria-required="true"
			placeholder="G-…"
			bind:value={formular.barcode_id}
			data-nimmt-scan
			disabled={geraet !== null}
			ungueltig={verlangt && ohneBarcode}
			hint={verlangt && ohneBarcode
				? 'Bitte den Barcode des Geräts eintragen oder scannen, er beginnt mit G-'
				: ''}
		/>
		<Feld etikett="Seriennummer" bind:value={formular.seriennummer} data-nimmt-scan />
		<Feld
			etikett="Zubehör"
			hint="Für die Checkliste, mit Komma getrennt"
			bind:value={formular.zubehoer}
			data-nimmt-scan="text"
			placeholder="Ladekabel, Stift, Hülle"
		/>
		<Feld etikett="Zustandsnotiz" bind:value={formular.zustand_notiz} data-nimmt-scan="text" />
		<div class="flex justify-end gap-2 pt-2">
			<Button type="button" variant="ghost" onclick={schliesse}>Abbrechen</Button>
			<Button type="submit" disabled={speichert}>
				{speichert ? 'Wird gespeichert …' : geraet ? 'Speichern' : 'Anlegen'}
			</Button>
		</div>
	</form>
</Dialog>
