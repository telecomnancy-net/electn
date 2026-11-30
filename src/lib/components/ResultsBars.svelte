<script lang="ts">
	import { formatPercent, resultLogoUrl } from '$lib/domain';
	import type { ResultRow } from '$lib/types';

	let {
		results,
		totalVotes,
		blankVotes = 0,
		blankPercentage = 0
	}: {
		results: ResultRow[];
		totalVotes: number;
		blankVotes?: number;
		blankPercentage?: number;
	} = $props();

	const maxVotes = $derived(Math.max(...results.map((row) => row.voteCount), blankVotes, 0));
</script>

{#if results.length === 0 && blankVotes === 0}
	<p class="text-sm text-muted">Aucun résultat pour le moment.</p>
{:else}
	<div class="space-y-4" aria-live="polite">
		{#each results as row, index (row.candidacyUuid)}
			<div>
				<div class="mb-1.5 flex items-baseline justify-between gap-3 text-sm">
					<span class="flex items-baseline gap-2">
						<span class="w-5 shrink-0 text-xs text-muted tabular-nums">{index + 1}.</span>
						{#if row.hasLogo}
							<img
								src={resultLogoUrl(row)}
								alt=""
								class="h-7 w-7 shrink-0 self-center border border-line object-contain"
							/>
						{/if}
						<span class="font-medium text-ink">{row.candidateName}</span>
					</span>
					<span class="shrink-0 text-muted tabular-nums">
						{row.voteCount} voix · {formatPercent(row.percentage)}
					</span>
				</div>
				<div class="h-2 bg-line/60">
					<div
						class="h-full bg-accent-600 transition-[width] duration-300"
						style={`width: ${maxVotes > 0 ? (row.voteCount / maxVotes) * 100 : 0}%`}
					></div>
				</div>
			</div>
		{/each}

		{#if blankVotes > 0}
			<div>
				<div class="mb-1.5 flex items-baseline justify-between gap-3 text-sm">
					<span class="flex items-baseline gap-2">
						<span class="w-5 shrink-0 text-xs text-muted tabular-nums">—</span>
						<span class="font-medium text-ink">Vote blanc</span>
					</span>
					<span class="shrink-0 text-muted tabular-nums">
						{blankVotes} voix · {formatPercent(blankPercentage)}
					</span>
				</div>
				<div class="h-2 bg-line/60">
					<div
						class="h-full bg-ink/25 transition-[width] duration-300"
						style={`width: ${maxVotes > 0 ? (blankVotes / maxVotes) * 100 : 0}%`}
					></div>
				</div>
			</div>
		{/if}

		<p class="border-t border-line pt-3 text-xs text-muted">
			Total : {totalVotes} vote{totalVotes > 1 ? 's' : ''}{#if blankVotes > 0}, dont
				{blankVotes} blanc{blankVotes > 1 ? 's' : ''}{/if}.
		</p>
	</div>
{/if}
