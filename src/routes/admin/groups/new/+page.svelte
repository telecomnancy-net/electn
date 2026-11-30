<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';

	let { form } = $props();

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
	const createdGroupUuid = $derived(
		form && 'groupUuid' in form ? String(form.groupUuid ?? '') : ''
	);
</script>

<svelte:head>
	<title>Nouveau groupe — Administration ElectTN</title>
</svelte:head>

<a
	href="/admin/groups"
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← Groupes
</a>

<h1 class="border-b border-line pb-4 text-2xl font-bold tracking-tight">Nouveau groupe</h1>

{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

{#if report}
	<div class="mt-4 space-y-3">
		<Alert
			tone="success"
			message={`Import terminé : ${report.createdUsers} compte(s) créé(s), ${report.existingUsers} existant(s), ${report.addedMembers} membre(s) ajouté(s).`}
		/>
		{#if createdGroupUuid}
			<a href={`/admin/groups/${createdGroupUuid}`} class="link text-sm font-medium">
				Ouvrir le groupe
			</a>
		{/if}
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

<div class="mt-6 grid gap-6 lg:grid-cols-2">
	<form method="POST" action="?/create" class="card space-y-4 p-6">
		<h2 class="text-base font-semibold">Créer un groupe vide</h2>

		<div>
			<label for="create-name" class="mb-1.5 block text-sm font-medium">Nom</label>
			<input
				id="create-name"
				name="name"
				type="text"
				required
				maxlength="255"
				value={form?.name ?? ''}
				class="field"
			/>
		</div>

		<div>
			<label for="create-description" class="mb-1.5 block text-sm font-medium">
				Description <span class="font-normal text-muted">(optionnel)</span>
			</label>
			<textarea id="create-description" name="description" rows="3" maxlength="1000" class="field"
			></textarea>
		</div>

		<button type="submit" class="btn btn-primary">Créer le groupe</button>
	</form>

	<form method="POST" action="?/import" enctype="multipart/form-data" class="card space-y-4 p-6">
		<h2 class="text-base font-semibold">Importer depuis un CSV</h2>

		<div>
			<label for="import-name" class="mb-1.5 block text-sm font-medium">Nom du groupe</label>
			<input
				id="import-name"
				name="name"
				type="text"
				required
				maxlength="255"
				value={form?.name ?? ''}
				class="field"
			/>
		</div>

		<div>
			<label for="import-description" class="mb-1.5 block text-sm font-medium">
				Description <span class="font-normal text-muted">(optionnel)</span>
			</label>
			<textarea id="import-description" name="description" rows="2" maxlength="1000" class="field"
			></textarea>
		</div>

		<div>
			<label for="import-csv" class="mb-1.5 block text-sm font-medium">Fichier CSV</label>
			<input
				id="import-csv"
				name="csv"
				type="file"
				accept=".csv,text/csv"
				required
				class="field file:mr-3 file:border-0 file:bg-transparent file:text-sm file:font-medium"
			/>
			<p class="mt-1 text-xs text-muted">
				Colonnes acceptées : <code>email</code> (obligatoire) et <code>nom</code> (optionnel). Séparateur
				virgule ou point-virgule. 400 Ko et 2 000 lignes maximum. Les comptes manquants sont créés automatiquement.
			</p>
		</div>

		<button type="submit" class="btn btn-primary">Importer et créer le groupe</button>
	</form>
</div>
