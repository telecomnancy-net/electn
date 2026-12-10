<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import AudienceSelector from '$lib/components/AudienceSelector.svelte';
	import ScheduleFields from '$lib/components/ScheduleFields.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const title = $derived(form?.title ?? data.election.title);
	const description = $derived(form?.description ?? data.election.description);
	const isLiveResults = $derived(
		form && 'isLiveResults' in form ? form.isLiveResults === true : data.election.isLiveResults
	);
	const applyToGroup = $derived(
		form && 'applyToGroup' in form ? form.applyToGroup === true : false
	);
	const voterGroups = $derived(
		form && 'voterGroups' in form
			? ((form.voterGroups as string[]) ?? [])
			: data.election.voterGroupUuids
	);
	const candidateGroups = $derived(
		form && 'candidateGroups' in form
			? ((form.candidateGroups as string[]) ?? [])
			: data.election.candidateGroupUuids
	);
	const manualCandidacies = $derived(data.election.manualCandidacies);
	const opensAt = $derived(
		form && 'opensAt' in form ? String(form.opensAt ?? '') : data.election.opensAt
	);
	const closesAt = $derived(
		form && 'closesAt' in form ? String(form.closesAt ?? '') : data.election.closesAt
	);
	const opensAtValue = $derived(
		form && 'opensAtValue' in form ? String(form.opensAtValue ?? '') : data.opensAtValue
	);
	const closesAtValue = $derived(
		form && 'closesAtValue' in form ? String(form.closesAtValue ?? '') : data.closesAtValue
	);
	const candidacyOpensAt = $derived(
		form && 'candidacyOpensAt' in form
			? String(form.candidacyOpensAt ?? '')
			: data.election.candidacyOpensAt
	);
	const candidacyOpensAtValue = $derived(
		form && 'candidacyOpensAtValue' in form
			? String(form.candidacyOpensAtValue ?? '')
			: data.candidacyOpensAtValue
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

	<ScheduleFields
		{opensAt}
		{closesAt}
		{candidacyOpensAt}
		{opensAtValue}
		{closesAtValue}
		{candidacyOpensAtValue}
		showCandidacy={!manualCandidacies && !data.election.hasBeenOpened}
		note={data.election.groupUuid
			? 'La programmation reste propre à ce scrutin : les deux autres scrutins du club ne sont pas modifiés.'
			: ''}
	/>

	<div class="space-y-4 border-t border-line pt-5">
		{#if data.election.isOpen}
			<p class="text-sm text-amber-700 dark:text-amber-300">
				Le scrutin est ouvert : modifier les groupes autorisés s'applique immédiatement. Les votes
				déjà exprimés restent acquis.
			</p>
		{/if}

		<AudienceSelector
			legend="Qui peut voter ?"
			name="voter_group_uuids"
			groups={data.userGroups}
			selected={voterGroups}
		/>

		{#if manualCandidacies}
			<div class="border border-line bg-paper p-4 text-sm">
				<p class="font-medium">Candidats désignés par l'organisateur</p>
				<p class="mt-1 text-muted">
					Les comptes ne peuvent pas déposer de candidature. Les candidats et leurs logos sont gérés
					séparément.
				</p>
				<a
					href={`/admin/elections/${data.election.uuid}/candidacies`}
					class="link mt-2 inline-block font-medium"
				>
					Gérer les candidats
				</a>
			</div>
		{:else}
			<AudienceSelector
				legend="Qui peut candidater ?"
				name="candidate_group_uuids"
				groups={data.userGroups}
				selected={candidateGroups}
			/>
		{/if}

		{#if data.election.groupUuid}
			<label class="flex items-start gap-3 text-sm">
				<input
					type="checkbox"
					name="apply_to_group"
					checked={applyToGroup}
					class="mt-0.5 h-4 w-4 accent-accent-600"
				/>
				<span>
					<span class="block font-medium">Appliquer aux 3 scrutins du club</span>
					<span class="text-muted">
						Les mêmes groupes autorisés seront utilisés pour président, secrétaire et trésorier.
					</span>
				</span>
			</label>
		{/if}
	</div>

	<div class="flex flex-wrap gap-2 border-t border-line pt-5">
		<button type="submit" class="btn btn-primary">Enregistrer</button>
		<a href="/admin/elections" class="btn btn-outline">Annuler</a>
	</div>
</form>
