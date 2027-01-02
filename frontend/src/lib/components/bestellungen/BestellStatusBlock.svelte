<script>
	// Der Bestätigungs-Zustand einer Bestellung in der aufgeklappten Zeile.
	//
	// Aufbau nach Material 3: EIN Zustand, EINE Hauptaussage, EINE Hauptaktion. Der
	// bestätigte Fall ist ein getönter Container (success) — er meldet ein Ergebnis und
	// braucht keinen Knopf. Der offene Fall nennt zuerst, worauf gewartet wird, dann die
	// Aktion; der manuelle Nachtrag steht darunter als ruhige zweite Ebene, weil er nur
	// noch Rückfallebene ist, seit der Lieferant selbst bestätigen kann.
	import { apiPut } from '../../apiFetch.js';
	import { kopiere } from '../../utils/zwischenablage.js';
	import Button from '../ui/Button.svelte';
	import Feld from '../ui/Feld.svelte';
	import { fokusAuffangen } from '../ui/fokusAuffangen.svelte.js';
	import Icon from '../ui/Icon.svelte';
	import { formatDatum, verbindeSaetze } from '../../utils/format.js';

	let { b, darfAendern, onAktualisieren } = $props();

	/** @type {HTMLElement | undefined} */
	let warteKasten = $state();
	/** @type {HTMLElement | undefined} */
	let quittung = $state();
	// Die Quittung tritt an die Stelle des Kastens, also auch an die Stelle des Fokus.
	fokusAuffangen(
		() => b.bestaetigt_am,
		() => warteKasten,
		() => quittung
	);

	let laeuft = $state(false);
	// Der Link ist nur EINMAL sichtbar: In der Datenbank steht bloß sein Hash, damit ein
	// Datenbank-Auszug keine benutzbaren Links enthält. Wer ihn verliert, erzeugt einen
	// neuen — der alte stirbt dabei.
	let neuerLink = $state('');
	let neuerLinkBis = $state('');
	let kopiert = $state(false);

	// Zusatzzeile als EIN String: Aneinandergereihte {#if}-Blöcke verlieren im Markup ihre
	// Leerzeichen — im Browser stand „05. August 2026· über den Link".
	let quittungsdetails = $derived(
		[
			b.bestaetigt_am ? formatDatum(b.bestaetigt_am) : null,
			b.bestaetigt_durch === 'lieferant' ? 'über den zugeschickten Link' : null,
			b.etiketten_groesse
				? b.etiketten_groesse === 'gross'
					? 'große Etiketten'
					: 'kleine Etiketten'
				: null
		]
			.filter(Boolean)
			.join(' · ')
	);

	// Ist die Bestellmail nicht rausgegangen, hat der Händler auch den Link darin nicht, auch
	// wenn er auf anderem Weg geliefert hat und der Hinweis zur Mail deshalb fehlt. Ohne
	// öffentliche Adresse geht sie ohne ihn hinaus.
	let linkSatz = $derived.by(() => {
		if (b.link_nicht_erhalten) {
			return `Der Händler hat den Bestätigungs-Link nicht erhalten: Die Bestellmail ${b.per_mail_hinaus ? 'ging ohne ihn hinaus' : 'ist nicht rausgegangen'}`;
		}
		if (!b.link_aktiv) return 'Für diese Bestellung ist kein gültiger Link unterwegs';
		const frist = b.link_gueltig_bis ? ` bis zum ${formatDatum(b.link_gueltig_bis)}` : '';
		return `Der Bestätigungs-Link gilt${frist}. Sobald der Händler dort bestätigt, erscheint es hier von selbst.`;
	});

	async function linkErzeugen() {
		laeuft = true;
		try {
			const res = await apiPut(`/api/bestellungen/${b.id}/bestaetigungs-link`, {});
			neuerLink = res?.link || '';
			neuerLinkBis = res?.gueltig_bis || '';
			kopiert = false;
			await onAktualisieren();
		} catch {
			// Fehlermeldung kommt als Toast aus apiFetch (z. B. fehlende öffentliche Adresse).
		} finally {
			laeuft = false;
		}
	}

	async function kopieren() {
		kopiert = await kopiere(neuerLink, 'Link bitte von Hand markieren');
	}

	/** @param {'klein'|'gross'} groesse */
	async function nachtragen(groesse) {
		// Festgehalten vor dem Sperren: In allen Browsern nimmt die Sperre dem Knopf den Fokus.
		const fokusImKasten = warteKasten?.contains(document.activeElement);
		laeuft = true;
		try {
			await apiPut(`/api/bestellungen/${b.id}/bestaetigen`, { etiketten_groesse: groesse });
		} finally {
			// Immer neu laden, auch nach einem 409: Dann hat der Lieferant selbst oder ein
			// anderer Arbeitsplatz parallel bestätigt, und die Zeile zeigte sonst weiter
			// „offen" mit toten Knöpfen.
			await onAktualisieren();
			laeuft = false;
			if (fokusImKasten) quittung?.focus();
		}
	}
</script>

<!-- Die Quittung erscheint auch ohne Zutun, wenn der Händler bestätigt. Die Region steht deshalb
     schon vorher da, sonst liest ein Bildschirmleser sie nicht vor. -->
<div role="status" class="mb-3">
	{#if b.bestaetigt_am}
		<!-- Getönter Container statt Kasten mit Rahmen: In M3 trägt ein erledigter Zustand
		     Fläche, keine Umrandung. -->
		<div
			bind:this={quittung}
			tabindex="-1"
			class="flex items-start gap-3 rounded-xl bg-success-container px-4 py-3 text-on-success-container"
		>
			<Icon name="check_circle" class="mt-0.5" />
			<div>
				<p class="text-body-medium-emphasized">
					{b.bestaetigt_durch === 'lieferant'
						? 'Der Lieferant hat die Bestellung bestätigt'
						: 'Bestätigung in der Bibliothek nachgetragen'}
				</p>
				<p class="mt-0.5 text-xs">{quittungsdetails}</p>
			</div>
		</div>
	{/if}
</div>
{#if !b.bestaetigt_am}
	<div
		bind:this={warteKasten}
		class="mb-3 rounded-xl border border-outline-variant bg-surface-container-lowest"
	>
		<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
			<div class="flex items-start gap-3">
				<Icon name="schedule" class="mt-0.5 text-warning" />
				<div>
					<!-- Ohne den Link kann der Händler nichts bestätigen, worauf man warten könnte. -->
					<p class="text-body-medium-emphasized text-on-surface">
						{b.link_nicht_erhalten ? 'Noch nicht bestätigt' : 'Warten auf den Händler'}
					</p>
					<p class="mt-0.5 text-xs text-on-surface-variant">{linkSatz}</p>
				</div>
			</div>
			{#if darfAendern}
				<Button variant="secondary" size="sm" disabled={laeuft} onclick={linkErzeugen}>
					{b.link_aktiv ? 'Neuen Link erzeugen' : 'Link erzeugen'}
				</Button>
			{/if}
		</div>

		{#if neuerLink}
			<div class="mx-4 mb-3 rounded-lg bg-primary-container px-3 py-2.5 text-on-primary-container">
				<p class="text-xs font-medium">
					{verbindeSaetze(
						'Der Link ist nur jetzt sichtbar und wird nicht gespeichert',
						'Ein früherer ist ab sofort ungültig',
						neuerLinkBis && `Gültig bis zum ${formatDatum(neuerLinkBis)}`
					)}
				</p>
				<div class="mt-1.5 flex items-center gap-2">
					<Feld readonly value={neuerLink} aria-label="Bestätigungs-Link" feld="font-mono" />
					<Button variant="secondary" size="sm" onclick={kopieren}>
						{#if kopiert}<Icon name="check" groesse={18} />{:else}<Icon
								name="content_copy"
								groesse={18}
							/>{/if}
						{kopiert ? 'Kopiert' : 'Kopieren'}
					</Button>
				</div>
			</div>
		{/if}

		<!-- Zweite Ebene, bewusst leiser: Seit der Lieferant selbst bestätigt, ist der
		     Nachtrag nur noch für den Sonderfall da (telefonische Zusage). -->
		{#if darfAendern}
			<div
				class="flex flex-wrap items-center justify-between gap-2 border-t border-outline-variant px-4 py-2"
			>
				<span class="text-xs text-on-surface-variant">
					Hat der Händler anders zugesagt? Hier nachtragen:
				</span>
				<div class="flex flex-wrap items-center gap-1">
					<Button variant="ghost" size="sm" disabled={laeuft} onclick={() => nachtragen('klein')}>
						Kleine Etiketten
					</Button>
					<Button variant="ghost" size="sm" disabled={laeuft} onclick={() => nachtragen('gross')}>
						Große Etiketten
					</Button>
				</div>
			</div>
		{/if}
	</div>
{/if}
