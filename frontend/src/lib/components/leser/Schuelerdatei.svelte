<script>
	import { onMount } from 'svelte';
	import { uiStore } from '../../stores/uiStore.svelte.js';
	import Leserakte from '../leserakte/Leserakte.svelte';
	import { ladeAkteBeiAenderung } from '../leserakte/leserakteLive.js';
	import LeserBearbeiten from '../leserakte/LeserBearbeiten.svelte';
	import EhemaligeListe from './EhemaligeListe.svelte';
	import AktiveLeserListe from './AktiveLeserListe.svelte';
	import Papierkorb from './Papierkorb.svelte';
	import SchuelerdateiLeiste from './SchuelerdateiLeiste.svelte';
	import Seitenrahmen from '../layout/Seitenrahmen.svelte';
	import AuswahlLeiste from '../ui/AuswahlLeiste.svelte';
	import AusweisDruckSteuerung from './AusweisDruckSteuerung.svelte';
	import AusweisStapeldruck from './AusweisStapeldruck.svelte';
	import { erzeugeAusweisdruck, mitAusweisnummer } from './ausweisdruck.svelte.js';
	import { erzeugeSchuelerSuche } from './schuelerSuche.svelte.js';
	import { erzeugeLeserAuswahl } from './leserAuswahl.svelte.js';
	import Reiter from '../ui/Reiter.svelte';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { schuelerRechte } from './schuelerRechte.js';
	import { schuelerdateiReiter } from './schuelerdateiReiter.js';
	import VielleichtDoppelt from './VielleichtDoppelt.svelte';
	import { erzeugeVielleichtDoppelt } from './vielleichtDoppelt.svelte.js';
	import { rollstandBehalten } from '../ui/rollstandBehalten.svelte.js';

	const rechte = $derived(schuelerRechte(authStore.currentUser));
	const doppelt = erzeugeVielleichtDoppelt(() => rechte.zusammenfuehren);
	const reiterListe = $derived(schuelerdateiReiter(rechte, doppelt.paare.length));

	let wahl = $state('active');
	// Ein Reiter, der nicht dasteht, zeigt auch nichts: Das Recht kann beim Entsperren fehlen.
	const aktiverReiter = $derived(reiterListe.some((r) => r.id === wahl) ? wahl : 'active');

	let geoeffneterLeser = $state(/** @type {any} */ (null));
	let leserakte = $state(/** @type {any} */ (null));
	// Was an der Theke oder im Mahnwesen geschieht, zeigt sich in der hier offenen Akte sofort.
	onMount(() =>
		ladeAkteBeiAenderung(
			() => geoeffneterLeser?.id,
			() => leserakte?.ladeNeu({ still: true })
		)
	);

	// „Leser anlegen“ öffnet die Seite „Stammdaten bearbeiten“ leer (LeserBearbeiten ohne Leser);
	// nach dem Speichern steht die Akte des neuen Lesers da.
	let neuerLeser = $state(false);
	rollstandBehalten(() => geoeffneterLeser || neuerLeser);

	// Markierung für den Ausweis-Stapeldruck (leserAuswahl.svelte.js, Größen-Ratsche).
	const gewaehlt = erzeugeLeserAuswahl(() => suche.schueler);

	// Suche und Liste: schuelerSuche.svelte.js (Größen-Ratsche); die erste Ladung stößt es selbst an.
	const suche = erzeugeSchuelerSuche();
	// Das Suchwort der Ehemaligen steht hier, weil die Akte ihre Liste abbaut.
	let ehemaligeSuche = $state('');

	/** Selbst gesucht und angeklickt = Datenpflege-Absicht: Profil öffnet Stammdaten. @param {any} s */
	function oeffneStammdaten(s) {
		profilReiter = 'stammdaten';
		geoeffneterLeser = s;
	}

	function schliesseAkte() {
		// Aus Mahnwesen oder Abgängern aufgegangen: zurück in diese Liste, an dieselbe Stelle.
		if (uiStore.leserakteAus) {
			uiStore.activeTab = uiStore.leserakteAus;
			return;
		}
		geoeffneterLeser = null;
		suche.lade({ still: true });
		doppelt.lade();
		profilReiter = 'stammdaten';
	}

	// Ausweiskarten oder Klebeetiketten — die Entscheidung steht im zentral
	// gespeicherten Design, die Wege dahinter sind grundverschieden (ausweisdruck.svelte.js).
	const druck = erzeugeAusweisdruck();

	// Reiter nach Absicht (siehe Leserakte): Wer hier selbst gesucht hat, will
	// Stammdaten — Elternkontakt, Adressabgleich, Abgangsjahr. Wer aus Mahnwesen oder
	// Abgängern kommt, fragt nach Büchern oder nach dem Geld und nennt seinen Reiter selbst.
	let profilReiter = $state(/** @type {'ausleihen'|'gebuehren'|'stammdaten'} */ ('stammdaten'));

	// Öffnet ein Profil, das aus einer anderen Ansicht (Mahnwesen/Abgänger) angefordert
	// wurde: ID einmalig abgreifen, Request sofort zurücksetzen (kein Wiederöffnen), dann
	// per { id } laden — Leserakte holt den Rest selbst über GET /api/schueler/{id}.
	$effect(() => {
		const id = uiStore.requestedStudentId;
		if (!id) return;
		profilReiter = uiStore.requestedStudentReiter ?? 'ausleihen';
		uiStore.requestedStudentId = null;
		uiStore.requestedStudentReiter = null;
		geoeffneterLeser = { id };
	});
</script>

<div class="w-full h-full flex flex-col text-on-surface">
	{#if neuerLeser}
		<div class="animate-fade-in flex-1 overflow-y-auto">
			<LeserBearbeiten
				leser={null}
				onClose={() => (neuerLeser = false)}
				onSave={(id) => {
					neuerLeser = false;
					profilReiter = 'stammdaten';
					geoeffneterLeser = { id };
				}}
			/>
		</div>
	{:else if geoeffneterLeser}
		<div class="animate-fade-in flex-1 overflow-y-auto">
			<Leserakte
				bind:this={leserakte}
				leser={geoeffneterLeser}
				startReiter={profilReiter}
				onMerged={(id) => (geoeffneterLeser = { id })}
				onDeselect={schliesseAkte}
			/>
		</div>
	{:else}
		<Seitenrahmen>
			<Reiter
				etikett="Leserdatei"
				reiter={reiterListe}
				aktiv={aktiverReiter}
				onwahl={gewaehlt.leereUnd((id) => (wahl = id))}
			/>

			{#if aktiverReiter === 'active'}
				<div class="w-full no-print animate-fade-in">
					<SchuelerdateiLeiste
						bind:suche={suche.suchtext}
						bind:jahrgang={suche.jahrgang}
						jahrgaenge={suche.jahrgaenge}
						jahrgaengeFehler={suche.jahrgaengeFehler}
						darfAnlegen={rechte.anlegen}
						trefferzahl={suche.schueler.length}
						suchend={suche.suchend}
						gekuerzt={suche.gekuerzt}
						onsearch={gewaehlt.leereUnd(suche.angestossen)}
						oncreate={() => (neuerLeser = true)}
					/>

					<div class="mt-6">
						<AktiveLeserListe
							leserListe={suche.schueler}
							laedt={suche.beschaeftigt}
							ladefehler={suche.ladefehler}
							onErneut={() => suche.lade()}
							auswahl={gewaehlt.auswahl}
							onToggle={gewaehlt.umschalten}
							onToggleAlle={gewaehlt.alleUmschalten}
							onSelectStudent={oeffneStammdaten}
							sortierung={suche.sortierung}
							onsortiere={suche.sortiere}
						/>
					</div>

					<!-- Letztes Kind der Spalte: Die Leiste klebt unten unter ihrer Liste. -->
					{#if gewaehlt.markierte.length > 0}
						<AuswahlLeiste
							satz="{gewaehlt.markierte.length} ausgewählt"
							beschriftung="Aktionen für die ausgewählten Leser"
							onleeren={gewaehlt.leeren}
						>
							<AusweisDruckSteuerung
								ohneDatum={gewaehlt.ohneDatum}
								etikettModus={druck.etikettModus}
								maxPosition={druck.maxPosition}
								bind:startPosition={druck.startPosition}
								onDrucken={async () => {
									// Wie nach jedem Druck einer Auswahl (druckAuswahl.svelte.js): danach nichts markiert.
									if (await druck.drucke(gewaehlt.markierte)) gewaehlt.leeren();
								}}
							/>
						</AuswahlLeiste>
					{/if}
				</div>
			{:else if aktiverReiter === 'graduates'}
				<EhemaligeListe bind:suche={ehemaligeSuche} onSelect={oeffneStammdaten} {rechte} />
			{:else if aktiverReiter === 'doppelt'}
				<VielleichtDoppelt {doppelt} onZusammengefuehrt={() => suche.lade()} />
			{:else if aktiverReiter === 'deleted'}
				<div class="w-full animate-fade-in space-y-6">
					<Papierkorb
						darfEndgueltigLoeschen={rechte.endgueltigLoeschen}
						onRestoreSuccess={() => suche.lade()}
					/>
				</div>
			{/if}
		</Seitenrahmen>
	{/if}
</div>

<!-- Außerhalb des .no-print-Wrappers, sonst blendet die Druck-CSS die Fläche aus (wie die
     Ausweiskarte im Profil). Nur mit Markierung, sonst hinge ein unsichtbarer Kartensatz im DOM;
     im Etikettenmodus nie: Der Bogen kommt als PDF, jede Karte zöge sonst ein Barcode-Bild. -->
{#if gewaehlt.markierte.length > 0 && !druck.etikettModus}
	<AusweisStapeldruck leserListe={mitAusweisnummer(gewaehlt.markierte)} />
{/if}
