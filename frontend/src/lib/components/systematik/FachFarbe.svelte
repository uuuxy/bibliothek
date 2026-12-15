<!-- @component FachFarbe — der Knopf in der Zeile eines Fachs, hinter dem die Farbe seiner
     Signaturetiketten gewählt wird: ein Menü mit einem Farbfeld je Farbe, die gewählte mit Haken.
     M3 (Menus): Slots „work best with simple content such as … Color swatches“; „Single-select
     menus can have one item selected at a time.“ Gespeichert wird nur die Farbe, nicht der Name
     (PUT /api/systematics/{id}). -->
<script>
	import { apiPut } from '../../apiFetch.js';
	import Button from '../ui/Button.svelte';
	import Icon from '../ui/Icon.svelte';
	import Menue from '../ui/Menue.svelte';
	import { ETIKETT_FARBEN } from './etikettFarben.js';

	/** @type {{ fach: { id: string, bezeichnung: string, etikett_farbe?: string },
	 *   ongeaendert: () => void }} */
	let { fach, ongeaendert } = $props();

	const etikett = $derived(`Etikettfarbe von „${fach.bezeichnung}“`);
	const eintraege = $derived([
		{ id: '', text: 'Keine Farbe', icon: 'block', gewaehlt: !fach.etikett_farbe },
		...ETIKETT_FARBEN.map((f) => ({
			id: f.wert,
			text: f.name,
			farbe: f.wert,
			gewaehlt: f.wert === fach.etikett_farbe
		}))
	]);

	/** @param {string} farbe */
	async function waehle(farbe) {
		if (farbe === (fach.etikett_farbe || '')) return;
		try {
			await apiPut(`/api/systematics/${fach.id}`, { etikett_farbe: farbe });
			ongeaendert();
		} catch {
			/* Die Meldung des Servers kam bereits, etwa „Dieses Fach gibt es nicht mehr“. */
		}
	}
</script>

<Menue {etikett} {eintraege} onwahl={waehle}>
	{#snippet ausloeser({ offen, umschalten })}
		<Button
			variant="symbol"
			size="sm"
			aria-haspopup="menu"
			aria-expanded={offen}
			aria-label={etikett}
			data-tip="Etikettfarbe"
			onclick={umschalten}
		>
			<Icon name="palette" />
		</Button>
	{/snippet}
</Menue>
