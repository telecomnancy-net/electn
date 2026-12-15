<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import ElectionCard from '$lib/components/ElectionCard.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import GroupAccordion from '$lib/components/GroupAccordion.svelte';
	import {
		groupIsOpen,
		isCandidacyPhase,
		isUpcomingElection,
		standaloneElections
	} from '$lib/domain';

	let { data } = $props();

	let filter = $state<'all' | 'open' | 'preparation' | 'upcoming' | 'closed'>('all');
	let query = $state('');

	const groups = $derived(data.groups);
	const standalone = $derived(standaloneElections(data.elections));

	function matchesQuery(title: string, description: string, term: string): boolean {
		return !term || title.toLowerCase().includes(term) || description.toLowerCase().includes(term);
	}

	const filteredGroups = $derived(
		groups.filter((group) => {
			const isOpen = groupIsOpen(group);
			const isClosed = !isOpen && group.elections.every((election) => election.hasBeenOpened);
			const matchesFilter =
				filter === 'all' ||
				(filter === 'open'
					? isOpen
					: filter === 'closed'
						? isClosed
						: filter === 'upcoming'
							? group.elections.some(isUpcomingElection)
							: !isOpen && !isClosed);
			return (
				matchesFilter && matchesQuery(group.title, group.description, query.trim().toLowerCase())
			);
		})
	);

	const filteredElections = $derived(
		standalone.filter((election) => {
			const matchesFilter =
				filter === 'all' ||
				(filter === 'open'
					? election.isOpen
					: filter === 'closed'
						? !election.isOpen && election.hasBeenOpened
						: filter === 'upcoming'
							? isUpcomingElection(election)
							: isCandidacyPhase(election));
			return (
				matchesFilter &&
				matchesQuery(election.title, election.description, query.trim().toLowerCase())
			);
		})
	);

	const hasResults = $derived(filteredGroups.length > 0 || filteredElections.length > 0);

	const filters = [
		{ value: 'all', label: 'Toutes' },
		{ value: 'open', label: 'Ouvertes' },
		{ value: 'preparation', label: 'Candidatures' },
		{ value: 'upcoming', label: 'À venir' },
		{ value: 'closed', label: 'Clôturées' }
	] as const;
</script>

<svelte:head>
	<title>Élections — ElectTN</title>
	<meta name="description" content="Élections et scrutins en ligne." />
</svelte:head>

<header
	class="flex flex-col gap-4 border-b border-line pb-4 sm:flex-row sm:items-end sm:justify-between"
>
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
	<div class="flex flex-col gap-2 sm:flex-row">
		<input type="search" bind:value={query} placeholder="Rechercher" class="field sm:w-56" />
		<div class="flex flex-wrap border border-line">
			{#each filters as item (item.value)}
				<button
					type="button"
					onclick={() => (filter = item.value)}
					class="px-3 py-2 text-xs font-medium transition-colors {filter === item.value
						? 'bg-accent-600 text-white'
						: 'text-muted hover:text-ink'}"
				>
					{item.label}
				</button>
			{/each}
		</div>
	</div>
</header>

<div class="mt-6">
	{#if data.error}
		<Alert tone="error" message={data.error} />
	{:else if !hasResults}
		<EmptyState title="Aucune élection ne correspond" />
	{:else}
		{#if filteredGroups.length > 0}
			<section>
				<h2 class="mb-4 text-lg font-semibold">Clubs</h2>
				<div class="flex flex-col gap-3">
					{#each filteredGroups as group (group.uuid)}
						<GroupAccordion {group} />
					{/each}
				</div>
			</section>
		{/if}

		{#if filteredElections.length > 0}
			<section class={filteredGroups.length > 0 ? 'mt-10' : ''}>
				{#if filteredGroups.length > 0}
					<h2 class="mb-4 text-lg font-semibold">Élections</h2>
				{/if}
				<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each filteredElections as election (election.uuid)}
						<ElectionCard {election} />
					{/each}
				</div>
			</section>
		{/if}
	{/if}
</div>
