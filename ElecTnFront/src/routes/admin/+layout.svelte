<script lang="ts">
	import { page } from '$app/state';

	let { children } = $props();

	const tabs = [
		{ href: '/admin/elections', label: 'Élections' },
		{ href: '/admin/groups', label: 'Groupes' },
		{ href: '/admin/users', label: 'Comptes' },
		{ href: '/admin/communication', label: 'Communication' }
	];

	function isActive(href: string): boolean {
		return page.url.pathname === href || page.url.pathname.startsWith(`${href}/`);
	}
</script>

<div class="mb-6 border-b border-line">
	<nav class="-mb-px flex gap-1 text-sm" aria-label="Administration">
		{#each tabs as tab (tab.href)}
			<a
				href={tab.href}
				class="border-b-2 px-3 py-2.5 transition-colors {isActive(tab.href)
					? 'border-accent-600 font-semibold text-ink'
					: 'border-transparent text-muted hover:text-ink'}"
			>
				{tab.label}
			</a>
		{/each}
	</nav>
</div>

{@render children()}
