<script lang="ts">
	import type { Election } from '$lib/types';

	let { election }: { election: Election } = $props();

	const dot = $derived(election.isOpen ? 'bg-emerald-600' : 'bg-amber-600');
</script>

<span
	class="inline-flex items-center gap-1.5 border border-line px-2 py-1 text-[0.6875rem] font-semibold tracking-[0.06em] text-ink uppercase"
>
	<span class="h-1.5 w-1.5 {dot}"></span>
	{election.isOpen ? 'Scrutin ouvert' : 'Candidatures'}
</span>

{#if election.isLiveResults}
	<span
		class="inline-flex items-center gap-1.5 border border-line px-2 py-1 text-[0.6875rem] font-semibold tracking-[0.06em] text-muted uppercase"
	>
		<span class="h-1.5 w-1.5 bg-accent-600"></span>
		Résultats en direct
	</span>
{/if}
