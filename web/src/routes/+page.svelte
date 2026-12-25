<script lang="ts">
	import { api, ApiError, type Health, type Note } from '#lib/api.js';

	// The example page: it proves the whole path works (page, API, database).
	// Replace it with your own.
	let health = $state<Health | null>(null);
	let notes = $state<Note[]>([]);
	let text = $state('');
	let error = $state('');
	let saving = $state(false);
	// Said aloud by screen readers when the list changes.
	let announce = $state('');
	let input = $state<HTMLInputElement>();

	function fail(e: unknown) {
		error = e instanceof Error ? e.message : String(e);
		// No answer at all: stop saying the API is fine.
		if (e instanceof ApiError && e.code === 'network') health = null;
	}

	async function load() {
		try {
			[health, notes] = await Promise.all([api.health(), api.notes.list()]);
			error = '';
		} catch (e) {
			fail(e);
		}
	}

	async function add(event: SubmitEvent) {
		event.preventDefault();
		if (!text.trim() || saving) return;
		saving = true;
		try {
			notes = [await api.notes.create(text), ...notes];
			text = '';
			error = '';
			announce = 'Note added';
		} catch (e) {
			fail(e);
		} finally {
			saving = false;
		}
	}

	async function remove(id: number) {
		try {
			await api.notes.remove(id);
			notes = notes.filter((n) => n.id !== id);
			announce = 'Note deleted';
			// The button that had focus is gone: put focus somewhere useful.
			input?.focus();
		} catch (e) {
			fail(e);
		}
	}

	$effect(() => {
		void load();
	});
</script>

<svelte:head><title>app-template</title></svelte:head>

<main class="mx-auto flex min-h-dvh max-w-xl flex-col gap-8 px-5 py-16">
	<header class="flex items-baseline justify-between gap-4">
		<h1 class="text-2xl font-semibold tracking-tight">app-template</h1>
		<p class="text-sm text-neutral-600 dark:text-neutral-400" aria-live="polite">
			{#if health}
				API {health.status}, {health.version}
			{:else if error}
				API unreachable
			{:else}
				checking the API…
			{/if}
		</p>
	</header>

	<p class="text-neutral-600 dark:text-neutral-400">
		This page is served by the Go binary and reads from its API at
		<code class="rounded bg-neutral-100 px-1.5 py-0.5 text-sm dark:bg-neutral-800">/api/v1</code>.
		The notes below live in SQLite.
	</p>

	<form onsubmit={add} class="flex gap-2">
		<label class="sr-only" for="text">New note</label>
		<input
			id="text"
			bind:value={text}
			bind:this={input}
			maxlength="2000"
			placeholder="Write a note"
			autocomplete="off"
			class="min-w-0 flex-1 rounded-lg border border-neutral-400 bg-transparent px-3 py-2 outline-none placeholder:text-neutral-600 focus-visible:border-neutral-900 focus-visible:ring-2 focus-visible:ring-neutral-900/20 dark:border-neutral-700 dark:placeholder:text-neutral-400 dark:focus-visible:border-neutral-100 dark:focus-visible:ring-neutral-100/20"
		/>
		<button
			disabled={!text.trim() || saving}
			class="rounded-lg bg-neutral-900 px-4 py-2 font-medium text-white transition-colors hover:bg-neutral-700 focus-visible:ring-2 focus-visible:ring-neutral-900/40 focus-visible:outline-none disabled:opacity-40 dark:bg-neutral-100 dark:text-neutral-900 dark:hover:bg-neutral-300"
		>
			Add note
		</button>
	</form>

	{#if error}
		<p
			role="alert"
			class="rounded-lg border border-red-300 bg-red-50 px-3 py-2 text-sm text-red-800 dark:border-red-900 dark:bg-red-950 dark:text-red-200"
		>
			{error}
		</p>
	{/if}

	{#if notes.length}
		<ul
			class="divide-y divide-neutral-200 rounded-lg border border-neutral-200 dark:divide-neutral-800 dark:border-neutral-800"
		>
			{#each notes as note (note.id)}
				<li class="flex items-start gap-3 px-3 py-2.5">
					<div class="min-w-0 flex-1">
						<p class="break-words">{note.text}</p>
						<time class="text-xs text-neutral-600 dark:text-neutral-400" datetime={note.created_at}>
							{new Date(note.created_at).toLocaleString()}
						</time>
					</div>
					<button
						onclick={() => remove(note.id)}
						class="rounded-md px-2.5 py-2 text-sm text-neutral-600 hover:bg-neutral-100 hover:text-red-700 focus-visible:ring-2 focus-visible:ring-neutral-900/30 focus-visible:outline-none dark:text-neutral-400 dark:hover:bg-neutral-800 dark:hover:text-red-400"
						aria-label="Delete note: {note.text}"
					>
						Delete
					</button>
				</li>
			{/each}
		</ul>
	{:else if health && !error}
		<p class="text-sm text-neutral-600 dark:text-neutral-400">
			No notes yet. Add the first one above.
		</p>
	{/if}
	<p class="sr-only" aria-live="polite">{announce}</p>
</main>
