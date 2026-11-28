<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		title,
		description = '',
		children
	}: {
		title: string;
		description?: string;
		children?: Snippet;
	} = $props();
</script>

<div class="card px-6 py-12 text-center">
	<h2 class="text-base font-semibold text-ink">{title}</h2>
	{#if description}
		<p class="mx-auto mt-2 max-w-md text-sm text-muted">
			{description}
		</p>
	{/if}
	{#if children}
		<div class="mt-4">
			{@render children()}
		</div>
	{/if}
</div>
