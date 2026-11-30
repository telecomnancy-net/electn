<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
</script>

<svelte:head>
	<title>Groupes — Administration ElectTN</title>
</svelte:head>

<header class="flex flex-wrap items-end justify-between gap-3 border-b border-line pb-4">
	<div>
		<h1 class="text-2xl font-bold tracking-tight">Groupes</h1>
		<p class="mt-1 text-sm text-muted">
			Listes réutilisables de personnes autorisées à voter ou à candidater.
		</p>
	</div>
	<a href="/admin/groups/new" class="btn btn-primary btn-sm">Nouveau groupe</a>
</header>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

<div class="mt-6">
	{#if data.groups.length === 0}
		<EmptyState title="Aucun groupe">
			<a href="/admin/groups/new" class="link text-sm font-medium">Créer un groupe</a>
		</EmptyState>
	{:else}
		<ul class="divide-y divide-line border border-line bg-surface">
			{#each data.groups as group (group.uuid)}
				<li class="flex flex-wrap items-start justify-between gap-3 px-4 py-3">
					<div class="min-w-0">
						<a href={`/admin/groups/${group.uuid}`} class="text-sm font-semibold hover:underline">
							{group.name}
						</a>
						{#if group.description}
							<p class="mt-1 line-clamp-2 text-sm text-muted">{group.description}</p>
						{/if}
						<p class="mt-1 text-xs text-muted">
							{group.memberCount} membre{group.memberCount > 1 ? 's' : ''} · utilisé par
							{group.electionCount}
							élection{group.electionCount > 1 ? 's' : ''}
						</p>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<a href={`/admin/groups/${group.uuid}`} class="btn btn-outline btn-sm">Gérer</a>
						<form
							method="POST"
							action="?/delete"
							onsubmit={(event) => {
								if (
									!confirm(
										`Supprimer le groupe « ${group.name} » ? Les comptes ne sont pas supprimés.`
									)
								) {
									event.preventDefault();
								}
							}}
						>
							<input type="hidden" name="uuid" value={group.uuid} />
							<button type="submit" class="btn btn-danger btn-sm">Supprimer</button>
						</form>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</div>
