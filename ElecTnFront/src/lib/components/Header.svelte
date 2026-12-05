<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import type { User } from '$lib/types';

	let { user }: { user: User | null } = $props();
	let dark = $state(false);

	onMount(() => {
		dark = document.documentElement.classList.contains('dark');
	});

	function toggleTheme() {
		dark = !dark;
		document.documentElement.classList.toggle('dark', dark);
		localStorage.setItem('theme', dark ? 'dark' : 'light');
	}

	const links = $derived([
		{ href: '/', label: 'Accueil' },
		{ href: '/elections', label: 'Élections' },
		...(user ? [{ href: '/vote', label: 'Voter' }] : [])
	]);

	function isActive(href: string): boolean {
		return href === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(href);
	}
</script>

<header class="sticky top-0 z-40 border-b border-line bg-surface">
	<div class="mx-auto flex w-full max-w-5xl items-center gap-4 px-4">
		<a href="/" class="flex items-center gap-2.5 py-3 text-sm font-bold tracking-tight">
			<span
				class="flex h-7 w-7 items-center justify-center bg-accent-600 text-[0.6875rem] font-bold text-white"
			>
				ET
			</span>
			<span class="hidden sm:inline">ElectTN</span>
		</a>

		<nav class="flex items-stretch gap-1 text-sm">
			{#each links as link (link.href)}
				<a
					href={link.href}
					class="-mb-px border-b-2 px-3 py-3.5 transition-colors {isActive(link.href)
						? 'border-accent-600 font-semibold text-ink'
						: 'border-transparent text-muted hover:text-ink'}"
				>
					{link.label}
				</a>
			{/each}
			{#if user?.isAdmin}
				<a
					href="/admin/elections"
					class="-mb-px border-b-2 px-3 py-3.5 transition-colors {page.url.pathname.startsWith(
						'/admin'
					)
						? 'border-accent-600 font-semibold text-ink'
						: 'border-transparent text-muted hover:text-ink'}"
				>
					Admin
				</a>
			{/if}
		</nav>

		<div class="ml-auto flex items-center gap-2">
			<button
				type="button"
				onclick={toggleTheme}
				class="flex h-8 w-8 items-center justify-center border border-line text-muted transition-colors hover:border-ink/40 hover:text-ink"
				aria-label={dark ? 'Activer le thème clair' : 'Activer le thème sombre'}
			>
				{#if dark}
					<svg
						class="h-4 w-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						aria-hidden="true"
					>
						<circle cx="12" cy="12" r="4" />
						<path
							d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"
						/>
					</svg>
				{:else}
					<svg
						class="h-4 w-4"
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						aria-hidden="true"
					>
						<path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z" />
					</svg>
				{/if}
			</button>

			{#if user}
				<a
					href="/me"
					class="hidden max-w-40 truncate border-l border-line px-3 py-1.5 text-sm text-muted transition-colors hover:text-ink sm:block"
					title={user.email}
				>
					{user.name || user.email}
				</a>
				<form method="POST" action="/auth/logout">
					<button type="submit" class="btn btn-outline btn-sm">Déconnexion</button>
				</form>
			{:else}
				<a href="/auth/login" class="btn btn-primary btn-sm">Connexion</a>
			{/if}
		</div>
	</div>
</header>
