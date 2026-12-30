<script>
	import { onMount } from 'svelte';
	import { druckWarteschlange } from '../../stores/druckWarteschlange.svelte.js';
	import { bestellStore } from '../../stores/bestellStore.svelte.js';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { appState, beginneBestellungenVorn } from '../../../inventur/lib/store.svelte.js';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';

	import BestellEntwurf from './BestellEntwurf.svelte';
	import BestellZusammenfassung from './BestellZusammenfassung.svelte';
	import Bestellbedarf from './Bestellbedarf.svelte';
	import Wareneingang from './Wareneingang.svelte';
	import BestellHistorie from './BestellHistorie.svelte';
	import BestelllinkHinweis from './BestelllinkHinweis.svelte';
	import Reiter from '../ui/Reiter.svelte';
	import FuerSchuelerZuruecklegen from './FuerSchuelerZuruecklegen.svelte';
	import ZurueckInsRegal from './ZurueckInsRegal.svelte';
	import KlassensatzReservierungen from './KlassensatzReservierungen.svelte';
	import AnliegenListe from './AnliegenListe.svelte';
	import { resthoehe } from '../../actions/resthoehe.js';
	import { anzahlText } from '../../utils/format.js';
	import { darfSehen, hatRecht } from '../../menue.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { rechteDesReiters } from '../etiketten/druckCenterReiter.js';
	import { BESTELLWESEN_REITER } from './bestellwesenReiter.js';

	// Die Seite geht mit jedem Recht ihrer Reiter auf (bestellwesenReiter.js). Suchen, Warenkorb und
	// Absenden laufen über Türen mit create_orders; wer nur ansehen darf, sieht den Bestellbedarf.
	const darfBestellen = $derived(hatRecht(authStore.currentUser, 'create_orders'));
	// Wer den Reiter „Buch-Etiketten“ nicht öffnen darf, landete mit dem Druck auf einer anderen Seite.
	const darfEtiketten = $derived(
		rechteDesReiters('labels').every((recht) => hatRecht(authStore.currentUser, recht))
	);

	// Die Reiter, die dieses Konto öffnen darf. Eine Zahl trägt nur ein Reiter, in dem Arbeit wartet
	// (ui/Reiter): Reservierungen und Meldungen, dieselben zählt die Seitenleiste an „Bestellungen“
	// (wartendeArbeit). Was unterwegs ist, nennt der Wareneingang selbst („n Exemplare erwartet“).
	const reiter = $derived(
		BESTELLWESEN_REITER.filter((r) => darfSehen(r, authStore.currentUser)).map((r) => ({
			...r,
			anzahl: /** @type {Record<string, number>} */ ({
				reservierungen:
					uiStore.zurueckzulegen + uiStore.zurueckzustellen + uiStore.pendingReservierungen,
				anliegen: uiStore.offeneAnliegen
			})[r.id]
		}))
	);
	// In appState, weil die Buchakte die Seite abbaut.
	const aktiv = $derived(
		reiter.some((r) => r.id === appState.bestellReiter)
			? appState.bestellReiter
			: (reiter[0]?.id ?? '')
	);

	onMount(() => {
		// Bedarf, Zulauf, Lieferanten und Konfiguration verlangen view_orders; ohne das Recht
		// meldete jeder Abruf einen 403.
		if (!hatRecht(authStore.currentUser, 'view_orders')) return;
		bestellStore.init();
		// Zusätzlich zu init(): Das Laden dort ist 60 Sekunden lang gecacht. Wer die
		// öffentliche Adresse gerade in den Einstellungen nachgetragen hat und zurückkommt,
		// stünde sonst vor einem Hinweis, der bereits erledigt ist — und würde ihn beim
		// nächsten Mal nicht mehr ernst nehmen.
		bestellStore.loadKonfiguration();
	});

	/** @param {any[]} etikettenOffen Eingebuchte Exemplare derselben Bestellungen ohne Etikett */
	async function beiWareneingang(etikettenOffen) {
		// Der Reiter bleibt, wie er ist: Oft liegt schon die nächste Lieferung daneben.
		await bestellStore.loadIncomingShipments();
		bestellStore.loadRecommendations();
		// Zaehlt das Badge am Druck-Center neu: Frisch eingebuchte Exemplare tragen noch
		// kein Etikett, die Arbeit ist also gerade dorthin gewandert. Die Zahl verlangt edit_copies
		// wie in hintergrundAbrufe; wer nur einbucht, bekaeme eine Ablehnung.
		if (hatRecht(authStore.currentUser, 'edit_copies')) uiStore.fetchOffeneEtiketten();

		// Wer gerade eingebucht hat, soll die Etiketten dieser Lieferung drucken können, ohne sie
		// zwischen tausenden offenen im Druck-Center wiederzufinden: eine Snackbar mit Aktion (M3:
		// genau eine Folgehandlung), die den Druckauftrag füllt. Sie ersetzt die Meldung davor samt
		// Knopf; deshalb zählt die Liste des Servers die früher eingebuchten der Bestellung mit.
		// Der dauerhafte Zustand („es liegen Etiketten an") steht im Badge am Druck-Center.
		const anzahl = etikettenOffen.length;
		if (anzahl > 0) {
			snackbars.addToast(
				`Eingebucht. ${anzahlText(anzahl, 'Exemplar braucht', 'Exemplare brauchen')} noch ein Etikett.`,
				'success',
				darfEtiketten
					? {
							label: 'Etiketten drucken',
							onClick: () => {
								druckWarteschlange.copies = etikettenOffen;
							}
						}
					: undefined
			);
		} else {
			snackbars.addToast('Eingebucht.', 'success');
		}
	}
</script>

<Seitenrahmen>
	<!-- Über den Reitern und nicht in einem von ihnen: Die fehlende Adresse betrifft das
	     Bestellen (Mail ohne Link) UND die Historie (Bestätigung, die nie kommt). Nur mit
	     view_orders: Ohne das Recht lädt die Seite die Konfiguration nicht, und der Hinweis
	     stammte von der vorigen Anmeldung. -->
	{#if hatRecht(authStore.currentUser, 'view_orders')}
		<BestelllinkHinweis />
	{/if}

	<!-- Reiterzeile: reine Navigation, keine Aktionen. Deshalb steht „Nachdrucken" nicht hier:
	     In M3 wechseln Reiter gleichrangige Ansichten eines Ziels, sie führen keine Aktionen
	     aus und springen nicht zu anderen Zielen. Das Nachdrucken liegt im Druck-Center und
	     trägt sein Badge dort (Seitenleiste.svelte). Ein Klick auf den offenen Reiter lässt ihn,
	     wie er ist. -->
	<Reiter
		etikett="Bereiche des Bestellwesens"
		{aktiv}
		onwahl={(id) => id !== aktiv && beginneBestellungenVorn(id)}
		klasse="shrink-0"
		{reiter}
	/>

	{#if aktiv === 'bestellungen' && !darfBestellen}
		<Bestellbedarf vorschlaege={bestellStore.recommendations} />
	{:else if aktiv === 'bestellungen'}
		{#key 'bestellungen'}
			<!-- Aufteilung wie im Warenkorb des Google Store: breit die Bestellung mit dem
			     Bestellbedarf darunter, daneben die Zusammenfassung. M3 Canonical layouts,
			     Supporting pane: der Hauptbereich „occupies the majority of the window (typically
			     about two-thirds)", der Nebenbereich daneben „Fixed (360 dp)"; ab xl 412 dp, die
			     zweite Breite, die M3 für feste Bereiche nennt. Getrennt durch die senkrechte Linie
			     wie im Reiter „Signaturen“; der Abstand entsteht aus der Polsterung beiderseits. -->
			<div class="flex flex-col gap-y-6 lg:flex-row lg:items-start">
				<div class="min-w-0 lg:flex-1 lg:pr-6">
					<BestellEntwurf />
				</div>

				<!-- Die Zusammenfassung klebt beim Scrollen und reicht bis zum unteren Rand der Seite
				     (actions/resthoehe.js): Summe und Knopf bleiben stehen, wie lang die Liste auch
				     ist, und in einem kurzen Fenster scrollt sie in sich (Gate:
				     e2e/bestellung-erreichbar.spec.js). Oben und rechts reicht sie 8 px über den
				     Inhalt, damit overflow-y-auto Fokusring und Trefferflächen am Rand nicht
				     abschneidet. -->
				<aside
					{@attach resthoehe({ haftet: true })}
					id="zusammenfassung"
					aria-label="Zusammenfassung der Bestellung"
					class="lg:sticky lg:top-0 lg:-mt-2 lg:-mr-2 lg:h-(--resthoehe) lg:w-90 lg:shrink-0 lg:overflow-y-auto lg:border-l lg:border-outline-variant lg:pt-2 lg:pr-2 lg:pl-6 xl:w-103"
				>
					<BestellZusammenfassung />
				</aside>
			</div>
		{/key}
	{/if}

	{#if aktiv === 'wareneingang'}
		<!-- Eigener Reiter statt Unteransicht hinter einem Banner. Vorher fuehrte der einzige
		     Weg hierher ueber einen Streifen ueber dem Bestellbedarf; wer ihn wegdachte, fand
		     den Wareneingang nicht mehr. Als Reiter steht er gleichrangig neben den anderen
		     Ansichten dieser Seite — und die Zahl im Badge sagt dasselbe wie der Streifen,
		     ohne die halbe Breite zu belegen. -->
		<Wareneingang incomingShipments={bestellStore.incomingShipments} onReceived={beiWareneingang} />
	{/if}

	{#if aktiv === 'historie'}
		<BestellHistorie />
	{/if}

	{#if aktiv === 'reservierungen'}
		<div class="space-y-8">
			{#if hatRecht(authStore.currentUser, 'manage_vormerkungen')}<FuerSchuelerZuruecklegen
				/><ZurueckInsRegal />{/if}
			{#if hatRecht(authStore.currentUser, 'handle_requests')}<KlassensatzReservierungen />{/if}
		</div>
	{/if}

	{#if aktiv === 'anliegen'}
		<AnliegenListe />
	{/if}
</Seitenrahmen>
