<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import AudienceSelector from '$lib/components/AudienceSelector.svelte';
	import ScheduleFields from '$lib/components/ScheduleFields.svelte';

	let { data, form } = $props();

	let isGroup = $state(false);
	let manualCandidacies = $state(false);

	$effect(() => {
		if (!form) return;
		if ('isGroup' in form) isGroup = form.isGroup === true;
		if ('manualCandidacies' in form) manualCandidacies = form.manualCandidacies === true;
	});

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const voterGroups = $derived(
		form && 'voterGroups' in form ? ((form.voterGroups as string[]) ?? []) : []
	);
	const candidateGroups = $derived(
		form && 'candidateGroups' in form ? ((form.candidateGroups as string[]) ?? []) : []
	);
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
			bind:checked={isGroup}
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

	<label class="flex items-start gap-3 border border-line bg-paper p-4 text-sm">
		<input
			type="checkbox"
			name="manual_candidacies"
			bind:checked={manualCandidacies}
			class="mt-0.5 h-4 w-4 accent-accent-600"
		/>
		<span>
			<span class="block font-medium">Candidats désignés par l'organisateur</span>
			<span class="text-muted">
				Pour les élections où les candidats sont des entités sans compte. Vous ajouterez les
				candidats et leurs logos après la création.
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

	<ScheduleFields
		opensAt={form && 'opensAt' in form ? String(form.opensAt ?? '') : ''}
		closesAt={form && 'closesAt' in form ? String(form.closesAt ?? '') : ''}
		candidacyOpensAt={form && 'candidacyOpensAt' in form ? String(form.candidacyOpensAt ?? '') : ''}
		opensAtValue={form && 'opensAtValue' in form ? String(form.opensAtValue ?? '') : ''}
		closesAtValue={form && 'closesAtValue' in form ? String(form.closesAtValue ?? '') : ''}
		candidacyOpensAtValue={form && 'candidacyOpensAtValue' in form
			? String(form.candidacyOpensAtValue ?? '')
			: ''}
		showCandidacy={!manualCandidacies}
		note={isGroup ? 'Pour un club, cette programmation s’applique aux trois scrutins.' : ''}
	/>

	<div class="space-y-4 border-t border-line pt-5">
		<p class="text-sm text-muted">
			Qui peut agir ? Sans groupe sélectionné, l'action reste ouverte à toute personne connectée.
			{#if isGroup}
				Pour un club, ces choix s'appliquent aux trois scrutins.
			{/if}
		</p>

		<AudienceSelector
			legend="Qui peut voter ?"
			name="voter_group_uuids"
			groups={data.userGroups}
			selected={voterGroups}
		/>

		{#if manualCandidacies}
			<p class="border border-line bg-paper p-4 text-sm text-muted">
				Les candidatures sont fermées aux comptes : seuls l'organisateur et les administrateurs
				ajouteront les candidats depuis la page de gestion de l'élection.
			</p>
		{:else}
			<AudienceSelector
				legend="Qui peut candidater ?"
				name="candidate_group_uuids"
				groups={data.userGroups}
				selected={candidateGroups}
			/>
		{/if}
	</div>

	<div class="flex flex-wrap gap-2 border-t border-line pt-5">
		<button type="submit" class="btn btn-primary">Créer l'élection</button>
		<a href="/admin/elections" class="btn btn-outline">Annuler</a>
	</div>
</form>
