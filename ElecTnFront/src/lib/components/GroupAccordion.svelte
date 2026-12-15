<script lang="ts">
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import { api } from '$lib/api/client';
	import {
		candidacyDisplayName,
		candidacyIsOpen,
		candidacyLogoUrl,
		electionPhase,
		normalizeCandidacy,
		phaseLabel,
		roleLabel
	} from '$lib/domain';
	import type { Candidacy, Election, ElectionGroup } from '$lib/types';

	let { group }: { group: ElectionGroup } = $props();

	type RoleState =
		| { status: 'loading' }
		| { status: 'ready'; candidacies: Candidacy[] }
		| { status: 'error'; message: string };

	let expanded = $state(false);
	let loaded = $state(false);
	let loading = $state(false);
	let roles = $state<Record<string, RoleState>>({});

	const openCount = $derived(group.elections.filter((election) => election.isOpen).length);

	function phaseDot(election: Election): string {
		const phase = electionPhase(election);
		return phase === 'open' ? 'bg-emerald-600' : phase === 'closed' ? 'bg-ink/40' : 'bg-amber-600';
	}

	function initial(candidacy: Candidacy): string {
		const name = candidacyDisplayName(candidacy).trim();
		return name ? name.charAt(0).toUpperCase() : '?';
	}

	async function loadRole(election: Election): Promise<[string, RoleState]> {
		try {
			const response = await api.GET('/elections/{electionUuid}/candidacies', {
				params: { path: { electionUuid: election.uuid } }
			});
			if (!response.response.ok || !response.data) {
				return [
					election.uuid,
					{ status: 'error', message: 'Chargement des candidatures impossible.' }
				];
			}
			return [
				election.uuid,
				{
					status: 'ready',
					candidacies: (response.data.candidacies ?? []).map(normalizeCandidacy)
				}
			];
		} catch {
			return [election.uuid, { status: 'error', message: 'Réseau indisponible.' }];
		}
	}

	async function loadAll() {
		if (loaded || loading) return;
		loading = true;
		roles = Object.fromEntries(
			group.elections.map((election) => [election.uuid, { status: 'loading' } as RoleState])
		);
		const entries = await Promise.all(group.elections.map(loadRole));
		roles = Object.fromEntries(entries);
		loaded = true;
		loading = false;
	}

	async function retry(election: Election) {
		roles = { ...roles, [election.uuid]: { status: 'loading' } };
		const [uuid, state] = await loadRole(election);
		roles = { ...roles, [uuid]: state };
		if (group.elections.every((item) => roles[item.uuid]?.status === 'ready')) {
			loaded = true;
		}
	}

	function handleToggle(event: Event) {
		expanded = (event.currentTarget as HTMLDetailsElement).open;
		if (expanded) void loadAll();
	}
</script>

<details class="card overflow-hidden" ontoggle={handleToggle}>
	<summary
		class="flex cursor-pointer list-none flex-col gap-3 p-5 transition-colors hover:bg-paper focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-600 [&::-webkit-details-marker]:hidden"
	>
		<div class="flex items-start justify-between gap-4">
			<div class="min-w-0">
				<span class="label mb-2 block">Élection de club</span>
				<h2 class="text-base font-semibold text-ink">{group.title}</h2>
				{#if group.description}
					<p class="mt-1 line-clamp-1 text-sm text-muted">
						{group.description}
					</p>
				{/if}
			</div>
			<span class="flex shrink-0 items-center gap-3 pt-1 text-xs text-muted">
				<span>{openCount}/{group.elections.length} ouverts</span>
				<span
					class="text-accent-600 transition-transform duration-200 dark:text-accent-300 {expanded
						? 'rotate-180'
						: ''}"
					aria-hidden="true">▾</span
				>
			</span>
		</div>

		{#if group.elections.length > 0}
			<ul class="flex flex-wrap gap-x-5 gap-y-1.5 text-sm">
				{#each group.elections as election (election.uuid)}
					<li class="flex items-center gap-2">
						<span class="h-1.5 w-1.5 {phaseDot(election)}" aria-hidden="true"></span>
						<span>{roleLabel(election.role) || election.title}</span>
						<span class="text-xs text-muted">{phaseLabel(election)}</span>
						<span class="text-xs text-muted">({election.candidacyCount})</span>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="text-sm text-muted">Aucun scrutin dans ce club.</p>
		{/if}
	</summary>

	<div class="border-t border-line">
		{#if group.elections.length === 0}
			<p class="px-5 py-4 text-sm text-muted">Aucune candidature à afficher.</p>
		{:else}
			<div class="divide-y divide-line">
				{#each group.elections as election (election.uuid)}
					{@const state = roles[election.uuid]}
					<section class="px-5 py-4">
						<div class="mb-3 flex flex-wrap items-center justify-between gap-2">
							<div class="flex flex-wrap items-center gap-2">
								<h3 class="text-sm font-semibold">{roleLabel(election.role) || election.title}</h3>
								<StatusBadge {election} />
							</div>
							<div class="flex flex-wrap items-center gap-3">
								{#if candidacyIsOpen(election)}
									<a href={`/elections/${election.uuid}#candidater`} class="btn btn-primary btn-sm">
										Candidater
									</a>
								{/if}
								<a href={`/elections/${election.uuid}`} class="link text-xs font-medium">
									Ouvrir le scrutin →
								</a>
							</div>
						</div>

						{#if !state || state.status === 'loading'}
							<ul class="space-y-2" aria-hidden="true">
								{#each [0, 1] as row (row)}
									<li class="flex items-center gap-3">
										<span class="h-9 w-9 animate-pulse bg-paper"></span>
										<span class="h-3 w-40 animate-pulse bg-paper"></span>
									</li>
								{/each}
							</ul>
							<p class="sr-only">Chargement des candidatures…</p>
						{:else if state.status === 'error'}
							<div class="flex flex-wrap items-center gap-3">
								<p class="text-sm text-muted">{state.message}</p>
								<button
									type="button"
									class="btn btn-outline btn-sm"
									onclick={() => retry(election)}
								>
									Réessayer
								</button>
							</div>
						{:else if state.candidacies.length === 0}
							<p class="text-sm text-muted">
								{election.manualCandidacies
									? 'Aucun candidat désigné pour ce rôle.'
									: 'Aucune candidature pour ce rôle.'}
							</p>
						{:else}
							<ul class="space-y-1">
								{#each state.candidacies as candidacy (candidacy.uuid)}
									<li>
										<a
											href={`/elections/${election.uuid}`}
											class="flex items-start gap-3 px-1 py-2 transition-colors hover:bg-paper"
										>
											{#if candidacyLogoUrl(candidacy)}
												<img
													src={candidacyLogoUrl(candidacy)}
													alt=""
													loading="lazy"
													class="h-9 w-9 shrink-0 border border-line object-cover"
												/>
											{:else}
												<span
													class="flex h-9 w-9 shrink-0 items-center justify-center border border-line bg-paper text-sm font-semibold text-muted"
													aria-hidden="true"
												>
													{initial(candidacy)}
												</span>
											{/if}
											<span class="min-w-0">
												<span class="block text-sm font-semibold text-ink">
													{candidacyDisplayName(candidacy)}
												</span>
												{#if candidacy.message}
													<span class="mt-0.5 line-clamp-2 block text-xs text-muted">
														{candidacy.message}
													</span>
												{/if}
											</span>
										</a>
									</li>
								{/each}
							</ul>
						{/if}
					</section>
				{/each}
			</div>
		{/if}
	</div>

	<div class="border-t border-line px-5 py-3 text-xs">
		<a href={`/groups/${group.uuid}`} class="link font-medium">Voir la page du club →</a>
	</div>
</details>
