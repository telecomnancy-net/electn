<script lang="ts">
	import { formatDate } from '$lib/domain';
	import type { Election } from '$lib/types';
	import StatusBadge from './StatusBadge.svelte';

	let { election }: { election: Election } = $props();
</script>

<article class="card flex h-full flex-col p-5 transition-colors hover:border-accent-600/60">
	<div class="mb-3 flex flex-wrap items-center gap-2">
		<StatusBadge {election} />
	</div>

	<h2 class="text-base font-semibold text-ink">
		<a
			href={`/elections/${election.uuid}`}
			class="hover:text-accent-600 dark:hover:text-accent-300"
		>
			{election.title}
		</a>
	</h2>

	{#if election.description}
		<p class="mt-2 line-clamp-2 text-sm text-muted">
			{election.description}
		</p>
	{/if}

	<div class="mt-auto flex items-center justify-between pt-4 text-xs text-muted">
		<span>{formatDate(election.createdAt)}</span>
		<a
			href={`/elections/${election.uuid}`}
			class="font-medium text-accent-600 hover:underline dark:text-accent-300"
			aria-label={`Consulter ${election.title}`}
		>
			Consulter →
		</a>
	</div>
</article>
