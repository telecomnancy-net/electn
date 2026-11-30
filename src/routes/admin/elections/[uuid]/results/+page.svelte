<script lang="ts">
	import ResultsBars from '$lib/components/ResultsBars.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';

	let { data } = $props();
</script>

<svelte:head>
	<title>Résultats — {data.election.title}</title>
</svelte:head>

<a
	href="/admin/elections"
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← Administration
</a>

<header class="border-b border-line pb-4">
	<div class="mb-3">
		<StatusBadge election={data.election} />
	</div>
	<h1 class="text-2xl font-bold tracking-tight">Résultats</h1>
	<p class="mt-1 text-sm text-muted">{data.election.title}</p>
</header>

<div class="card mt-6 p-6">
	<ResultsBars
		results={data.results.results}
		totalVotes={data.results.totalVotes}
		blankVotes={data.results.blankVotes}
		blankPercentage={data.results.blankPercentage}
	/>
</div>
