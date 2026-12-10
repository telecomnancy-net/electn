<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import ElectionCard from '$lib/components/ElectionCard.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import GroupCard from '$lib/components/GroupCard.svelte';
	import { isCandidacyPhase, isUpcomingElection, standaloneElections } from '$lib/domain';

	let { data } = $props();

	const groups = $derived(data.groups);
	const standalone = $derived(standaloneElections(data.elections));
	const openElections = $derived(standalone.filter((election) => election.isOpen).slice(0, 6));
	const upcomingElections = $derived(
		standalone.filter((election) => isCandidacyPhase(election)).slice(0, 6)
	);
	const scheduledElections = $derived(
		standalone.filter((election) => isUpcomingElection(election)).slice(0, 6)
	);
	const hasContent = $derived(groups.length > 0 || standalone.length > 0);
</script>

<svelte:head>
	<title>ElectTN</title>
	<meta name="description" content="Élections et scrutins en ligne." />
</svelte:head>

<header class="flex flex-wrap items-end justify-between gap-3 border-b border-line pb-4">
	<div>
		<h1 class="text-2xl font-bold tracking-tight">Élections</h1>
		<p class="mt-1 text-sm text-muted">
			{#if groups.length > 0}
				{groups.length} club{groups.length > 1 ? 's' : ''}{#if standalone.length > 0}
					· {standalone.length} élection{standalone.length > 1 ? 's' : ''}{/if}
			{:else}
				{standalone.length} élection{standalone.length > 1 ? 's' : ''}
			{/if}
		</p>
	</div>
	<div class="flex items-center gap-2">
		{#if data.user}
			<a href="/vote" class="btn btn-primary btn-sm">Voter</a>
		{/if}
		<a href="/elections" class="btn btn-outline btn-sm">Parcourir tout</a>
	</div>
</header>

<div class="mt-6">
	{#if data.error}
		<Alert tone="error" message={data.error} />
	{:else if !hasContent}
		<EmptyState title="Aucune élection pour le moment" />
	{:else}
		{#if groups.length > 0}
			<section>
				<h2 class="mb-4 text-lg font-semibold">Clubs</h2>
				<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each groups as group (group.uuid)}
						<GroupCard {group} />
					{/each}
				</div>
			</section>
		{/if}

		{#if openElections.length > 0}
			<section class={groups.length > 0 ? 'mt-10' : ''}>
				<h2 class="mb-4 text-lg font-semibold">Scrutins ouverts</h2>
				<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each openElections as election (election.uuid)}
						<ElectionCard {election} />
					{/each}
				</div>
			</section>
		{/if}

		{#if upcomingElections.length > 0}
			<section class={groups.length > 0 || openElections.length > 0 ? 'mt-10' : ''}>
				<h2 class="mb-4 text-lg font-semibold">Candidatures ouvertes</h2>
				<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each upcomingElections as election (election.uuid)}
						<ElectionCard {election} />
					{/each}
				</div>
			</section>
		{/if}
		{#if scheduledElections.length > 0}
			<section class={groups.length > 0 || openElections.length > 0 ? 'mt-10' : ''}>
				<h2 class="mb-4 text-lg font-semibold">Scrutins à venir</h2>
				<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each scheduledElections as election (election.uuid)}
						<ElectionCard {election} />
					{/each}
				</div>
			</section>
		{/if}
	{/if}
</div>
