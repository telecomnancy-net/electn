<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import { formatDate } from '$lib/domain';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const createdMessage = $derived(
		form && 'action' in form && form.action === 'create' && 'user' in form && form.user
			? form.created
				? `Compte créé pour ${(form.user as { email: string }).email}.`
				: `Le compte ${(form.user as { email: string }).email} existait déjà.`
			: ''
	);
	const report = $derived(
		form && 'report' in form
			? (form.report as {
					totalRows: number;
					createdUsers: number;
					existingUsers: number;
					skipped: { line: number; email: string; reason: string }[];
				})
			: null
	);
</script>

<svelte:head>
	<title>Comptes — Administration ElectTN</title>
</svelte:head>

<header class="border-b border-line pb-4">
	<h1 class="text-2xl font-bold tracking-tight">Comptes</h1>
	<p class="mt-1 text-sm text-muted">
		Pré-créez des comptes par adresse email. Les personnes se connectent ensuite avec Google.
	</p>
</header>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}
{#if data.error}
	<div class="mt-4">
		<Alert tone="error" message={data.error} />
	</div>
{/if}
{#if createdMessage}
	<div class="mt-4">
		<Alert tone="success" message={createdMessage} />
	</div>
{/if}
{#if report}
	<div class="mt-4 space-y-3">
		<Alert
			tone="success"
			message={`Import terminé : ${report.createdUsers} compte(s) créé(s), ${report.existingUsers} existant(s).`}
		/>
		{#if report.skipped.length > 0}
			<div class="card p-4">
				<h2 class="label mb-2">Lignes ignorées ({report.skipped.length})</h2>
				<ul class="space-y-1 text-sm text-muted">
					{#each report.skipped as skip (`${skip.line}-${skip.email}`)}
						<li>Ligne {skip.line} : {skip.email || '—'} — {skip.reason}</li>
					{/each}
				</ul>
			</div>
		{/if}
	</div>
{/if}

<div class="mt-6 grid gap-6 lg:grid-cols-[1fr_360px]">
	<section>
		<div class="mb-3 flex flex-wrap items-center justify-between gap-3">
			<h2 class="label">Comptes ({data.total})</h2>
			<form method="GET" class="flex items-center gap-2">
				<input
					type="search"
					name="query"
					value={data.query}
					placeholder="Email ou nom…"
					class="field py-1.5 text-sm"
				/>
				<button type="submit" class="btn btn-outline btn-sm">Chercher</button>
			</form>
		</div>

		{#if data.users.length === 0}
			<p class="card px-4 py-8 text-center text-sm text-muted">
				{data.query ? 'Aucun compte ne correspond à la recherche.' : 'Aucun compte pour le moment.'}
			</p>
		{:else}
			<ul class="divide-y divide-line border border-line bg-surface">
				{#each data.users as user (user.uuid)}
					<li class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
						<div class="min-w-0">
							<p class="text-sm font-medium">
								{user.name || user.email}
								{#if user.isAdmin}
									<span class="ml-2 text-xs text-accent-600 dark:text-accent-300">Admin</span>
								{/if}
							</p>
							<p class="text-xs text-muted">{user.email}</p>
						</div>
						<span
							class="text-xs {user.lastLoginAt
								? 'text-emerald-700 dark:text-emerald-300'
								: 'text-amber-700 dark:text-amber-300'}"
							title={user.lastLoginAt ? `Dernière connexion : ${formatDate(user.lastLoginAt)}` : ''}
						>
							{user.lastLoginAt ? 'Actif' : 'Invité'}
						</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<aside class="space-y-6">
		<form method="POST" action="?/create" class="card space-y-4 p-5">
			<h2 class="text-base font-semibold">Pré-créer un compte</h2>

			<div>
				<label for="email" class="mb-1.5 block text-sm font-medium">Adresse email</label>
				<input
					id="email"
					name="email"
					type="email"
					required
					maxlength="255"
					class="field"
					placeholder="alice@example.com"
				/>
			</div>

			<div>
				<label for="name" class="mb-1.5 block text-sm font-medium">
					Nom <span class="font-normal text-muted">(optionnel)</span>
				</label>
				<input id="name" name="name" type="text" maxlength="255" class="field" />
			</div>

			<label class="flex items-center gap-2 text-sm">
				<input type="checkbox" name="is_admin" class="h-4 w-4 accent-accent-600" />
				<span>Administrateur</span>
			</label>

			<button type="submit" class="btn btn-primary">Créer le compte</button>
		</form>

		<form method="POST" action="?/import" enctype="multipart/form-data" class="card space-y-4 p-5">
			<h2 class="text-base font-semibold">Importer un CSV</h2>

			<div>
				<label for="csv" class="mb-1.5 block text-sm font-medium">Fichier CSV</label>
				<input
					id="csv"
					name="csv"
					type="file"
					accept=".csv,text/csv"
					required
					class="field file:mr-3 file:border-0 file:bg-transparent file:text-sm file:font-medium"
				/>
				<p class="mt-1 text-xs text-muted">
					Colonnes <code>email</code> et <code>nom</code>. 400 Ko maximum.
				</p>
			</div>

			<button type="submit" class="btn btn-primary">Importer</button>
		</form>
	</aside>
</div>
