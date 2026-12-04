import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ mode }) => {
	// Development only: extra hosts accepted by the Vite dev server when testing
	// through a tunnel (ngrok, cloudflared...). Comma-separated.
	const allowedHosts = loadEnv(mode, process.cwd(), 'VITE_')
		.VITE_ALLOWED_HOSTS?.split(',')
		.map((host) => host.trim())
		.filter(Boolean);

	return {
		plugins: [tailwindcss(), sveltekit()],
		...(allowedHosts?.length ? { server: { allowedHosts } } : {})
	};
});
