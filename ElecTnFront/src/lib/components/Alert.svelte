<script lang="ts">
	let {
		tone = 'info',
		message
	}: {
		tone?: 'info' | 'success' | 'error';
		message: string;
	} = $props();

	const tones = {
		info: 'border-l-accent-600 text-ink',
		success: 'border-l-emerald-600 text-ink',
		error: 'border-l-rose-600 text-rose-800 dark:text-rose-200'
	};

	const classes = $derived(tones[tone]);
</script>

{#if message}
	<div
		class="border border-l-[3px] border-line bg-surface px-4 py-3 text-sm {classes}"
		role={tone === 'error' ? 'alert' : 'status'}
	>
		{message}
	</div>
{/if}
