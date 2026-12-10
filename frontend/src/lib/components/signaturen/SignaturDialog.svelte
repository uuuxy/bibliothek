<!-- @component SignaturDialog — eine Signatur anlegen oder benennen (ui/EingabeDialog). Welches von
     beiden, sagt `auftrag`; null = geschlossen. Das Kürzel einer vorhandenen lässt sich nicht ändern:
     Es klebt als Etikett an den Büchern.

     Angelegt wird, wo man die Signatur braucht, im Feld am Buch (SignaturWahl) und in der Liste. -->
<script>
	import EingabeDialog from '../ui/EingabeDialog.svelte';
	import Feld from '../ui/Feld.svelte';
	import Pflichthinweis from '../ui/Pflichthinweis.svelte';
	import { erzeugeDialogAnfrage } from '../ui/dialogAnfrage.svelte.js';
	import { apiClient, leseApiFehler } from '../../apiFetch.js';
	import { snackbars } from '../../stores/snackbars.svelte.js';
	import { signaturMitKuerzel } from '../../utils/signaturen.js';

	/**
	 * auftrag: anlegen beginnt mit dem getippten Kürzel; `buch` ist das Buch, für das die Signatur
	 * entsteht, sonst nennt der Hinweis ein Beispiel.
	 * @type {{
	 *   auftrag: { art: 'anlegen', kuerzel?: string, buch?: { autor: string, titel: string } }
	 *     | { art: 'benennen', signatur: string, name: string } | null,
	 *   onclose: () => void,
	 *   onfertig: (signatur: string, offen: boolean) => void
	 * }}
	 */
	let { auftrag, onclose, onfertig } = $props();

	const benennen = $derived(auftrag?.art === 'benennen' ? auftrag : null);
	// Beim Öffnen vorbelegt, danach die Eingabe; ein neuer Auftrag setzt sie zurück.
	let kuerzel = $derived(auftrag?.art === 'anlegen' ? (auftrag.kuerzel ?? '') : '');
	let name = $derived(auftrag?.art === 'benennen' ? auftrag.name : '');
	let sendet = $state(false);
	let verlangt = $state(false);
	const anfrage = erzeugeDialogAnfrage(() => auftrag !== null);

	const ohneKuerzel = $derived(!benennen && kuerzel.trim() === '');
	const ohneName = $derived(name.trim() === '');
	const tat = $derived(benennen?.name ? 'Umbenennen' : benennen ? 'Benennen' : 'Anlegen');
	const aufschrift = $derived.by(() => {
		const buch = auftrag?.art === 'anlegen' ? auftrag.buch : undefined;
		const text = signaturMitKuerzel(
			kuerzel.trim() || 'Kri',
			buch ? buch.autor : 'Müller, Anna',
			buch?.titel
		);
		return `Auf dem Buchrücken steht dann ${buch ? '' : 'zum Beispiel '}„${text}“`;
	});

	async function speichern() {
		if (!auftrag) return;
		const daten = { signatur: benennen?.signatur ?? kuerzel.trim(), name: name.trim() };
		const lauf = anfrage.beginne();
		// Nach „Abbrechen“ ist der Auftrag leer; die Meldung gilt dem, der gesendet wurde.
		const erfolg = benennen ? 'Name gespeichert' : 'Signatur angelegt';
		const titel = benennen ? 'Nicht gespeichert' : 'Nicht angelegt';
		sendet = true;
		try {
			const res = benennen
				? await apiClient.put('/api/signaturen', daten)
				: await apiClient.post('/api/signaturen', daten);
			if (!res.ok) {
				lauf.scheitert(await leseApiFehler(res, 'Fehler beim Speichern'), titel, speichern);
				return;
			}
			snackbars.addToast(erfolg, 'success');
			onfertig(daten.signatur, lauf.nochOffen());
		} catch {
			lauf.scheitert('Netzwerkfehler beim Speichern', titel, speichern);
		} finally {
			sendet = false;
		}
	}
</script>

<EingabeDialog
	open={auftrag !== null}
	titel={benennen ? `„${benennen.signatur}“ ${tat.toLowerCase()}` : 'Signatur anlegen'}
	aktion={tat}
	gueltig={!ohneKuerzel && !ohneName}
	gesperrt={sendet || (benennen !== null && name.trim() === benennen.name)}
	bind:verlangt
	{onclose}
	onbestaetigen={speichern}
>
	<Pflichthinweis />
	{#if !benennen}
		<Feld
			id="signatur-kuerzel"
			etikett="Kürzel"
			aria-required="true"
			maxlength={50}
			bind:value={kuerzel}
			ungueltig={verlangt && ohneKuerzel}
			hint={verlangt && ohneKuerzel ? 'Bitte ein Kürzel eintragen' : aufschrift}
		/>
	{/if}
	<Feld
		id="signatur-name"
		etikett="Name"
		aria-required="true"
		maxlength={100}
		bind:value={name}
		ungueltig={verlangt && ohneName}
		hint={verlangt && ohneName
			? 'Bitte einen Namen eintragen'
			: 'Wofür das Kürzel steht, zum Beispiel Krimi'}
	/>
</EingabeDialog>
