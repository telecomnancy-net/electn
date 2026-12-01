<script lang="ts">
	import { onMount } from 'svelte';

	let {
		opensAt = '',
		closesAt = '',
		opensAtValue = '',
		closesAtValue = ''
	}: {
		opensAt?: string;
		closesAt?: string;
		opensAtValue?: string;
		closesAtValue?: string;
	} = $props();

	let opensInput = $state<HTMLInputElement | null>(null);
	let closesInput = $state<HTMLInputElement | null>(null);
	let opensHidden = $state<HTMLInputElement | null>(null);
	let closesHidden = $state<HTMLInputElement | null>(null);

	// datetime-local has no timezone, so the browser converts the user's local
	// choice to UTC right before submitting. The ISO value is what the API
	// receives; the visible field is the no-JS fallback.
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

	// Write the hidden inputs directly: Svelte state updates are asynchronous
	// and the form may be serialised before a rerender.
	function syncHidden(): void {
		if (opensHidden) opensHidden.value = toIsoValue(opensInput);
		if (closesHidden) closesHidden.value = toIsoValue(closesInput);
	}

	onMount(() => {
		// The server rendered the value in its own timezone. Recompute it in the
		// browser so the input shows the user's wall clock.
		if (opensInput) opensInput.value = toLocalValue(opensAt);
		if (closesInput) closesInput.value = toLocalValue(closesAt);
		syncHidden();
	});
</script>

<div class="space-y-4 border-t border-line pt-5">
	<div>
		<h2 class="text-sm font-medium">Ouverture et fermeture programmées</h2>
		<p class="mt-1 text-sm text-muted">
			Laissez vide pour garder le contrôle manuel. Une clôture programmée ferme le scrutin
			définitivement et ne rouvre pas les candidatures. Un basculement manuel annule la
			programmation correspondante.
		</p>
	</div>

	<div class="grid gap-4 sm:grid-cols-2">
		<div>
			<label for="schedule-opens" class="mb-1.5 block text-sm font-medium">Ouverture</label>
			<input
				id="schedule-opens"
				bind:this={opensInput}
				type="datetime-local"
				name="opens_at_local"
				value={opensAtValue}
				oninput={syncHidden}
				class="field"
			/>
			<input bind:this={opensHidden} type="hidden" name="opens_at" />
		</div>
		<div>
			<label for="schedule-closes" class="mb-1.5 block text-sm font-medium">Fermeture</label>
			<input
				id="schedule-closes"
				bind:this={closesInput}
				type="datetime-local"
				name="closes_at_local"
				value={closesAtValue}
				oninput={syncHidden}
				class="field"
			/>
			<input bind:this={closesHidden} type="hidden" name="closes_at" />
		</div>
	</div>

	<p class="text-xs text-muted">
		Heure locale de votre navigateur. La fermeture doit être postérieure à l'ouverture.
	</p>
</div>
