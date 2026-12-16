<script>
	/**
	 * @component SchlagwortPflegeDialog
	 * Die drei Eingaben der Schlagwort-Pflege in einem Dialog (ui/EingabeDialog): umbenennen,
	 * zusammenführen, Verweis anlegen. Welche, sagt `auftrag`; null = geschlossen.
	 *
	 * Das Ziel beim Zusammenführen wird getippt und aus den vorhandenen Wörtern vorgeschlagen
	 * (ui/VorschlagFeld); die Aktion bleibt gesperrt, bis die Eingabe ein
	 * vorhandenes anderes Wort trifft — ein neues Wort anzulegen ist Umbenennen, nicht
	 * Zusammenführen. Die Vorschläge sucht der Dialog selbst am Server, mit derselben Suche
	 * wie die Pflegeseite (schlagwortPflegeListe.svelte.js), damit er auch ein Ziel jenseits
	 * der Zeilen der Seite findet. Einen Fehler des Servers (409 „gibt es schon", Regel verletzt)
	 * nennt ein eigener Dialog mit seinem Satz und „Erneut versuchen“; dieser bleibt dann offen.
	 *
	 * Umbenennen und Zusammenführen fragen mit einem Kästchen, ob die alte Schreibweise als
	 * Verweis stehen bleibt, vorbelegt mit ja:
	 * Das hält eine Maske richtig, die dabei offen war, und wer das alte Wort gewohnt ist,
	 * landet weiter richtig. Abgewählt verschwindet es ganz, wie in der bisherigen Bibliothekssoftware. Wann das Kästchen
	 * erscheint und was der Hinweis sagt, steht in schlagwortPflege.js.
	 *
	 * @prop {{ art: 'umbenennen' | 'zusammenfuehren' | 'verweis', zeile: any } | null} auftrag
	 * @prop {() => void} onclose
	 * @prop {() => Promise<void>} onfertig - lädt die Liste neu.
	 */
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import VorschlagFeld from '../ui/VorschlagFeld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import Kaestchen from '../ui/Kaestchen.svelte';
	import { verweisWahl, dialogHinweis } from './schlagwortPflege.js';
	import { erzeugeSchlagwortPflegeListe } from './schlagwortPflegeListe.svelte.js';
	import { verbindeSaetze } from '../../utils/format.js';

	/** @type {{ auftrag: { art: 'umbenennen' | 'zusammenfuehren' | 'verweis', zeile: any } | null, onclose: () => void, onfertig: () => Promise<void> }} */
	let { auftrag, onclose, onfertig } = $props();

	// Die Wörter, die zur Eingabe passen — nur beim Zusammenführen gebraucht. Ein Verweis ist kein Ziel,
	// das Wort selbst auch nicht.
	const kandidaten = erzeugeSchlagwortPflegeListe();
	const gefunden = $derived(
		(kandidaten.liste?.zeilen ?? []).filter(
			(/** @type {any} */ z) => z.id !== auftrag?.zeile.id && !z.verweis_auf_id
		)
	);
	/** @param {Event} e */
	function sucheZiel(e) {
		if (auftrag?.art !== 'zusammenfuehren') return;
		kandidaten.suche = /** @type {HTMLInputElement} */ (e.currentTarget).value;
		kandidaten.angestossen();
	}

	$effect.pre(() => {
		if (auftrag) kandidaten.leere();
	});

	let laeuft = $state(false);
	let verlangt = $state(false);

	// Beim Öffnen vorbelegt (Umbenennen beginnt mit der alten Schreibweise), danach die
	// Eingabe; ein neuer Auftrag setzt sie zurück.
	let eingabe = $derived(auftrag?.art === 'umbenennen' ? auftrag.zeile.wort : '');

	const wort = $derived(auftrag?.zeile.wort ?? '');
	const neu = $derived(eingabe.trim());
	// Jeder neue Auftrag beginnt mit „behalten"; die Wahl gilt, solange der Dialog offen ist.
	let behalten = $derived(auftrag !== null);
	const wahl = $derived(auftrag ? verweisWahl(auftrag.art, auftrag.zeile) : false);
	const ziel = $derived(
		auftrag?.art === 'zusammenfuehren'
			? gefunden.find((z) => z.wort.toLowerCase() === neu.toLowerCase())
			: undefined
	);
	const gueltig = $derived(neu !== '' && (auftrag?.art !== 'zusammenfuehren' || Boolean(ziel)));
	// Eine unveränderte Schreibweise ist noch keine Wahl, wie ein unveränderter Preis: Der Knopf
	// bleibt gesperrt. Ein leeres Feld oder ein unbekanntes Ziel nennt beim Klick das Feld.
	// Beim Zusammenführen steht das Ziel erst mit der Antwort der Suche fest; bis dahin ist keine
	// Wahl möglich, und ein Klick fände fälschlich kein Schlagwort.
	const suchtZiel = $derived(auftrag?.art === 'zusammenfuehren' && kandidaten.sucht);
	const gesperrt = $derived(laeuft || suchtZiel || (auftrag?.art === 'umbenennen' && neu === wort));

	const texte = $derived(
		{
			umbenennen: {
				titel: `„${wort}“ umbenennen`,
				aktion: 'Umbenennen',
				label: 'Neue Schreibweise',
				leer: 'Bitte die neue Schreibweise eintragen',
				gescheitert: 'Nicht umbenannt'
			},
			zusammenfuehren: {
				titel: `„${wort}“ zusammenführen`,
				aktion: 'Zusammenführen',
				label: 'Mit Schlagwort',
				leer: 'Bitte das Schlagwort eintragen, mit dem es zusammengeführt wird',
				gescheitert: 'Nicht zusammengeführt'
			},
			verweis: {
				titel: `Verweis auf „${wort}“`,
				aktion: 'Verweis anlegen',
				label: 'Schreibweise',
				leer: 'Bitte die Schreibweise eintragen',
				gescheitert: 'Nicht angelegt'
			}
		}[auftrag?.art ?? 'umbenennen']
	);

	const hinweis = $derived(auftrag ? dialogHinweis(auftrag.art, auftrag.zeile, neu) : '');
	const fehler = $derived(
		!verlangt || gueltig
			? ''
			: neu === ''
				? texte.leer
				: suchtZiel
					? ''
					: 'Kein Schlagwort mit dieser Schreibweise, bitte eines aus der Liste wählen'
	);

	const anfrage = erzeugeDialogAnfrage(() => auftrag !== null);
	async function ausfuehren() {
		if (!auftrag || laeuft || !gueltig) return;
		// Festgehalten vor dem Warten: „Abbrechen“ nimmt den Auftrag weg, und mit ihm Ziel und Eingabe.
		const { art, zeile } = auftrag;
		const [schreibweise, zielWort, gescheitert] = [neu, ziel, texte.gescheitert];
		laeuft = true;
		const lauf = anfrage.beginne();
		// Die Antwort als Daten; eine Ablehnung hält ihren Satz für den Dialog „Nicht …“ fest.
		let abgelehnt = '';
		const daten = async (/** @type {Promise<Response>} */ antwort) => {
			const res = await antwort;
			if (res.ok) return res.json().catch(() => null);
			abgelehnt = await leseApiFehler(res, 'Fehler beim Speichern');
			throw new Error(abgelehnt);
		};
		try {
			if (art === 'umbenennen') {
				const r = await daten(
					apiClient.put(`/api/schlagworte/${zeile.id}/wort`, {
						wort: schreibweise,
						alte_als_verweis: wahl && behalten
					})
				);
				const satz = `Umbenannt in „${r?.wort ?? schreibweise}“`;
				const rest = r?.verweise ? `„${zeile.wort}“ bleibt als Verweis` : '';
				snackbars.addToast(verbindeSaetze(satz, rest), 'success');
			} else if (art === 'zusammenfuehren' && zielWort) {
				const r = await daten(
					apiClient.post(`/api/schlagworte/${zeile.id}/zusammenfuehren`, {
						ziel_id: zielWort.id,
						alte_als_verweis: behalten
					})
				);
				snackbars.addToast(
					`Zusammengeführt: ${r?.titel ?? 0} Titel ${r?.titel === 1 ? 'trägt' : 'tragen'} jetzt „${zielWort.wort}“`,
					'success'
				);
			} else {
				await daten(
					apiClient.post('/api/schlagworte/verweise', { wort: schreibweise, ziel_id: zeile.id })
				);
				snackbars.addToast(`„${schreibweise}“ verweist jetzt auf „${zeile.wort}“`, 'success');
			}
		} catch {
			lauf.scheitert(abgelehnt || 'Netzwerkfehler beim Speichern', gescheitert, ausfuehren);
			return;
		} finally {
			laeuft = false;
		}
		if (lauf.nochOffen()) onclose();
		await onfertig();
	}
</script>

<EingabeDialog
	open={auftrag !== null}
	titel={texte.titel}
	aktion={texte.aktion}
	{gueltig}
	{gesperrt}
	bind:verlangt
	{onclose}
	onbestaetigen={ausfuehren}
>
	<Pflichthinweis />
	<VorschlagFeld
		etikett={texte.label}
		aria-required="true"
		bind:value={eingabe}
		ungueltig={fehler !== ''}
		hint={fehler || hinweis}
		vorschlaege={auftrag?.art === 'zusammenfuehren'
			? gefunden.map((z) => ({ wert: z.wort, zusatz: `${z.titel} Titel` }))
			: []}
		oninput={sucheZiel}
	/>
	{#if wahl}
		<Kaestchen bind:checked={behalten} etikett="„{wort}“ als Verweis behalten" />
	{/if}
</EingabeDialog>
