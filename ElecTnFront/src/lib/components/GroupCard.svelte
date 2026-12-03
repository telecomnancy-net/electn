<script lang="ts">
	import { electionPhase, formatDate, phaseLabel, roleLabel } from '$lib/domain';
	import type { Election, ElectionGroup } from '$lib/types';

	let { group }: { group: ElectionGroup } = $props();

	const openCount = $derived(group.elections.filter((election) => election.isOpen).length);

	function dotClass(election: Election): string {
		const phase = electionPhase(election);
		return phase === 'open' ? 'bg-emerald-600' : phase === 'closed' ? 'bg-ink/40' : 'bg-amber-600';
	}
</script>

<a
	href={`/groups/${group.uuid}`}
	class="card flex h-full flex-col p-5 transition-colors hover:border-accent-600/60"
>
	<span class="label mb-2">Élection de club</span>
	<h2 class="text-base font-semibold text-ink">{group.title}</h2>

	{#if group.description}
		<p class="mt-2 line-clamp-2 text-sm text-muted">
			{group.description}
		</p>
	{/if}

	<ul class="mt-4 space-y-1.5 text-sm">
		{#each group.elections as election (election.uuid)}
			<li class="flex items-center justify-between gap-3">
				<span class="flex items-center gap-2">
					<span class="h-1.5 w-1.5 {dotClass(election)}"></span>
					{roleLabel(election.role) || election.title}
				</span>
				<span class="text-xs text-muted">{phaseLabel(election)}</span>
			</li>
		{/each}
	</ul>

	<div class="mt-auto flex items-center justify-between gap-3 pt-4 text-xs text-muted">
		<span>{formatDate(group.createdAt)}</span>
		<span class="shrink-0 font-medium text-accent-600 dark:text-accent-300">
			{openCount}/{group.elections.length} ouverts →
		</span>
	</div>
</a>
