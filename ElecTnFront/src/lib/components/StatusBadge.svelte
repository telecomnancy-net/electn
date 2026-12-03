<script lang="ts">
	import { electionPhase, phaseLabel } from '$lib/domain';
	import type { Election } from '$lib/types';

	let { election }: { election: Election } = $props();

	const phase = $derived(electionPhase(election));
	const dot = $derived(
		phase === 'open' ? 'bg-emerald-600' : phase === 'closed' ? 'bg-ink/40' : 'bg-amber-600'
	);
</script>

<span
	class="inline-flex items-center gap-1.5 border border-line px-2 py-1 text-[0.6875rem] font-semibold tracking-[0.06em] text-ink uppercase"
>
	<span class="h-1.5 w-1.5 {dot}"></span>
	{phaseLabel(election)}
</span>

{#if election.isLiveResults}
	<span
		class="inline-flex items-center gap-1.5 border border-line px-2 py-1 text-[0.6875rem] font-semibold tracking-[0.06em] text-muted uppercase"
	>
		<span class="h-1.5 w-1.5 bg-accent-600"></span>
		Résultats en direct
	</span>
{/if}
