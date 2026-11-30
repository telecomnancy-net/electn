<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import { formatDate } from '$lib/domain';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const report = $derived(
		form && 'report' in form
			? (form.report as {
					totalRows: number;
					createdUsers: number;
					existingUsers: number;
					addedMembers: number;
					alreadyMembers: number;
					skipped: { line: number; email: string; reason: string }[];
				})
			: null
	);
</script>

<svelte:head>
	<title>{data.group.name} — Groupes ElectTN</title>
</svelte:head>

<a
	href="/admin/groups"
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← Groupes
</a>

<header class="flex flex-wrap items-end justify-between gap-3 border-b border-line pb-4">
	<div class="min-w-0">
		<h1 class="truncate text-2xl font-bold tracking-tight">{data.group.name}</h1>
		<p class="mt-1 text-sm text-muted">
			{data.group.memberCount} membre{data.group.memberCount > 1 ? 's' : ''} · utilisé par
			{data.group.electionCount}
			élection{data.group.electionCount > 1 ? 's' : ''}
		</p>
	</div>
	<form
		method="POST"
		action="?/delete"
		onsubmit={(event) => {
			if (
				!confirm(`Supprimer le groupe « ${data.group.name} » ? Les comptes ne sont pas supprimés.`)
			) {
				event.preventDefault();
			}
		}}
	>
		<button type="submit" class="btn btn-danger btn-sm">Supprimer le groupe</button>
	</form>
</header>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

{#if report}
	<div class="mt-4 space-y-3">
		<Alert
			tone="success"
			message={`Import terminé : ${report.createdUsers} compte(s) créé(s), ${report.existingUsers} existant(s), ${report.addedMembers} membre(s) ajouté(s), ${report.alreadyMembers} déjà présent(s).`}
		/>
		{#if report.skipped.length > 0}
			<div class="card p-4">
				<h2 class="label mb-2">Lignes ignorées ({report.skipped.length})</h2>
				<ul class="space-y-1 text-sm text-muted">
					{#each report.skipped as skip (`${skip.line}-${skip.email}`)}
						<li>
							Ligne {skip.line} : {skip.email || '—'} —
							{skip.reason === 'invalid_email'
								? 'adresse invalide'
								: skip.reason === 'duplicate_email'
									? 'doublon'
									: skip.reason === 'missing_email'
										? 'adresse manquante'
										: skip.reason}
						</li>
					{/each}
				</ul>
			</div>
		{/if}
	</div>
{/if}

<div class="mt-6 grid gap-6 lg:grid-cols-[1fr_360px]">
	<section>
		<div class="mb-3 flex flex-wrap items-center justify-between gap-3">
			<h2 class="label">Membres ({data.total})</h2>
			<form method="GET" class="flex items-center gap-2">
				<input
					type="search"
					name="query"
					value={data.query}
					placeholder="Rechercher…"
					class="field py-1.5 text-sm"
				/>
				<button type="submit" class="btn btn-outline btn-sm">Chercher</button>
			</form>
		</div>

		{#if data.members.length === 0}
			<p class="card px-4 py-8 text-center text-sm text-muted">
				{data.query ? 'Aucun membre ne correspond à la recherche.' : 'Aucun membre pour le moment.'}
			</p>
		{:else}
			<ul class="divide-y divide-line border border-line bg-surface">
				{#each data.members as member (member.userUuid)}
					<li class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
						<div class="min-w-0">
							<p class="text-sm font-medium">{member.name || member.email}</p>
							<p class="text-xs text-muted">{member.email}</p>
						</div>
						<div class="flex items-center gap-3">
							<span
								class="text-xs {member.lastLoginAt
									? 'text-emerald-700 dark:text-emerald-300'
									: 'text-amber-700 dark:text-amber-300'}"
							>
								{member.lastLoginAt ? 'Actif' : 'Invité'}
							</span>
							<form method="POST" action="?/remove">
								<input type="hidden" name="user_uuid" value={member.userUuid} />
								<button type="submit" class="btn btn-outline btn-sm">Retirer</button>
							</form>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<aside class="space-y-6">
		<form method="POST" action="?/update" class="card space-y-4 p-5">
			<h2 class="text-base font-semibold">Paramètres</h2>

			<div>
				<label for="name" class="mb-1.5 block text-sm font-medium">Nom</label>
				<input
					id="name"
					name="name"
					type="text"
					required
					maxlength="255"
					value={data.group.name}
					class="field"
				/>
			</div>

			<div>
				<label for="description" class="mb-1.5 block text-sm font-medium">Description</label>
				<textarea id="description" name="description" rows="3" maxlength="1000" class="field"
					>{data.group.description}</textarea
				>
			</div>

			<button type="submit" class="btn btn-primary">Enregistrer</button>
		</form>

		<form method="POST" action="?/add" class="card space-y-4 p-5">
			<h2 class="text-base font-semibold">Ajouter des membres</h2>

			<div>
				<label for="members" class="mb-1.5 block text-sm font-medium">
					Adresses email <span class="font-normal text-muted">(une par ligne)</span>
				</label>
				<textarea
					id="members"
					name="members"
					rows="5"
					required
					placeholder="alice@example.com, Alice Martin&#10;bob@example.com"
					class="field"
				></textarea>
				<p class="mt-1 text-xs text-muted">Les comptes manquants sont créés automatiquement.</p>
			</div>

			<button type="submit" class="btn btn-primary">Ajouter</button>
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

<p class="mt-6 text-xs text-muted">Groupe créé le {formatDate(data.group.createdAt)}.</p>
