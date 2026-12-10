<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import Alert from '$lib/components/Alert.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import { announcementStatusLabel, formatDate, roleLabel } from '$lib/domain';
	import type {
		AnnouncementCampaign,
		AnnouncementFailure,
		AnnouncementPreview,
		ElectionRole
	} from '$lib/types';

	let { data, form } = $props();

	const errorMessage = $derived(form && 'message' in form ? (form.message as string) : '');
	const preview = $derived(
		form && 'preview' in form ? (form.preview as AnnouncementPreview) : null
	);
	const detail = $derived(
		form && 'campaign' in form
			? {
					campaign: form.campaign as AnnouncementCampaign,
					failures: (form.failures as AnnouncementFailure[] | undefined) ?? []
				}
			: null
	);

	const defaultSubject = 'Élections ElectTN : vos prochaines actions';
	const subject = $derived(form && 'subject' in form ? String(form.subject ?? '') : defaultSubject);
	const intro = $derived(form && 'intro' in form ? String(form.intro ?? '') : '');
	const selectableElections = $derived(data.elections.filter((election) => election.selectable));
	const selected = $derived(
		form && 'electionUuids' in form
			? ((form.electionUuids as string[] | undefined) ?? [])
			: selectableElections.map((election) => election.uuid)
	);

	const hasActiveCampaign = $derived(
		data.campaigns.some((campaign) => campaign.status === 'queued' || campaign.status === 'sending')
	);

	// Refresh the history while a campaign is being delivered. The worker updates
	// counters independently of the browser.
	$effect(() => {
		if (!hasActiveCampaign) return;

		let stopped = false;
		const timer = setInterval(() => {
			if (document.hidden || stopped) return;
			void invalidateAll();
		}, 5000);

		return () => {
			stopped = true;
			clearInterval(timer);
		};
	});

	function statusTone(status: AnnouncementCampaign['status']): string {
		switch (status) {
			case 'queued':
				return 'text-amber-700 dark:text-amber-300';
			case 'sending':
				return 'text-accent-600 dark:text-accent-300';
			case 'completed':
				return 'text-emerald-700 dark:text-emerald-300';
			default:
				return 'text-red-700 dark:text-red-300';
		}
	}

	function electionLabel(election: {
		title: string;
		role: ElectionRole | '';
		groupTitle: string;
	}): string {
		const role = election.role ? roleLabel(election.role) : '';
		const suffix = [role, election.groupTitle].filter(Boolean).join(' · ');
		return suffix ? `${election.title} (${suffix})` : election.title;
	}
</script>

<svelte:head>
	<title>Communication — Administration ElectTN</title>
</svelte:head>

<header class="border-b border-line pb-4">
	<h1 class="text-2xl font-bold tracking-tight">Communication</h1>
	<p class="mt-1 text-sm text-muted">
		Envoyez un email personnalisé à chaque utilisateur, avec uniquement les élections où il peut
		candidater ou voter.
	</p>
</header>

{#if data.sent}
	<div class="mt-4">
		<Alert
			tone="success"
			message="Campagne lancée. L'envoi continue en arrière-plan, vous pouvez suivre son avancement ci-dessous."
		/>
	</div>
{/if}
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

<div class="mt-6 grid gap-6 lg:grid-cols-[1fr_420px]">
	<section>
		<form method="POST" class="card space-y-5 p-5">
			<div>
				<h2 class="text-base font-semibold">Élections à annoncer</h2>
				<p class="mt-1 text-sm text-muted">
					Seules les élections ouvertes au vote, avec des candidatures ouvertes ou dont l'ouverture
					est programmée sont proposées. Une élection dont les candidatures ne sont pas encore
					ouvertes apparaîtra ici le jour venu.
				</p>
			</div>

			{#if data.elections.length === 0}
				<EmptyState title="Aucune élection à annoncer">
					<p class="text-sm text-muted">
						Ouvrez une élection, laissez une phase de candidature en cours ou programmez son
						ouverture pour pouvoir envoyer une annonce.
					</p>
				</EmptyState>
			{:else}
				<div class="max-h-72 space-y-2 overflow-y-auto border border-line p-3">
					{#each data.elections as election (election.uuid)}
						<label class="flex items-start gap-3 text-sm {election.selectable ? '' : 'opacity-60'}">
							<input
								type="checkbox"
								name="election_uuids"
								value={election.uuid}
								checked={selected.includes(election.uuid)}
								disabled={!election.selectable}
								class="mt-0.5 h-4 w-4 accent-accent-600"
							/>
							<span>
								<span class="block font-medium">{electionLabel(election)}</span>
								<span class="text-xs text-muted">
									{election.isOpen
										? 'Vote ouvert'
										: election.candidacyPhase === 'scheduled'
											? 'Candidatures à venir'
											: election.isUpcoming
												? 'Ouverture prochaine'
												: 'Candidatures ouvertes'}
								</span>
								{#if !election.selectable}
									<span class="block text-xs text-muted">
										Disponible à l'ouverture des candidatures.
									</span>
								{/if}
							</span>
						</label>
					{/each}
				</div>
			{/if}

			<div>
				<label for="subject" class="mb-1.5 block text-sm font-medium">Sujet</label>
				<input
					id="subject"
					name="subject"
					type="text"
					required
					maxlength="200"
					value={subject}
					class="field"
				/>
			</div>

			<div>
				<label for="intro" class="mb-1.5 block text-sm font-medium">
					Introduction <span class="font-normal text-muted">(optionnelle)</span>
				</label>
				<textarea
					id="intro"
					name="intro"
					rows="4"
					maxlength="5000"
					class="field"
					placeholder="Quelques mots pour présenter le scrutin…">{intro}</textarea
				>
			</div>

			<div class="flex flex-wrap gap-2 border-t border-line pt-4">
				<button
					type="submit"
					formaction="?/preview"
					class="btn btn-outline"
					disabled={selectableElections.length === 0}
				>
					Prévisualiser
				</button>
				<button
					type="submit"
					formaction="?/send"
					class="btn btn-primary"
					disabled={selectableElections.length === 0}
					onclick={(event) => {
						if (!confirm('Envoyer cette annonce aux utilisateurs éligibles ?')) {
							event.preventDefault();
						}
					}}
				>
					Envoyer l'annonce
				</button>
			</div>
		</form>

		{#if preview}
			<section class="mt-6">
				<div class="mb-3 flex flex-wrap items-center justify-between gap-3">
					<h2 class="text-base font-semibold">Aperçu</h2>
					<p class="text-sm text-muted">
						{preview.recipientCount} destinataire{preview.recipientCount > 1 ? 's' : ''}
						{#if preview.skippedUserCount > 0}
							· {preview.skippedUserCount} utilisateur{preview.skippedUserCount > 1 ? 's' : ''} sans élection
							éligible
						{/if}
					</p>
				</div>
				{#if preview.recipientCount === 0}
					<Alert
						tone="info"
						message="Aucun utilisateur n'est éligible aux élections sélectionnées : aucun email ne sera envoyé."
					/>
				{/if}
				<div class="card overflow-hidden">
					<p class="border-b border-line px-4 py-3 text-sm">
						<span class="text-muted">Sujet :</span>
						{preview.subject}
					</p>
					<iframe
						title="Aperçu de l'email"
						sandbox=""
						srcdoc={preview.html}
						class="h-[520px] w-full bg-white"
					></iframe>
				</div>
			</section>
		{/if}
	</section>

	<aside class="space-y-6">
		<section>
			<div class="mb-3 flex items-center justify-between gap-3">
				<h2 class="text-base font-semibold">Historique</h2>
				<span class="text-xs text-muted">{data.total} campagne{data.total > 1 ? 's' : ''}</span>
			</div>

			{#if data.campaigns.length === 0}
				<p class="card px-4 py-8 text-center text-sm text-muted">
					Aucune campagne envoyée pour le moment.
				</p>
			{:else}
				<ul class="space-y-3">
					{#each data.campaigns as campaign (campaign.uuid)}
						<li class="card p-4">
							<div class="flex flex-wrap items-start justify-between gap-2">
								<div class="min-w-0">
									<p class="truncate text-sm font-medium">{campaign.subject}</p>
									<p class="mt-1 text-xs text-muted">
										{formatDate(campaign.createdAt)} · {campaign.totalRecipients} destinataire{campaign.totalRecipients >
										1
											? 's'
											: ''}
									</p>
								</div>
								<span class="text-xs font-semibold {statusTone(campaign.status)}">
									{announcementStatusLabel(campaign.status)}
								</span>
							</div>

							<p class="mt-2 text-xs text-muted">
								{campaign.sentCount} envoyé{campaign.sentCount > 1 ? 's' : ''}
								{#if campaign.failedCount > 0}
									· {campaign.failedCount} échec{campaign.failedCount > 1 ? 's' : ''}
								{/if}
							</p>

							{#if campaign.lastError}
								<p class="mt-2 text-xs break-words text-red-700 dark:text-red-300">
									{campaign.lastError}
								</p>
							{/if}

							<div class="mt-3 flex flex-wrap gap-2">
								<form method="POST" action="?/detail">
									<input type="hidden" name="uuid" value={campaign.uuid} />
									<button type="submit" class="btn btn-outline btn-sm">Détail</button>
								</form>
								{#if campaign.failedCount > 0 && campaign.status !== 'sending' && campaign.status !== 'queued'}
									<form method="POST" action="?/retry">
										<input type="hidden" name="uuid" value={campaign.uuid} />
										<button type="submit" class="btn btn-outline btn-sm">
											Relancer les échecs
										</button>
									</form>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		{#if detail}
			<section class="card p-4">
				<div class="flex items-start justify-between gap-2">
					<div>
						<h2 class="text-base font-semibold">Détail de la campagne</h2>
						<p class="mt-1 text-xs text-muted">{detail.campaign.uuid}</p>
					</div>
					<span class="text-xs font-semibold {statusTone(detail.campaign.status)}">
						{announcementStatusLabel(detail.campaign.status)}
					</span>
				</div>

				<dl class="mt-4 grid grid-cols-3 gap-2 text-center text-xs">
					<div class="border border-line p-2">
						<dt class="text-muted">Total</dt>
						<dd class="mt-1 text-base font-semibold">{detail.campaign.totalRecipients}</dd>
					</div>
					<div class="border border-line p-2">
						<dt class="text-muted">Envoyés</dt>
						<dd class="mt-1 text-base font-semibold text-emerald-700 dark:text-emerald-300">
							{detail.campaign.sentCount}
						</dd>
					</div>
					<div class="border border-line p-2">
						<dt class="text-muted">Échecs</dt>
						<dd class="mt-1 text-base font-semibold text-red-700 dark:text-red-300">
							{detail.campaign.failedCount}
						</dd>
					</div>
				</dl>

				{#if detail.failures.length > 0}
					<h3 class="label mt-4">Destinataires en échec</h3>
					<ul class="mt-2 max-h-64 space-y-2 overflow-y-auto text-xs">
						{#each detail.failures as failure (`${failure.email}-${failure.error}`)}
							<li class="border border-line p-2">
								<p class="font-medium">{failure.email}</p>
								<p class="mt-1 break-words text-muted">{failure.error}</p>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="mt-4 text-sm text-muted">Aucun destinataire en échec.</p>
				{/if}
			</section>
		{/if}

		<p class="text-xs text-muted">
			Les emails sont envoyés individuellement : les adresses des autres destinataires ne sont
			jamais visibles. Les utilisateurs sans élection éligible ne reçoivent rien.
		</p>
	</aside>
</div>
