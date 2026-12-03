<script lang="ts">
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import { formatDate, roleLabel } from '$lib/domain';

	let { data } = $props();
</script>

<svelte:head>
	<title>{data.group.title} — ElectTN</title>
</svelte:head>

<a href="/elections" class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink">
	← Élections
</a>

<header class="border-b border-line pb-5">
	<p class="label mb-2">Élection de club</p>
	<h1 class="text-2xl font-bold tracking-tight sm:text-3xl">{data.group.title}</h1>
	{#if data.group.description}
		<p class="mt-3 max-w-3xl text-sm whitespace-pre-line text-muted">
			{data.group.description}
		</p>
	{/if}
	<p class="mt-3 text-xs text-muted">Créée le {formatDate(data.group.createdAt)}</p>
</header>

<section class="mt-6">
	<h2 class="label mb-3">Scrutins ({data.group.elections.length})</h2>

	{#if data.group.elections.length === 0}
		<p class="card px-4 py-8 text-center text-sm text-muted">Aucun scrutin dans ce groupe.</p>
	{:else}
		<ul class="divide-y divide-line border border-line bg-surface">
			{#each data.group.elections as election (election.uuid)}
				<li>
					<a
						href={`/elections/${election.uuid}`}
						class="flex items-center justify-between gap-4 px-5 py-4 transition-colors hover:bg-paper"
					>
						<span class="text-base font-semibold">
							{roleLabel(election.role) || election.title}
						</span>
						<span class="flex items-center gap-3">
							<StatusBadge {election} />
							<span class="text-accent-600 dark:text-accent-300" aria-hidden="true">→</span>
						</span>
					</a>
				</li>
			{/each}
		</ul>
	{/if}
</section>
