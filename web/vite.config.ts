import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// In development (`make dev`) the page is served by Vite and calls to /api are
// forwarded to the Go server. In production there is no Vite: the Go binary
// serves both.
const api = process.env.API_URL ?? 'http://127.0.0.1:8080';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			// Plain files, written where the Go binary embeds them from. Any
			// address that is not a file falls back to index.html.
			adapter: adapter({
				pages: '../internal/web/dist',
				assets: '../internal/web/dist',
				fallback: 'index.html'
			})
		})
	],
	server: { proxy: { '/api': { target: api, changeOrigin: false } } }
});
