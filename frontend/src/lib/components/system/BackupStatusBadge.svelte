<!-- @component BackupStatusBadge — ruhige Bestätigungszeile im Seitenleiste-Fuß.
     Der Backup-Job überspringt sich still, wenn BACKUP_ENCRYPTION_KEY fehlt.
     Diese Zeile beantwortet nur die passive Frage „läuft es?" — sie zeigt
     ausschließlich den ok-Fall. Handlungsbedarf gehört nicht in die Navigation
     und wird von BackupHinweis über dem Inhalt gemeldet (mit Weg zur Behebung).
     Eingeklappt bleibt ein Punkt als Hinweis, dass es dazu etwas zu sehen gibt. Ist der Mangel in
     der Betriebsbereitschaft ignoriert, steht hier nichts: Der Haken davor hieße, es sei gut. -->
<script>
	import { onMount } from 'svelte';
	import { backupStatus } from '../../stores/backupStatus.svelte.js';
	import Icon from '../ui/Icon.svelte';

	/** @type {{ collapsed?: boolean }} */
	let { collapsed = false } = $props();

	onMount(() => backupStatus.load());
</script>

{#if backupStatus.data && backupStatus.data.status !== 'ignoriert'}
	{#if collapsed}
		{#if backupStatus.needsAction}
			<div class="flex justify-center py-2" data-tip={backupStatus.message}>
				<span class="sr-only">{backupStatus.message}</span>
				<span
					class="h-2.5 w-2.5 animate-pulse rounded-full {backupStatus.data.status === 'critical'
						? 'bg-error'
						: 'bg-warning'}"
				></span>
			</div>
		{/if}
	{:else if !backupStatus.needsAction}
		<div class="flex items-center gap-1.5 px-4 py-2 text-label-small text-success">
			<Icon name="check" groesse={18} />
			{backupStatus.message}
		</div>
	{/if}
{/if}
