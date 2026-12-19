<!-- @component EhemaligKnopf — stellt einen Kollegen, der die Schule verlassen hat, unter
     „Ehemalige“ und holt ihn zurück. Nur am Kollegium: Schüler stellt der LUSD-Import um.

     Ohne Rückfrage, weil sich der Schritt zurücknehmen lässt: Die Meldung bietet „Rückgängig“ an
     (M3, Snackbar: „To allow users to amend choices, display an "Undo" action“), danach steht
     „Wieder aktiv setzen“ an derselben Stelle.

     Mit dem Markieren endet der Zugang zu „Mein Portal“. Wer Zugänge nicht verwalten darf, sieht
     den Knopf abgeschaltet und den Grund darunter, wie beim Löschen (LeserGefahrenzone). -->
<script>
	import Icon from '../ui/Icon.svelte';
	import Button from '../ui/Button.svelte';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { fehlertext } from '../../utils/fehlertext.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { schuelerRechte } from './schuelerRechte.js';

	/** @type {{ leser: any }} */
	let { leser = $bindable() } = $props();

	const ehemalig = $derived(!!leser.ist_abgaenger);
	const gesperrt = $derived(
		!!leser.hat_zugang && !schuelerRechte(authStore.currentUser).ehemaligMitZugang
	);

	// „Rückgängig“ gibt es, solange die Akte offen ist: Danach änderte es jemanden, der nicht mehr zu
	// sehen ist, und die Liste an ihrer Stelle zeigte weiter den Stand davor.
	let offen = true;
	let meldung = -1;
	$effect(() => () => {
		offen = false;
		snackbars.removeToast(meldung);
	});

	let laeuft = false;

	/**
	 * @param {any} person
	 * @param {boolean} neu ob sie danach unter „Ehemalige“ steht
	 */
	async function stelleUm(person, neu) {
		if (laeuft) return;
		laeuft = true;
		try {
			const res = await apiClient.patch(`/api/schueler/${person.id}`, { ist_abgaenger: neu });
			if (!res.ok) throw new Error(await leseApiFehler(res, 'Fehler beim Speichern'));
			const { ist_abgaenger, abgaenger_jahr, zugang_umgestellt } = await res.json();
			if (leser?.id === person.id) Object.assign(leser, { ist_abgaenger, abgaenger_jahr });
			const name = `${person.vorname} ${person.nachname}`;
			if (neu) {
				const zugang = zugang_umgestellt ? ' und kann sich nicht mehr anmelden' : '';
				const zurueck = { label: 'Rückgängig', onClick: () => stelleUm(person, false) };
				snackbars.addToast(
					`${name} steht jetzt unter „Ehemalige“${zugang}`,
					'success',
					offen ? zurueck : undefined
				);
				meldung = snackbars.toasts[0].id;
			} else {
				const zugang = zugang_umgestellt ? ' und kann sich wieder anmelden' : '';
				snackbars.addToast(`${name} steht wieder unter „Aktive Leser“${zugang}`, 'success');
			}
		} catch (e) {
			snackbars.addToast(fehlertext(e), 'error');
		} finally {
			laeuft = false;
		}
	}
</script>

<!-- Nach dem Klick kehrt der Knopf seine Wirkung um, der zweite Klick eines Doppelklicks nähme das
     Markieren zurück: detail zählt die Klicks in Folge, die Tastatur liefert 0. -->
<Button
	variant="secondary"
	class="w-full sm:w-auto"
	onclick={(/** @type {MouseEvent} */ e) => e.detail < 2 && stelleUm(leser, !ehemalig)}
	disabled={gesperrt}
>
	{#if ehemalig}
		<Icon name="undo" /> Wieder aktiv setzen
	{:else}
		<Icon name="archive" /> Als ehemalig markieren
	{/if}
</Button>
{#if gesperrt}
	<p class="text-sm text-on-surface-variant">
		Diese Person hat einen Zugang zu „Mein Portal“; ihn schließt und öffnet nur, wer „Benutzer &amp;
		Rechte verwalten“ darf
	</p>
{/if}
