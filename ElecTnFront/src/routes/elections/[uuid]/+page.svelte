<script lang="ts">
	import { page } from '$app/state';
	import Alert from '$lib/components/Alert.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import {
		formatDate,
		candidacyDisplayName,
		candidacyIsOpen,
		candidacyLogoUrl,
		isCandidacyPhase,
		myCandidacy,
		resultsAvailable,
		scheduleSummary
	} from '$lib/domain';

	let { data, form } = $props();

	const user = $derived(page.data.user ?? null);
	const userCandidacy = $derived(myCandidacy(data.candidacies, user));
	const successMessage = $derived(
		page.url.searchParams.get('voted') === 'blank'
			? 'Votre vote blanc a bien été enregistré.'
			: page.url.searchParams.has('voted')
				? 'Votre vote a bien été enregistré.'
				: page.url.searchParams.has('candidacy')
					? 'Votre candidature a bien été déposée.'
					: page.url.searchParams.has('updated')
						? 'Votre message a bien été mis à jour.'
						: page.url.searchParams.has('withdrawn')
							? 'Votre candidature a bien été retirée.'
							: ''
	);
	const errorMessage = $derived(
		form && 'message' in form && form.action ? (form.message as string) : ''
	);
	const candidacyMessage = $derived(
		form && 'candidacyMessage' in form ? String(form.candidacyMessage ?? '') : ''
	);
	const canSeeResults = $derived(resultsAvailable(data.election));

	// An audience check that could not be loaded fails closed when the election
	// is restricted: better to hide the form than to show one the API will reject.
	const voteRestricted = $derived(data.election.voterGroupUuids.length > 0);
	const candidacyRestricted = $derived(data.election.candidateGroupUuids.length > 0);
	const canVote = $derived(data.eligibility ? data.eligibility.canVote : !voteRestricted);
	const canCandidacy = $derived(
		candidacyIsOpen(data.election) &&
			(data.eligibility ? data.eligibility.canCandidacy : !candidacyRestricted)
	);

	// A ballot cannot be changed once cast, so ask for an explicit confirmation.
	// The submitter tells a blank vote apart from a candidate vote, and the
	// selected radio is read back so the dialog names the chosen candidate.
	function confirmVote(event: SubmitEvent) {
		const form = event.currentTarget as HTMLFormElement;
		const submitter = event.submitter as HTMLButtonElement | null;
		const isBlank = submitter?.name === 'blank_vote';
		const selectedUuid = new FormData(form).get('candidacy_uuid');
		const selected = data.candidacies.find((candidacy) => candidacy.uuid === selectedUuid);

		const message =
			isBlank || !selected
				? 'Confirmer votre vote blanc ? Il est définitif et ne pourra pas être modifié.'
				: `Confirmer votre vote pour « ${candidacyDisplayName(selected)} » ? Il est définitif et ne pourra pas être modifié.`;

		if (!confirm(message)) {
			event.preventDefault();
		}
	}
</script>

<svelte:head>
	<title>{data.election.title} — ElectTN</title>
</svelte:head>

{#if data.group}
	<div class="mb-4 flex flex-wrap items-center gap-2 text-sm text-muted">
		<a href="/elections" class="transition-colors hover:text-ink">Élections</a>
		<span aria-hidden="true">/</span>
		<a href={`/groups/${data.group.uuid}`} class="transition-colors hover:text-ink">
			{data.group.title}
		</a>
	</div>
{:else}
	<a
		href="/elections"
		class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
	>
		← Élections
	</a>
{/if}

<header class="border-b border-line pb-5">
	<div class="mb-3 flex flex-wrap items-center gap-2">
		<StatusBadge election={data.election} />
	</div>
	<h1 class="text-2xl font-bold tracking-tight sm:text-3xl">{data.election.title}</h1>
	{#if data.election.description}
		<p class="mt-3 max-w-3xl text-sm whitespace-pre-line text-muted">
			{data.election.description}
		</p>
	{/if}
	<p class="mt-3 text-xs text-muted">Créée le {formatDate(data.election.createdAt)}</p>
	{#if data.election.opensAt || data.election.closesAt}
		<p class="mt-1 text-xs text-muted">{scheduleSummary(data.election)}</p>
	{/if}
</header>

{#if successMessage}
	<div class="mt-4">
		<Alert tone="success" message={successMessage} />
	</div>
{/if}
{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

<div class="mt-6 grid gap-8 lg:grid-cols-[1fr_320px]">
	<section>
		<div class="mb-3 flex items-baseline justify-between gap-3">
			<h2 class="label">
				Candidat{data.candidacies.length > 1 ? 's' : ''} ({data.candidacies.length})
			</h2>
			{#if canSeeResults}
				<a href={`/elections/${data.election.uuid}/results`} class="link text-sm font-medium">
					Résultats
				</a>
			{/if}
		</div>

		{#if data.candidacies.length === 0}
			<p class="card px-4 py-8 text-center text-sm text-muted">Aucune candidature déposée.</p>
		{:else}
			<ul class="divide-y divide-line border border-line bg-surface">
				{#each data.candidacies as candidacy (candidacy.uuid)}
					<li class="flex items-start justify-between gap-3 px-4 py-3">
						<div class="flex items-start gap-3">
							{#if candidacy.hasLogo}
								<img
									src={candidacyLogoUrl(candidacy)}
									alt=""
									class="h-8 w-8 shrink-0 border border-line object-contain"
								/>
							{:else}
								<span
									class="flex h-8 w-8 shrink-0 items-center justify-center border border-line text-xs font-semibold text-muted"
								>
									{candidacyDisplayName(candidacy).slice(0, 1).toUpperCase()}
								</span>
							{/if}
							<div class="min-w-0">
								<p class="text-sm font-medium">{candidacyDisplayName(candidacy)}</p>
								{#if candidacy.message}
									<p class="mt-1 text-sm whitespace-pre-line text-muted">
										{candidacy.message}
									</p>
								{/if}
							</div>
						</div>
						{#if userCandidacy?.uuid === candidacy.uuid}
							<span class="label shrink-0 text-accent-600 dark:text-accent-300">Vous</span>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<aside id="candidater" class="scroll-mt-20">
		<div class="card p-5">
			{#if data.election.isOpen}
				<h2 class="mb-3 text-base font-semibold">Vote</h2>

				{#if !user}
					<p class="mb-4 text-sm text-muted">Connectez-vous pour voter.</p>
					<a
						href={`/auth/login?returnTo=${encodeURIComponent(page.url.pathname)}`}
						class="btn btn-primary w-full"
					>
						Se connecter
					</a>
				{:else if !canVote}
					<p class="text-sm text-muted">
						Le vote est réservé aux membres du corps électoral de cette élection.
					</p>
				{:else if data.hasVoted}
					<p class="text-sm text-emerald-700 dark:text-emerald-300">
						{data.votedBlank ? 'Vous avez voté blanc.' : 'Vous avez déjà voté.'}
					</p>
				{:else}
					<form method="POST" action="?/vote" class="space-y-3" onsubmit={confirmVote}>
						{#if data.candidacies.length > 0}
							<fieldset class="space-y-2">
								<legend class="sr-only">Choisissez un candidat</legend>
								{#each data.candidacies as candidacy (candidacy.uuid)}
									<label
										class="flex cursor-pointer items-start gap-3 border border-line px-3 py-2.5 text-sm transition-colors hover:border-accent-600/60"
									>
										<input
											type="radio"
											name="candidacy_uuid"
											value={candidacy.uuid}
											required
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
												<span class="mt-1 block text-sm whitespace-pre-line text-muted">
													{candidacy.message}
												</span>
											{/if}
										</span>
										{#if userCandidacy?.uuid === candidacy.uuid}
											<span class="shrink-0 text-xs text-muted">Vous</span>
										{/if}
									</label>
								{/each}
							</fieldset>
							<button type="submit" class="btn btn-primary w-full">Confirmer le vote</button>
							<button
								type="submit"
								name="blank_vote"
								value="on"
								formnovalidate
								class="btn btn-outline w-full"
							>
								Voter blanc
							</button>
						{:else}
							<p class="text-sm text-muted">
								Aucun candidat pour l'instant. Vous pouvez voter blanc.
							</p>
							<button type="submit" name="blank_vote" value="on" class="btn btn-primary w-full">
								Voter blanc
							</button>
						{/if}
						<p class="text-xs text-muted">Un seul vote par personne, définitif.</p>
					</form>
				{/if}
			{:else if data.election.candidacyPhase === 'scheduled'}
				<h2 class="mb-3 text-base font-semibold">Candidature</h2>
				<p class="text-sm text-muted">
					Les candidatures ouvrent le {formatDate(data.election.candidacyOpensAt)}.
				</p>
			{:else if data.election.manualCandidacies && !data.election.hasBeenOpened}
				<h2 class="mb-3 text-base font-semibold">Scrutin à venir</h2>
				<p class="text-sm text-muted">
					Les candidats de cette élection sont désignés par l'organisateur.
					{#if data.election.opensAt}
						Le scrutin ouvrira le {formatDate(data.election.opensAt)}.
					{:else}
						Le scrutin n'est pas encore ouvert.
					{/if}
				</p>
			{:else if !isCandidacyPhase(data.election)}
				<h2 class="mb-3 text-base font-semibold">Candidature</h2>
				<p class="text-sm text-muted">
					Le scrutin est clôturé : les candidatures ne sont plus ouvertes.
				</p>
			{:else}
				<h2 class="mb-3 text-base font-semibold">Candidature</h2>

				{#if !user}
					<p class="mb-4 text-sm text-muted">Connectez-vous pour candidater.</p>
					<a
						href={`/auth/login?returnTo=${encodeURIComponent(page.url.pathname)}`}
						class="btn btn-primary w-full"
					>
						Se connecter
					</a>
				{:else if userCandidacy}
					<p class="mb-4 text-sm text-emerald-700 dark:text-emerald-300">
						Vous êtes candidat à cette élection.
					</p>

					<form method="POST" action="?/updateCandidacy" class="space-y-3">
						<div>
							<label for="candidacy-edit-message" class="mb-1.5 block text-sm font-medium">
								Profession de foi
							</label>
							<textarea
								id="candidacy-edit-message"
								name="message"
								rows="4"
								maxlength="500"
								placeholder="Présentez votre candidature aux votants."
								class="field"
								value={form && 'action' in form && form.action === 'updateCandidacy'
									? candidacyMessage
									: userCandidacy.message}
							></textarea>
							<p class="mt-1 text-xs text-muted">500 caractères maximum.</p>
						</div>
						<button type="submit" class="btn btn-primary w-full">Enregistrer le message</button>
					</form>

					<form
						method="POST"
						action="?/withdrawCandidacy"
						class="mt-4 border-t border-line pt-4"
						onsubmit={(event) => {
							if (!confirm('Retirer définitivement votre candidature à cette élection ?')) {
								event.preventDefault();
							}
						}}
					>
						<button type="submit" class="btn btn-danger w-full">Retirer ma candidature</button>
					</form>
				{:else if !canCandidacy}
					<p class="text-sm text-muted">
						Les candidatures sont réservées aux membres des groupes autorisés.
					</p>
				{:else}
					<p class="mb-4 text-sm text-muted">Les candidatures sont ouvertes.</p>
					<form
						method="POST"
						action="?/candidacy"
						class="space-y-3"
						onsubmit={(event) => {
							if (!confirm('Déposer votre candidature pour cette élection ?')) {
								event.preventDefault();
							}
						}}
					>
						<div>
							<label for="candidacy-message" class="mb-1.5 block text-sm font-medium">
								Message <span class="font-normal text-muted">(optionnel)</span>
							</label>
							<textarea
								id="candidacy-message"
								name="message"
								rows="3"
								maxlength="500"
								placeholder="Présentez votre candidature aux votants."
								class="field"
								value={candidacyMessage}
							></textarea>
							<p class="mt-1 text-xs text-muted">500 caractères maximum.</p>
						</div>
						<button type="submit" class="btn btn-primary w-full">Déposer ma candidature</button>
					</form>
				{/if}
			{/if}
		</div>
	</aside>
</div>
