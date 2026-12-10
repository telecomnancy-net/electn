<script lang="ts">
	import Alert from '$lib/components/Alert.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import {
		formatDate,
		audienceSummary,
		candidateAudienceSummary,
		groupIsOpen,
		resultsAvailable,
		roleLabel,
		scheduleSummary,
		standaloneElections
	} from '$lib/domain';
	import type { ElectionGroup } from '$lib/types';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const groups = $derived(data.groups);
	const standalone = $derived(standaloneElections(data.elections));
	const hasContent = $derived(groups.length > 0 || standalone.length > 0);

	// sharedScheduleSummary returns the club schedule when all three elections
	// share it, so the admin list shows it once instead of under each role.
	function sharedScheduleSummary(group: ElectionGroup): string {
		const [first] = group.elections;
		if (!first || (!first.opensAt && !first.closesAt)) return '';
		const shared = group.elections.every(
			(election) => election.opensAt === first.opensAt && election.closesAt === first.closesAt
		);
		return shared ? scheduleSummary(first) : '';
	}
</script>

<svelte:head>
	<title>Administration — ElectTN</title>
</svelte:head>

<header class="flex flex-wrap items-end justify-between gap-3 border-b border-line pb-4">
	<div>
		<h1 class="text-2xl font-bold tracking-tight">Administration</h1>
		<p class="mt-1 text-sm text-muted">Gestion des élections.</p>
	</div>
	<a href="/admin/elections/new" class="btn btn-primary btn-sm">Nouvelle élection</a>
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
{#if data.deleted}
	<div class="mt-4">
		<Alert tone="success" message="L'élection a bien été supprimée." />
	</div>
{/if}

<div class="mt-6">
	{#if !hasContent && !data.error}
		<EmptyState title="Aucune élection">
			<a href="/admin/elections/new" class="link text-sm font-medium">Créer une élection</a>
		</EmptyState>
	{:else}
		{#if groups.length > 0}
			<section class={standalone.length > 0 ? 'mb-10' : ''}>
				<h2 class="label mb-3">Clubs ({groups.length})</h2>
				<div class="space-y-3">
					{#each groups as group (group.uuid)}
						{@const sharedScheduleText = sharedScheduleSummary(group)}
						<article class="card p-5">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div class="min-w-0">
									<p class="label mb-2 text-accent-600 dark:text-accent-300">Élection de club</p>
									<h3 class="truncate text-base font-semibold">{group.title}</h3>
									<p class="mt-1 text-xs text-muted">
										{formatDate(group.createdAt)} · {group.uuid}
									</p>
									{#if sharedScheduleText}
										<p class="mt-1 text-xs text-muted">{sharedScheduleText}</p>
									{/if}
								</div>

								<div class="flex flex-wrap items-center gap-2">
									<form method="POST" action="?/toggleGroup">
										<input type="hidden" name="uuid" value={group.uuid} />
										<input type="hidden" name="is_open" value={(!groupIsOpen(group)).toString()} />
										<button type="submit" class="btn btn-outline btn-sm">
											{groupIsOpen(group) ? 'Clôturer' : 'Ouvrir'}
										</button>
									</form>

									<form
										method="POST"
										action="?/deleteGroup"
										onsubmit={(event) => {
											if (
												!confirm(
													`Supprimer le groupe « ${group.title} » et ses ${group.elections.length} scrutins ?`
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
							</div>

							<ul class="mt-4 divide-y divide-line border-t border-line">
								{#each group.elections as election (election.uuid)}
									<li class="flex flex-wrap items-center justify-between gap-3 py-2.5">
										<span class="flex flex-wrap items-center gap-2 text-sm">
											<span class="font-medium">
												{roleLabel(election.role) || election.title}
											</span>
											<StatusBadge {election} />
										</span>
										<span class="flex items-center gap-3 text-xs">
											<a href={`/admin/elections/${election.uuid}/edit`} class="link font-medium">
												Modifier
											</a>
											{#if election.manualCandidacies}
												<a
													href={`/admin/elections/${election.uuid}/candidacies`}
													class="link font-medium"
												>
													Candidats
												</a>
											{/if}
											{#if resultsAvailable(election)}
												<a
													href={`/admin/elections/${election.uuid}/results`}
													class="link font-medium"
												>
													Résultats
												</a>
											{/if}
										</span>
									</li>
									<li class="py-1 text-xs text-muted">
										Vote : {audienceSummary(data.userGroups, election.voterGroupUuids)} · Candidatures
										: {candidateAudienceSummary(election, data.userGroups)}
										{#if !sharedScheduleText && (election.opensAt || election.closesAt)}
											<span class="block">{scheduleSummary(election)}</span>
										{/if}
									</li>
								{/each}
							</ul>
						</article>
					{/each}
				</div>
			</section>
		{/if}

		{#if standalone.length > 0}
			<section>
				<h2 class="label mb-3">Élections ({standalone.length})</h2>
				<div class="space-y-3">
					{#each standalone as election (election.uuid)}
						<article class="card p-5">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div class="min-w-0">
									<div class="mb-2 flex flex-wrap items-center gap-2">
										<StatusBadge {election} />
									</div>
									<h3 class="truncate text-base font-semibold">{election.title}</h3>
									<p class="mt-1 text-xs text-muted">
										{formatDate(election.createdAt)} · {election.uuid}
									</p>
									<p class="mt-1 text-xs text-muted">
										Vote : {audienceSummary(data.userGroups, election.voterGroupUuids)} · Candidatures
										: {candidateAudienceSummary(election, data.userGroups)}
									</p>
									{#if election.opensAt || election.closesAt}
										<p class="mt-1 text-xs text-muted">{scheduleSummary(election)}</p>
									{/if}
								</div>

								<div class="flex flex-wrap items-center gap-2">
									<form method="POST" action="?/toggle">
										<input type="hidden" name="uuid" value={election.uuid} />
										<input type="hidden" name="is_open" value={(!election.isOpen).toString()} />
										<button type="submit" class="btn btn-outline btn-sm">
											{election.isOpen ? 'Clôturer' : 'Ouvrir'}
										</button>
									</form>

									<a href={`/admin/elections/${election.uuid}/edit`} class="btn btn-outline btn-sm">
										Modifier
									</a>

									{#if election.manualCandidacies}
										<a
											href={`/admin/elections/${election.uuid}/candidacies`}
											class="btn btn-outline btn-sm"
										>
											Candidats
										</a>
									{/if}

									{#if resultsAvailable(election)}
										<a
											href={`/admin/elections/${election.uuid}/results`}
											class="btn btn-outline btn-sm"
										>
											Résultats
										</a>
									{/if}

									<form
										method="POST"
										action="?/delete"
										onsubmit={(event) => {
											if (
												!confirm(
													`Supprimer définitivement « ${election.title} » ? Les votes et candidatures seront supprimés ; les emails déjà envoyés restent dans l'historique.`
												)
											) {
												event.preventDefault();
											}
										}}
									>
										<input type="hidden" name="uuid" value={election.uuid} />
										<button type="submit" class="btn btn-danger btn-sm">Supprimer</button>
									</form>
								</div>
							</div>
						</article>
					{/each}
				</div>
			</section>
		{/if}
	{/if}
</div>
