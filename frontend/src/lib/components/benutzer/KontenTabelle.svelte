<script>
	import Icon from '../ui/Icon.svelte';
	import Ladekreis from '../ui/Ladekreis.svelte';
	import Button from '../ui/Button.svelte';
	import StatusChip from '../ui/StatusChip.svelte';
	import SuchZustand from '../ui/SuchZustand.svelte';
	import Tabelle from '../ui/Tabelle.svelte';
	import TabelleSortierKopf, { naechsteSortierung } from '../ui/TabelleSortierKopf.svelte';
	import LadeFehler from '../ui/LadeFehler.svelte';
	import { fokusAuffangen } from '../ui/fokusAuffangen.svelte.js';
	import { rollenName, istAdmin } from './benutzerRollen.js';
	import { authStore } from '../../stores/authStore.svelte.js';
	import { ORDNUNG } from '../../utils/listenDruck.js';
	import { passtZurSuche } from '../../utils/suchnorm.js';

	/**
	 * @typedef {Object} Props
	 * @property {boolean} laedt
	 * @property {any[]} konten
	 * @property {string} [suchtext]
	 * @property {string} [ladefehler] der Grund, wenn die Konten nicht kamen
	 * @property {() => void} [ladeKonten]
	 * @property {(user: any) => void} oeffneKonto
	 * @property {(user: any) => void} frageLoeschen
	 */
	/** @type {Props} */
	let {
		laedt,
		konten,
		suchtext = '',
		ladefehler = '',
		ladeKonten,
		oeffneKonto,
		frageLoeschen
	} = $props();

	// Dieselbe Regel wie an der Theke: Akzente, Bindestriche und die Reihenfolge zählen nicht. Die
	// Rolle mit dem Namen, den die Tabelle zeigt („Administrator“, nicht „admin“).
	let gefiltert = $derived(
		konten.filter((u) =>
			passtZurSuche(suchtext, u.vorname, u.nachname, u.email, u.barcode_id, rollenName(u.rolle))
		)
	);

	// Das Konto eines Administrators bearbeitet und löscht nur ein Administrator (admin_schutz.go);
	// die Knöpfe stehen dann abgeschaltet da, mit dem Satz des Servers.
	const NUR_ADMIN = 'Das Konto eines Administrators bearbeitet nur ein Administrator';
	/** @param {any} konto */
	const nurAdmin = (konto) => istAdmin(konto) && !istAdmin(authStore.currentUser);

	/** Welcher Server das Passwort prüft. @param {any} konto */
	const anmeldung = (konto) => (konto.anmeldeverfahren === 'ldap' ? 'LDAP' : 'IMAP');

	/**
	 * Wer sich selbst angemeldet hat, wartet auf Freischaltung: kein bewusst abgeschaltetes Konto.
	 * @param {any} konto
	 * @returns {{ text: string, ton?: string }}
	 */
	function stand(konto) {
		if (konto.aktiv) return { text: 'Aktiv', ton: 'erfolg' };
		if (konto.zugang_beantragt_am) return { text: 'Zugang beantragt', ton: 'warten' };
		return { text: 'Inaktiv' };
	}

	// Die übrigen Spalten ordnen nach dem Wort, das in ihnen steht.
	/** @type {Record<string, (konto: any) => string>} */
	const WORT = { anmeldung, rolle: (k) => rollenName(k.rolle), status: (k) => stand(k).text };

	// Der Server schickt die Konten nach dem Nachnamen geordnet (KontoAbfragen.LadeAlle). Wer dasselbe
	// Wort trägt, behält diese Reihenfolge, auch nach dem Umdrehen, wie in der Leserdatei.
	let sortierung = $state.raw({ spalte: 'name', absteigend: false });
	const geordnet = $derived.by(() => {
		const { spalte, absteigend } = sortierung;
		if (spalte === 'name') return absteigend ? [...gefiltert].reverse() : gefiltert;
		const richtung = absteigend ? -1 : 1;
		return [...gefiltert].sort(
			(a, b) => richtung * ORDNUNG.compare(WORT[spalte](a), WORT[spalte](b))
		);
	});
	/** @param {string} spalte */
	const onsortiere = (spalte) => (sortierung = naechsteSortierung(sortierung, spalte));

	/** @type {HTMLElement | undefined} */
	let liste = $state();
	// Löschen nimmt die Zeile aus der Liste, auf deren Knopf der Fokus steht.
	fokusAuffangen(
		() => konten,
		() => liste
	);
</script>

{#if laedt}
	<div class="flex justify-center py-16">
		<Ladekreis etikett="Benutzerkonten laden" size="lg" />
	</div>
{:else if ladefehler}
	<!-- Nicht „Keine Benutzer gefunden": Die Konten kamen nicht. -->
	<LadeFehler titel="Benutzerkonten nicht geladen" text={ladefehler} onerneut={ladeKonten} />
{:else if gefiltert.length === 0}
	<SuchZustand symbol="search" titel="Keine Benutzer gefunden" />
{:else}
	<div bind:this={liste} class="overflow-x-auto">
		<Tabelle beschriftung="Benutzerkonten">
			<thead>
				<tr>
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="name" text="Name" />
					<th>E-Mail</th>
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="anmeldung" text="Anmeldung" />
					<th>Ausweisnummer</th>
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="rolle" text="Rolle" />
					<TabelleSortierKopf {sortierung} {onsortiere} spalte="status" text="Status" />
					<th class="w-px text-right whitespace-nowrap">Aktionen</th>
				</tr>
			</thead>
			<tbody class="font-medium">
				{#each geordnet as user (user.id)}
					<!-- Das eigene Konto löscht niemand; der Server lehnt es ab, der Knopf sagt es vorher. -->
					{const eigenes = $derived(user.id === authStore.currentUser?.user_id)}
					{const gesperrt = $derived(nurAdmin(user))}
					<tr>
						<!-- Name und Adresse geben nach, notfalls mitten im Wort: Sonst schöbe ein langer
						     Nachname oder eine Adresse die Knöpfe aus dem Fenster. -->
						<td class="min-w-32 wrap-anywhere">
							<span class="text-body-medium-emphasized">{user.vorname} {user.nachname}</span>
						</td>
						<td class="min-w-32 wrap-anywhere">{user.email}</td>
						<!-- Eine Eigenschaft, kein Zustand, deshalb ohne Abzeichen. -->
						<td>{anmeldung(user)}</td>
						<td class="whitespace-nowrap">
							{#if user.barcode_id}
								<span class="font-mono">{user.barcode_id}</span>
							{:else}
								<span class="text-on-surface-variant italic">Keine</span>
							{/if}
						</td>
						<!-- Ein Abzeichen für jede Rolle: Grün und Gelb heißen im Programm „in Ordnung"
						     und „Achtung", eine Farbe je Rolle sagte hier nichts davon. -->
						<td><StatusChip text={rollenName(user.rolle)} /></td>
						<td class="whitespace-nowrap"><StatusChip {...stand(user)} /></td>
						<!-- Symbolknöpfe mit Sprechblase wie in den Zeilen von Gmail und Drive; 16 px Abstand,
						     damit sich die Trefferflächen nicht berühren. -->
						<td class="text-right whitespace-nowrap">
							<div class="inline-flex items-center gap-4">
								<Button
									variant="symbol"
									size="sm"
									onclick={() => oeffneKonto(user)}
									disabled={gesperrt}
									data-tip={gesperrt ? NUR_ADMIN : 'Bearbeiten'}
									aria-label="{user.vorname} {user.nachname} bearbeiten"
								>
									<Icon name="edit" />
								</Button>
								<Button
									variant="symbol"
									size="sm"
									loeschen
									onclick={() => frageLoeschen(user)}
									disabled={eigenes || gesperrt}
									data-tip={eigenes
										? 'Das eigene Konto lässt sich nicht löschen'
										: gesperrt
											? NUR_ADMIN
											: 'Löschen'}
									aria-label="{user.vorname} {user.nachname} löschen"
								>
									<Icon name="delete" />
								</Button>
							</div>
						</td>
					</tr>
				{/each}
			</tbody>
		</Tabelle>
	</div>
{/if}
