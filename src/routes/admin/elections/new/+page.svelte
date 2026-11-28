<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';

	let { form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
</script>

<svelte:head>
	<title>Nouvelle élection — ElectTN</title>
</svelte:head>

<a
	href="/admin/elections"
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← Administration
</a>

<h1 class="border-b border-line pb-4 text-2xl font-bold tracking-tight">Nouvelle élection</h1>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

<form method="POST" class="card mt-6 max-w-2xl space-y-5 p-6">
	<div>
		<label for="title" class="mb-1.5 block text-sm font-medium">Titre / Nom du club</label>
		<input
			id="title"
			name="title"
			type="text"
			required
			maxlength="255"
			value={form?.title ?? ''}
			class="field"
		/>
	</div>

	<div>
		<label for="description" class="mb-1.5 block text-sm font-medium">Description</label>
		<textarea id="description" name="description" rows="4" maxlength="1000" class="field"
			>{form?.description ?? ''}</textarea
		>
	</div>

	<label class="flex items-start gap-3 border border-line bg-paper p-4 text-sm">
		<input
			type="checkbox"
			name="is_group"
			checked={form?.isGroup === true}
			class="mt-0.5 h-4 w-4 accent-accent-600"
		/>
		<span>
			<span class="block font-medium">Élection de club (3 rôles)</span>
			<span class="text-muted">
				Crée trois scrutins : président, secrétaire et trésorier. Le titre saisi devient le nom du
				club.
			</span>
		</span>
	</label>

	<label class="flex items-start gap-3 text-sm">
		<input
			type="checkbox"
			name="is_live_results"
			checked={form?.isLiveResults === true}
			class="mt-0.5 h-4 w-4 accent-accent-600"
		/>
		<span>
			<span class="block font-medium">Résultats en direct</span>
			<span class="text-muted">Visibles pendant le scrutin.</span>
		</span>
	</label>

	<div class="flex flex-wrap gap-2 border-t border-line pt-5">
		<button type="submit" class="btn btn-primary">Créer l'élection</button>
		<a href="/admin/elections" class="btn btn-outline">Annuler</a>
	</div>
</form>
