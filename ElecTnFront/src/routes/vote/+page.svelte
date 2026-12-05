<script lang="ts">
	import { page } from '$app/state';
	import Alert from '$lib/components/Alert.svelte';
	import { candidacyDisplayName, candidacyLogoUrl, roleLabel } from '$lib/domain';

	let { data, form } = $props();

	const votedCount = $derived(Number(page.url.searchParams.get('voted') ?? '') || 0);
	const review = $derived(form && 'review' in form ? form.review : null);
	const result = $derived(form && 'result' in form ? form.result : null);
	const errorMessage = $derived(form && 'message' in form ? String(form.message) : '');

	// Changing a radio invalidates the recap: the user must review the updated
	// selection again before the irreversible confirmation.
	let dirty = $state(false);
	const showReview = $derived(review !== null && !dirty);

	// Single source of truth for the radios: one value per election. A poll
	// missing from the map is an abstention.
	let selected = $state<Record<string, string>>({});

	// A new recap replaces the local selection, so editing starts from the
	// reviewed choices and the recap shows again after a re-submission.
	$effect(() => {
		if (!review) return;

		const next: Record<string, string> = {};
		for (const line of review.lines) {
			next[line.electionUuid] = line.blank ? 'blank' : line.candidacyUuid;
		}
		selected = next;
		dirty = false;
	});

	function electionUuidOf(input: HTMLInputElement): string {
		return input.name.replace(/^vote_/, '');
	}

	function onChoice(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		if (!input.checked) return;

		selected = { ...selected, [electionUuidOf(input)]: input.value };
		dirty = true;
	}

	// A radio cannot be unchecked natively. Clicking the selected choice again
	// clears it, which is how a poll is left blank (abstention).
	function onChoiceClick(event: MouseEvent) {
		const input = event.currentTarget as HTMLInputElement;
		const electionUuid = electionUuidOf(input);
		if (selected[electionUuid] !== input.value) return;

		input.checked = false;
		const next = { ...selected };
		delete next[electionUuid];
		selected = next;
		dirty = true;
	}

	function editReview() {
		dirty = true;
	}

	const openElections = $derived(
		data.ballot.groups.flatMap((group) => group.elections).filter((item) => !item.hasVoted)
	);
	const selectedCount = $derived(Object.keys(selected).length);
	const choiceCount = $derived(showReview && review ? review.lines.length : selectedCount);

	function isChecked(electionUuid: string, value: string): boolean {
		return selected[electionUuid] === value;
	}

	function plural(count: number, singular: string, pluralForm: string): string {
		return count > 1 ? pluralForm : singular;
	}
</script>

<svelte:head>
	<title>Voter — ElectTN</title>
</svelte:head>

<header class="border-b border-line pb-5">
	<h1 class="text-2xl font-bold tracking-tight sm:text-3xl">Voter</h1>
	<p class="mt-2 max-w-3xl text-sm text-muted">
		Les scrutins de clubs ouverts. Cochez vos choix, puis vérifiez le récapitulatif avant de
		confirmer. Cliquez à nouveau sur un choix déjà coché pour le décocher : un scrutin laissé ainsi
		vide est une abstention.
	</p>
</header>

{#if votedCount > 0}
	<div class="mt-4">
		<Alert
			tone="success"
			message={`${votedCount} ${plural(votedCount, 'vote a', 'votes ont')} bien été enregistré${votedCount > 1 ? 's' : ''}.`}
		/>
	</div>
{/if}
{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}
{#if result}
	<div class="mt-4 space-y-3">
		{#if result.saved > 0}
			<Alert
				tone="success"
				message={`${result.saved} ${plural(result.saved, 'vote a', 'votes ont')} bien été enregistré${result.saved > 1 ? 's' : ''}.`}
			/>
		{/if}
		{#if result.failures.length > 0}
			<Alert
				tone="error"
				message={`${result.failures.length} ${plural(result.failures.length, "vote n'a pas", "votes n'ont pas")} pu être enregistré${result.failures.length > 1 ? 's' : ''} :`}
			/>
			<ul class="divide-y divide-line border border-line bg-surface">
				{#each result.failures as failure (failure.title)}
					<li class="px-4 py-2.5 text-sm">
						<span class="font-medium">{failure.title}</span>
						<span class="text-muted"> — {failure.message}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
{/if}

{#if data.ballot.groups.length === 0}
	<div class="card mt-6 px-4 py-10 text-center">
		<p class="text-sm text-muted">Aucun scrutin de club n'est ouvert pour vous pour le moment.</p>
		<a href="/elections" class="link mt-2 inline-block text-sm font-medium">Voir les élections</a>
	</div>
{:else}
	{#if data.ballot.groups.length > 1}
		<nav class="mt-5 flex flex-wrap gap-2 text-sm" aria-label="Clubs">
			{#each data.ballot.groups as group (group.uuid)}
				<a
					href={`#club-${group.uuid}`}
					class="border border-line px-2.5 py-1 text-muted transition-colors hover:text-ink"
				>
					{group.title}
				</a>
			{/each}
		</nav>
	{/if}

	<form method="POST" action="?/submit" class="mt-6">
		{#if showReview && review}
			<section class="card mb-6 p-5">
				<h2 class="text-base font-semibold">Récapitulatif</h2>
				<p class="mt-1 text-sm text-muted">
					Vérifiez vos choix : un vote est définitif et ne pourra pas être modifié.
				</p>
				<ul class="mt-4 divide-y divide-line border border-line">
					{#each review.lines as line (line.electionUuid)}
						<li class="flex flex-wrap items-baseline justify-between gap-2 px-4 py-3">
							<span class="text-sm">
								<span class="font-medium">{line.groupTitle}</span>
								<span class="text-muted"> — {line.role}</span>
							</span>
							<span class="text-sm font-medium">{line.choice}</span>
						</li>
					{/each}
				</ul>
				<div class="mt-4 flex flex-wrap gap-2">
					<button type="submit" name="step" value="confirm" class="btn btn-primary">
						Confirmer {review.lines.length}
						{plural(review.lines.length, 'vote', 'votes')}
					</button>
					<button type="button" class="btn btn-outline" onclick={editReview}>
						Modifier mes choix
					</button>
				</div>
			</section>
		{/if}

		<div class="space-y-8">
			{#each data.ballot.groups as group (group.uuid)}
				<section id={`club-${group.uuid}`} class="scroll-mt-20">
					<header class="mb-3">
						<h2 class="text-xl font-bold tracking-tight">{group.title}</h2>
						{#if group.description}
							<p class="mt-1 text-sm whitespace-pre-line text-muted">{group.description}</p>
						{/if}
					</header>

					<div class="space-y-4">
						{#each group.elections as item (item.election.uuid)}
							<fieldset class="card p-4" class:opacity-60={item.hasVoted} disabled={item.hasVoted}>
								<legend class="px-1 text-sm font-semibold">
									{roleLabel(item.election.role) || item.election.title}
								</legend>

								{#if item.hasVoted}
									<p class="mb-3 text-xs font-medium text-emerald-700 dark:text-emerald-300">
										{item.votedBlank ? 'Vote blanc enregistré.' : 'Vous avez déjà voté.'}
									</p>
									<ul class="space-y-2">
										{#each item.candidacies as candidacy (candidacy.uuid)}
											<li class="flex items-start gap-3 border border-line px-3 py-2.5 text-sm">
												{#if candidacy.hasLogo}
													<img
														src={candidacyLogoUrl(candidacy)}
														alt=""
														class="h-9 w-9 shrink-0 border border-line object-contain"
													/>
												{/if}
												<span class="min-w-0 flex-1">
													<span class="block font-medium">{candidacyDisplayName(candidacy)}</span>
													{#if candidacy.message}
														<span class="mt-1 block whitespace-pre-line text-muted">
															{candidacy.message}
														</span>
													{/if}
												</span>
											</li>
										{/each}
									</ul>
								{:else}
									<div class="space-y-2">
										{#each item.candidacies as candidacy (candidacy.uuid)}
											<label
												class="flex cursor-pointer items-start gap-3 border border-line px-3 py-2.5 text-sm transition-colors hover:border-accent-600/60 has-[:checked]:border-accent-600"
											>
												<input
													type="radio"
													name={`vote_${item.election.uuid}`}
													value={candidacy.uuid}
													checked={isChecked(item.election.uuid, candidacy.uuid)}
													onclick={onChoiceClick}
													onchange={onChoice}
													class="mt-0.5 h-4 w-4 accent-accent-600"
												/>
												{#if candidacy.hasLogo}
													<img
														src={candidacyLogoUrl(candidacy)}
														alt=""
														class="h-9 w-9 shrink-0 border border-line object-contain"
													/>
												{/if}
												<span class="min-w-0 flex-1">
													<span class="block font-medium">{candidacyDisplayName(candidacy)}</span>
													{#if candidacy.message}
														<span class="mt-1 block whitespace-pre-line text-muted">
															{candidacy.message}
														</span>
													{/if}
												</span>
											</label>
										{/each}

										<label
											class="flex cursor-pointer items-center gap-3 border border-line px-3 py-2.5 text-sm transition-colors hover:border-accent-600/60 has-[:checked]:border-accent-600"
										>
											<input
												type="radio"
												name={`vote_${item.election.uuid}`}
												value="blank"
												checked={isChecked(item.election.uuid, 'blank')}
												onclick={onChoiceClick}
												onchange={onChoice}
												class="h-4 w-4 accent-accent-600"
											/>
											<span class="font-medium">Vote blanc</span>
										</label>
									</div>
									{#if item.candidacies.length === 0}
										<p class="mt-2 text-xs text-muted">
											Aucun candidat pour ce rôle : seul le vote blanc est possible.
										</p>
									{/if}
								{/if}
							</fieldset>
						{/each}
					</div>
				</section>
			{/each}
		</div>

		<div
			class="sticky bottom-0 z-30 -mx-4 mt-8 border-t border-line bg-surface/95 px-4 py-3 backdrop-blur"
		>
			<div class="flex flex-wrap items-center justify-between gap-3">
				<p class="text-sm text-muted">
					{choiceCount}
					{plural(choiceCount, 'sélection', 'sélections')}
					sur
					{openElections.length}
					{plural(openElections.length, 'scrutin ouvert', 'scrutins ouverts')}
				</p>
				{#if showReview && review}
					<button type="submit" name="step" value="confirm" class="btn btn-primary">
						Confirmer définitivement
					</button>
				{:else}
					<button
						type="submit"
						name="step"
						value="review"
						class="btn btn-primary"
						disabled={choiceCount === 0}
					>
						Vérifier mes choix
					</button>
				{/if}
			</div>
		</div>
	</form>
{/if}
