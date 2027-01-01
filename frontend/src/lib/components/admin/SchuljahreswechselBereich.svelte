<script>
	import LusdImport from '../leser/LusdImport.svelte';
	import Schuljahreswechsel from '../leser/Schuljahreswechsel.svelte';
	import SommerferienKategorie from '../einstellungen/kategorien/SommerferienKategorie.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { hatRecht } from '../../menue.js';

	/** @type {{ daten: Record<string, any>, onSaved?: () => void | Promise<void> }} */
	let { daten, onSaved } = $props();

	// Drei Werkzeuge, drei Rechte — jedes folgt seiner Route:
	//   LUSD-Abgleich  POST /api/lusd/preview|import  → import_students
	//   Versetzung     POST /api/students/promote     → promote_students
	//   Sommerferien   PUT  /api/einstellungen        → manage_school_settings
	// Wer nur eines davon hat, sieht nur dieses; die Kategorie „LUSD & Versetzung"
	// selbst öffnet sich mit einem der Rechte (kategorien.js).
	const darfLusd = $derived(hatRecht(authStore.currentUser, 'import_students'));
	const darfVersetzen = $derived(hatRecht(authStore.currentUser, 'promote_students'));
	const darfEinstellen = $derived(hatRecht(authStore.currentUser, 'manage_school_settings'));
	// Die Karenz der Abgänger, auf die die LUSD-Vorschau zeigt, steht unter „Datenschutz & Sitzung“.
	const darfKarenz = $derived(hatRecht(authStore.currentUser, 'manage_settings'));
	// Findet der Import zu einer Lehrkraft kein Konto, trägt man sie unter „Klassenleitungen“ nach.
	const darfZuordnen = $derived(hatRecht(authStore.currentUser, 'assign_class_teachers'));
</script>

{#if darfLusd || darfVersetzen || darfEinstellen}
	<!-- Inhalt der Einstellungs-Kategorie „LUSD & Versetzung"; Titel und Beitext kommen
	     vom KategorieRahmen. divide-y zieht die Linie unter den Abschnitt, nicht über den
	     nächsten: Der Abstand davor ist deshalb sein Innenabstand, ein Außenabstand des
	     nächsten ließe seinen letzten Knopf auf der Linie stehen. -->
	<div class="divide-y divide-outline-variant [&>*+*]:pt-8 [&>*:not(:last-child)]:pb-8">
		{#if darfLusd}
			<LusdImport {darfKarenz} {darfZuordnen} />
		{/if}

		{#if darfVersetzen}
			<Schuljahreswechsel />
		{/if}

		{#if darfEinstellen}
			<SommerferienKategorie {daten} {onSaved} />
		{/if}
	</div>
{/if}
