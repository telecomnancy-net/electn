<script lang="ts">
	import { onMount } from 'svelte';

	let {
		opensAt = '',
		closesAt = '',
		candidacyOpensAt = '',
		opensAtValue = '',
		closesAtValue = '',
		candidacyOpensAtValue = '',
		showCandidacy = true,
		note = ''
	}: {
		opensAt?: string;
		closesAt?: string;
		candidacyOpensAt?: string;
		opensAtValue?: string;
		closesAtValue?: string;
		candidacyOpensAtValue?: string;
		showCandidacy?: boolean;
		note?: string;
	} = $props();

	// The visible fields stay disabled until the browser can convert the wall
	// clock to an absolute instant: a timezone-less value cannot be resolved on
	// the server, which runs in its own timezone.
	let ready = $state(false);

	// A past vote date is accepted by the API and applied on the next scheduler
	// tick; warn about it instead of silently opening the vote right away.
	let pastDate = $state(false);
	// A past candidacy start needs no scheduler: the window is open immediately.
	let candidacyPastDate = $state(false);

	let opensInput = $state<HTMLInputElement | null>(null);
	let closesInput = $state<HTMLInputElement | null>(null);
	let candidacyOpensInput = $state<HTMLInputElement | null>(null);
	let opensHidden = $state<HTMLInputElement | null>(null);
	let closesHidden = $state<HTMLInputElement | null>(null);
	let candidacyOpensHidden = $state<HTMLInputElement | null>(null);

	// datetime-local has no timezone: turn the user's local choice into the exact
	// instant the API expects.
	function toLocalValue(value: string): string {
		if (!value) return '';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '';
		const pad = (part: number) => String(part).padStart(2, '0');
		return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
	}

	function toIsoValue(input: HTMLInputElement | null): string {
		if (!input?.value) return '';
		const date = new Date(input.value);
		return Number.isNaN(date.getTime()) ? '' : date.toISOString();
	}

	// Only the edited field is written back. The hidden inputs keep the value
	// rendered by the server until then, so saving an unrelated field does not
	// round an existing schedule to the minute.
	function syncOpens(): void {
		if (opensHidden) opensHidden.value = toIsoValue(opensInput);
		refreshPastDate();
	}

	function syncCloses(): void {
		if (closesHidden) closesHidden.value = toIsoValue(closesInput);
		refreshPastDate();
	}

	function syncCandidacyOpens(): void {
		if (candidacyOpensHidden) candidacyOpensHidden.value = toIsoValue(candidacyOpensInput);
		refreshPastDate();
	}

	function isPast(input: HTMLInputElement | null): boolean {
		if (!input?.value) return false;
		const date = new Date(input.value);
		return !Number.isNaN(date.getTime()) && date.getTime() < Date.now();
	}

	function refreshPastDate(): void {
		pastDate = isPast(opensInput) || isPast(closesInput);
		candidacyPastDate = isPast(candidacyOpensInput);
	}

	onMount(() => {
		// The server rendered the wall clock in its own timezone. Recompute it in
		// the browser before handing the field over to the user.
		if (opensInput && opensAt) opensInput.value = toLocalValue(opensAt);
		if (closesInput && closesAt) closesInput.value = toLocalValue(closesAt);
		if (candidacyOpensInput && candidacyOpensAt) {
			candidacyOpensInput.value = toLocalValue(candidacyOpensAt);
		}
		refreshPastDate();
		ready = true;
	});
</script>

<input
	bind:this={candidacyOpensHidden}
	type="hidden"
	name="candidacy_opens_at"
	value={candidacyOpensAt}
/>

{#if showCandidacy}
	<div class="space-y-4 border-t border-line pt-5">
		<div>
			<h2 class="text-sm font-medium">Période de candidatures</h2>
			<p class="mt-1 text-sm text-muted">
				Laissez vide pour ouvrir les candidatures immédiatement. Elles ferment automatiquement à
				l'ouverture du scrutin : il n'y a pas de date de fin distincte.
			</p>
		</div>

		<div class="grid gap-4 sm:grid-cols-2">
			<div>
				<label for="schedule-candidacy-opens" class="mb-1.5 block text-sm font-medium">
					Début des candidatures
				</label>
				<input
					id="schedule-candidacy-opens"
					bind:this={candidacyOpensInput}
					type="datetime-local"
					value={candidacyOpensAtValue}
					disabled={!ready}
					oninput={syncCandidacyOpens}
					class="field"
				/>
			</div>
		</div>

		<p class="text-xs text-muted">Heure locale de votre navigateur.</p>

		{#if candidacyPastDate}
			<p class="text-xs text-muted">Une date déjà passée ouvre les candidatures immédiatement.</p>
		{/if}
	</div>
{/if}

<div class="space-y-4 border-t border-line pt-5">
	<div>
		<h2 class="text-sm font-medium">Ouverture et fermeture programmées</h2>
		<p class="mt-1 text-sm text-muted">
			Laissez vide pour garder le contrôle manuel. Une clôture programmée ferme le scrutin
			définitivement et ne rouvre pas les candidatures. Un basculement manuel annule la
			programmation correspondante. Sans date d'ouverture, la fermeture ne s'applique qu'à un
			scrutin ouvert manuellement avant cette date.
		</p>
	</div>

	<div class="grid gap-4 sm:grid-cols-2">
		<div>
			<label for="schedule-opens" class="mb-1.5 block text-sm font-medium">Ouverture</label>
			<input
				id="schedule-opens"
				bind:this={opensInput}
				type="datetime-local"
				value={opensAtValue}
				disabled={!ready}
				oninput={syncOpens}
				class="field"
			/>
			<input bind:this={opensHidden} type="hidden" name="opens_at" value={opensAt} />
		</div>
		<div>
			<label for="schedule-closes" class="mb-1.5 block text-sm font-medium">Fermeture</label>
			<input
				id="schedule-closes"
				bind:this={closesInput}
				type="datetime-local"
				value={closesAtValue}
				disabled={!ready}
				oninput={syncCloses}
				class="field"
			/>
			<input bind:this={closesHidden} type="hidden" name="closes_at" value={closesAt} />
		</div>
	</div>

	<p class="text-xs text-muted">
		Heure locale de votre navigateur. La fermeture doit être postérieure à l'ouverture.
	</p>

	{#if pastDate}
		<p class="text-xs text-muted">
			Une date déjà passée sera appliquée au prochain passage du planificateur (moins de 15
			secondes).
		</p>
	{/if}

	{#if note}
		<p class="text-xs text-muted">{note}</p>
	{/if}

	<noscript>
		<p class="text-xs text-muted">
			La programmation nécessite JavaScript : sans lui, le navigateur ne peut pas transmettre le
			fuseau horaire. Les dates déjà programmées sont conservées.
		</p>
	</noscript>
</div>
