<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const title = $derived(form?.title ?? data.election.title);
	const description = $derived(form?.description ?? data.election.description);
	const isLiveResults = $derived(
		form && 'isLiveResults' in form ? form.isLiveResults === true : data.election.isLiveResults
	);
</script>

<svelte:head>
	<title>Modifier — {data.election.title}</title>
</svelte:head>

<a
	href="/admin/elections"
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← Administration
</a>

<div class="mb-3">
	<StatusBadge election={data.election} />
</div>
<h1 class="border-b border-line pb-4 text-2xl font-bold tracking-tight">Modifier l'élection</h1>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

<form method="POST" class="card mt-6 max-w-2xl space-y-5 p-6">
	<div>
		<label for="title" class="mb-1.5 block text-sm font-medium">Titre</label>
		<input
			id="title"
			name="title"
			type="text"
			required
			maxlength="255"
			value={title}
			class="field"
		/>
	</div>

	<div>
		<label for="description" class="mb-1.5 block text-sm font-medium">Description</label>
		<textarea id="description" name="description" rows="4" maxlength="1000" class="field"
			>{description}</textarea
		>
	</div>

	<label class="flex items-start gap-3 text-sm">
		<input
			type="checkbox"
			name="is_live_results"
			checked={isLiveResults}
			class="mt-0.5 h-4 w-4 accent-accent-600"
		/>
		<span>
			<span class="block font-medium">Résultats en direct</span>
			<span class="text-muted">Visibles pendant le scrutin.</span>
		</span>
	</label>

	<div class="flex flex-wrap gap-2 border-t border-line pt-5">
		<button type="submit" class="btn btn-primary">Enregistrer</button>
		<a href="/admin/elections" class="btn btn-outline">Annuler</a>
	</div>
</form>
