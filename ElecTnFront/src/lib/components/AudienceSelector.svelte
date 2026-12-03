<script lang="ts">
	import { untrack } from 'svelte';
	import type { UserGroup } from '$lib/types';

	let {
		legend,
		name,
		groups,
		selected = []
	}: {
		legend: string;
		name: string;
		groups: UserGroup[];
		selected?: string[];
	} = $props();

	let mode = $state(untrack(() => (selected.length > 0 ? 'groups' : 'all')));
</script>

<fieldset class="border border-line p-4">
	<legend class="px-1 text-sm font-medium">{legend}</legend>

	<div class="space-y-2 text-sm">
		<label class="flex items-start gap-2.5">
			<input
				type="radio"
				name={`${name}_mode`}
				value="all"
				bind:group={mode}
				class="mt-0.5 h-4 w-4 accent-accent-600"
			/>
			<span>
				<span class="block font-medium">Ouverte à tous</span>
				<span class="text-muted">Toute personne connectée peut agir.</span>
			</span>
		</label>

		<label class="flex items-start gap-2.5">
			<input
				type="radio"
				name={`${name}_mode`}
				value="groups"
				bind:group={mode}
				class="mt-0.5 h-4 w-4 accent-accent-600"
			/>
			<span>
				<span class="block font-medium">Réservée à des groupes</span>
				<span class="text-muted">Membre d'au moins un groupe sélectionné.</span>
			</span>
		</label>
	</div>

	{#if mode === 'groups'}
		<div class="mt-3 space-y-1.5 border-t border-line pt-3 text-sm">
			{#if groups.length === 0}
				<p class="text-muted">
					Aucun groupe disponible.
					<a href="/admin/groups/new" class="link font-medium">Créer un groupe</a>
				</p>
			{:else}
				{#each groups as group (group.uuid)}
					<label class="flex items-center gap-2.5">
						<input
							type="checkbox"
							{name}
							value={group.uuid}
							checked={selected.includes(group.uuid)}
							class="h-4 w-4 accent-accent-600"
						/>
						<span class="min-w-0 flex-1 truncate">{group.name}</span>
						<span class="text-xs text-muted"
							>{group.memberCount} membre{group.memberCount > 1 ? 's' : ''}</span
						>
					</label>
				{/each}
				<p class="pt-1 text-xs text-muted">Aucun groupe coché = ouverte à tous.</p>
			{/if}
		</div>
	{/if}
</fieldset>
