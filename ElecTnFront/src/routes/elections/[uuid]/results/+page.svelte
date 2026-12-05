<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import ResultsBars from '$lib/components/ResultsBars.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import { api } from '$lib/api/client';
	import { normalizeResults } from '$lib/domain';

	let { data } = $props();

	// svelte-ignore state_referenced_locally
	let results = $state(data.results);
	let errorMessage = $state('');
	let lastUpdated = $state<Date | null>(null);

	// SvelteKit reuses this component when navigating between two elections.
	// `$state` keeps the initial value, so resync whenever the loader provides a
	// new payload; otherwise the previous election's results stay on screen.
	$effect(() => {
		results = data.results;
		lastUpdated = null;
		errorMessage = '';
	});

	$effect(() => {
		if (!data.canPoll) return;

		let stopped = false;
		const electionUuid = data.election.uuid;

		const tick = async () => {
			if (document.hidden) return;
			const response = await api.GET('/elections/{electionUuid}/live', {
				params: { path: { electionUuid } }
			});
			if (stopped) return;
			if (!response.response.ok || !response.data) {
				errorMessage = 'Impossible de rafraîchir les résultats.';
				return;
			}
			results = normalizeResults(response.data);
			lastUpdated = new Date();
			errorMessage = '';
		};

		const timer = setInterval(tick, 5000);
		const onVisibility = () => {
			if (!document.hidden) void tick();
		};
		document.addEventListener('visibilitychange', onVisibility);
		void tick();

		return () => {
			stopped = true;
			clearInterval(timer);
			document.removeEventListener('visibilitychange', onVisibility);
		};
	});
</script>

<svelte:head>
	<title>Résultats — {data.election.title}</title>
</svelte:head>

<a
	href={`/elections/${data.election.uuid}`}
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← {data.election.title}
</a>

<header class="border-b border-line pb-5">
	<div class="mb-3 flex flex-wrap items-center gap-2">
		<StatusBadge election={data.election} />
	</div>
	<h1 class="text-2xl font-bold tracking-tight sm:text-3xl">Résultats</h1>
</header>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

<div class="card mt-6 p-6">
	<ResultsBars
		results={results.results}
		totalVotes={results.totalVotes}
		blankVotes={results.blankVotes}
		blankPercentage={results.blankPercentage}
	/>
	{#if data.canPoll}
		<p class="mt-5 border-t border-line pt-3 text-xs text-muted">
			Actualisé automatiquement{#if lastUpdated}
				à {lastUpdated.toLocaleTimeString('fr-FR')}{/if} toutes les 5 s.
		</p>
	{/if}
</div>
