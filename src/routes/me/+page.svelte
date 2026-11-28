<script lang="ts">
	let { data } = $props();
</script>

<svelte:head>
	<title>Mon compte — ElectTN</title>
</svelte:head>

<h1 class="border-b border-line pb-4 text-2xl font-bold tracking-tight">Mon compte</h1>

<div class="card mt-6 p-6">
	<div class="flex items-center gap-4">
		<span
			class="flex h-12 w-12 items-center justify-center bg-accent-600 text-lg font-bold text-white"
		>
			{(data.user.name || data.user.email || '?').slice(0, 1).toUpperCase()}
		</span>
		<div>
			<p class="text-base font-semibold">{data.user.name || 'Utilisateur'}</p>
			<p class="text-sm text-muted">{data.user.email}</p>
		</div>
	</div>

	<dl class="mt-6 grid gap-4 border-t border-line pt-5 text-sm sm:grid-cols-2">
		<div>
			<dt class="label">Identifiant</dt>
			<dd class="mt-1 font-mono text-xs break-all">{data.user.uuid}</dd>
		</div>
		<div>
			<dt class="label">Rôle</dt>
			<dd class="mt-1">
				{#if data.user.isAdmin}
					<span class="label text-accent-600 dark:text-accent-300">Administrateur</span>
				{:else}
					<span class="label">Utilisateur</span>
				{/if}
			</dd>
		</div>
	</dl>

	<div class="mt-6 flex flex-wrap gap-2">
		<a href="/elections" class="btn btn-primary btn-sm">Voir les élections</a>
		{#if data.user.isAdmin}
			<a href="/admin/elections" class="btn btn-outline btn-sm">Administration</a>
		{/if}
	</div>
</div>
