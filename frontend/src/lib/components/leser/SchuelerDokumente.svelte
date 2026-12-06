<!--
  @component
  SchuelerDokumente — Kontoauszug, Ersatzforderung und DSGVO-Auskunft.

  Kontoauszug und DSGVO-Auskunft gibt es für jeden Leser. Die Ersatzforderung gehört einem
  Kollegen nicht: Sie liest die Sicht `schueler` (internal/api/schaden/rechnung.go) und ist ein
  Schreiben an die Eltern.
-->
<script>
	import Button from '../ui/Button.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { apiFetch, leseApiFehler } from '../../apiFetch.js';
	import { zeigePdf, PDF_BLOCKIERT } from '../../utils/pdfImFenster.js';
	import Icon from '../ui/Icon.svelte';

	/**
	 * @type {{
	 *   leser: any,
	 *   kollege?: boolean,
	 *   darfAuskunft?: boolean,
	 *   kontoauszugLaedt: boolean,
	 *   rechnungLaedt: boolean,
	 *   zeigeKontoauszug: () => void,
	 *   zeigeRechnung: () => void
	 * }}
	 */
	let {
		leser,
		kollege = false,
		darfAuskunft = false,
		kontoauszugLaedt,
		rechnungLaedt,
		zeigeKontoauszug,
		zeigeRechnung
	} = $props();

	// Jeder Abruf erteilt eine Auskunft und steht im Protokoll (internal/api/leser/dsgvo_pdf.go): Ein
	// zweiter Klick vor der Antwort öffnete einen zweiten Tab und zählte eine zweite Auskunft.
	let auskunftLaedt = $state(false);

	// Warum „Ersatzforderung“ grau ist, sonst leer. Stehen alle offenen Forderungen auf einem Bescheid,
	// druckte sie keine Zeile (internal/api/schaden/rechnung.go); die Akte zählt nach derselben Regel.
	const sperrgrund = $derived.by(() => {
		if (!leser.has_open_damages)
			return 'Kein offener Schadensfall: Eine Ersatzforderung gibt es erst, wenn ein Schaden erfasst ist';
		if (leser.offene_forderungen?.ohne_bescheid === 0)
			return 'Die offenen Forderungen stehen auf einem Schadensersatz-Bescheid. Dafür gilt der Bescheid, keine Ersatzforderung.';
		return '';
	});

	async function zeigeDsgvoAuskunft() {
		if (auskunftLaedt) return;
		auskunftLaedt = true;
		try {
			const res = await zeigePdf(() => apiFetch(`/api/schueler/${leser.id}/dsgvo-auskunft/pdf`));
			if (!res) {
				snackbars.addToast(PDF_BLOCKIERT, 'warning');
			} else if (!res.ok) {
				snackbars.addToast(
					await leseApiFehler(res, 'Die Auskunft ließ sich nicht erzeugen'),
					'error'
				);
			}
		} catch (e) {
			console.error(e);
			snackbars.addToast('Netzwerkfehler beim Erzeugen der Auskunft', 'error');
		} finally {
			auskunftLaedt = false;
		}
	}
</script>

{#snippet spinner()}
	<Ladekreis size="sm" />
{/snippet}

<!-- Kontoauszug: das (einzige) Ausleih-Dokument als archivierbares Server-PDF. -->
<Button
	variant="secondary"
	onclick={zeigeKontoauszug}
	disabled={kontoauszugLaedt || !(leser.entliehene_buecher?.length > 0)}
>
	{#if kontoauszugLaedt}{@render spinner()}{:else}<Icon name="print" class="text-primary" />{/if}
	Kontoauszug
</Button>

{#if !kollege}
	<!-- Ersatzforderung: Rechnung an die Eltern über offene Schadensfälle.

     data-tip am UMSCHLAG, nicht am Knopf: Ein disabled-Element bekommt keine
     Zeigerereignisse — weder für den nativen title noch für die Blase dieses
     Projekts (tooltip.js hört delegiert auf mouseover). Die Begründung stand
     also im Code und erreichte genau in dem Zustand niemanden, in dem man sie
     braucht: wenn der Knopf grau ist und man wissen will, warum. Der Umschlag
     fängt das Ereignis ab, das der graue Knopf durchlässt. -->
	<span class="inline-flex" data-tip={sperrgrund || 'Ersatzforderung über offene Schäden drucken'}>
		<Button variant="secondary" onclick={zeigeRechnung} disabled={rechnungLaedt || !!sperrgrund}>
			{#if rechnungLaedt}{@render spinner()}{:else}<Icon name="warning" class="text-error" />{/if}
			Ersatzforderung
		</Button>
	</span>
{/if}

{#if darfAuskunft}
	<Button
		variant="secondary"
		onclick={zeigeDsgvoAuskunft}
		disabled={auskunftLaedt}
		data-tip="DSGVO-Auskunft (Art. 15) als PDF anzeigen"
	>
		{#if auskunftLaedt}{@render spinner()}{:else}<Icon
				name="verified_user"
				class="text-on-surface-variant"
			/>{/if}
		DSGVO-Auskunft
	</Button>
{/if}
