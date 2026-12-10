<script lang="ts">
	import { page } from '$app/state';
	import Alert from '$lib/components/Alert.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import { candidacyDisplayName, candidacyLogoUrl, electionPhase, formatDate } from '$lib/domain';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const created = $derived(page.url.searchParams.has('created'));
</script>

<svelte:head>
	<title>Candidats — {data.election.title}</title>
</svelte:head>

<a
	href={`/admin/elections/${data.election.uuid}/edit`}
	class="mb-4 inline-block text-sm text-muted transition-colors hover:text-ink"
>
	← Modifier l'élection
</a>

<header class="border-b border-line pb-4">
	<div class="mb-3">
		<StatusBadge election={data.election} />
	</div>
	<h1 class="text-2xl font-bold tracking-tight">Candidats</h1>
	<p class="mt-1 text-sm text-muted">{data.election.title}</p>
</header>

{#if created}
	<div class="mt-4">
		<Alert tone="success" message="Le candidat a bien été ajouté." />
	</div>
{/if}
{#if errorMessage}
	<div class="mt-4">
		<Alert tone="error" message={errorMessage} />
	</div>
{/if}

{#if !data.election.manualCandidacies}
	<div class="mt-6">
		<Alert
			tone="error"
			message="Cette élection utilise les candidatures déposées par les comptes. Le mode ne peut pas être changé après la création."
		/>
	</div>
{:else}
	{#if electionPhase(data.election) !== 'preparation'}
		<p
			class="mt-4 border border-amber-300 bg-amber-50 p-4 text-sm text-amber-800 dark:border-amber-700 dark:bg-amber-950/40 dark:text-amber-200"
		>
			{#if data.election.isOpen}
				Le scrutin est ouvert : les candidats et leurs logos ne peuvent plus être modifiés.
			{:else}
				Le scrutin est clôturé : les candidats et leurs logos ne peuvent plus être modifiés.
			{/if}
		</p>
	{/if}

	<div class="mt-6 grid gap-6 lg:grid-cols-[1fr_360px]">
		<section>
			<h2 class="label mb-3">Candidats ({data.candidacies.length})</h2>

			{#if data.candidacies.length === 0}
				<p class="card px-4 py-8 text-center text-sm text-muted">Aucun candidat pour le moment.</p>
			{:else}
				<ul class="space-y-3">
					{#each data.candidacies as candidacy (candidacy.uuid)}
						<li class="card p-4">
							<div class="flex items-start gap-4">
								{#if candidacy.hasLogo}
									<img
										src={candidacyLogoUrl(candidacy)}
										alt=""
										class="h-14 w-14 shrink-0 border border-line object-contain"
									/>
								{:else}
									<span
										class="flex h-14 w-14 shrink-0 items-center justify-center border border-line text-lg font-semibold text-muted"
									>
										{candidacyDisplayName(candidacy).slice(0, 1).toUpperCase()}
									</span>
								{/if}

								<div class="min-w-0 flex-1">
									<p class="font-medium">{candidacyDisplayName(candidacy)}</p>
									{#if candidacy.message}
										<p class="mt-1 text-sm whitespace-pre-line text-muted">
											{candidacy.message}
										</p>
									{/if}
									<p class="mt-1 text-xs text-muted">
										Ajouté le {formatDate(candidacy.createdAt)}
									</p>
								</div>
							</div>

							{#if electionPhase(data.election) === 'preparation'}
								<div class="mt-4 flex flex-wrap items-end gap-3 border-t border-line pt-3">
									<form
										method="POST"
										action="?/logo"
										enctype="multipart/form-data"
										class="flex flex-wrap items-end gap-2"
									>
										<input type="hidden" name="candidacy_uuid" value={candidacy.uuid} />
										<div>
											<label
												for={`logo-${candidacy.uuid}`}
												class="mb-1 block text-xs font-medium text-muted"
											>
												{candidacy.hasLogo ? 'Remplacer le logo' : 'Ajouter un logo'}
											</label>
											<input
												id={`logo-${candidacy.uuid}`}
												name="logo"
												type="file"
												accept="image/png,image/jpeg,image/webp"
												required
												class="field py-1.5 text-sm file:mr-2 file:border-0 file:bg-transparent file:text-sm file:font-medium"
											/>
										</div>
										<button type="submit" class="btn btn-outline btn-sm">Enregistrer</button>
									</form>

									{#if candidacy.hasLogo}
										<form method="POST" action="?/removeLogo">
											<input type="hidden" name="candidacy_uuid" value={candidacy.uuid} />
											<button type="submit" class="btn btn-outline btn-sm">Retirer le logo</button>
										</form>
									{/if}

									<form
										method="POST"
										action="?/remove"
										class="ml-auto"
										onsubmit={(event) => {
											if (
												!confirm(`Supprimer le candidat « ${candidacyDisplayName(candidacy)} » ?`)
											) {
												event.preventDefault();
											}
										}}
									>
										<input type="hidden" name="candidacy_uuid" value={candidacy.uuid} />
										<button type="submit" class="btn btn-danger btn-sm">Supprimer</button>
									</form>
								</div>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		{#if electionPhase(data.election) === 'preparation'}
			<aside>
				<form method="POST" action="?/add" enctype="multipart/form-data" class="card space-y-4 p-5">
					<h2 class="text-base font-semibold">Ajouter un candidat</h2>

					<div>
						<label for="name" class="mb-1.5 block text-sm font-medium">Nom</label>
						<input
							id="name"
							name="name"
							type="text"
							required
							maxlength="255"
							placeholder="Liste BDE, association…"
							class="field"
						/>
					</div>

					<div>
						<label for="message" class="mb-1.5 block text-sm font-medium">
							Description <span class="font-normal text-muted">(optionnel)</span>
						</label>
						<textarea
							id="message"
							name="message"
							rows="3"
							maxlength="500"
							placeholder="Présentez le candidat aux votants."
							class="field"
						></textarea>
						<p class="mt-1 text-xs text-muted">500 caractères maximum.</p>
					</div>

					<div>
						<label for="logo" class="mb-1.5 block text-sm font-medium">
							Logo <span class="font-normal text-muted">(optionnel)</span>
						</label>
						<input
							id="logo"
							name="logo"
							type="file"
							accept="image/png,image/jpeg,image/webp"
							class="field file:mr-2 file:border-0 file:bg-transparent file:text-sm file:font-medium"
						/>
						<p class="mt-1 text-xs text-muted">PNG, JPEG ou WebP. 256 Ko maximum.</p>
					</div>

					<button type="submit" class="btn btn-primary w-full">Ajouter le candidat</button>
				</form>
			</aside>
		{/if}
	</div>
{/if}
