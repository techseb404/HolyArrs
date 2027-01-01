<script lang="ts">
	// Tells someone about to ask for a movie, or add it, whether it exists in the language they use the app in: a guess at once, then the copies the Sources hold.
	import { appLanguage, t } from '#lib/core/i18n/i18n.svelte.ts';
	import { richMetadata } from '#lib/ui/TitleHero.svelte';
	import { audioLines, hintWord, type AudioAnswer, type AudioHint } from '#lib/ui/audio-words.ts';
	import { serverWords } from '#lib/core/i18n/server-words.ts';
	import { api, message } from '../core/api.ts';
	import { session } from '../core/session.svelte.ts';

	let { tmdb }: { tmdb: string } = $props();

	const EVERY = 2000;
	const TRIES = 60;
	let hint = $state<AudioHint | undefined>();
	let answer = $state<AudioAnswer | null>(null);
	let failed = $state(false);
	let why = $state('');
	const lines = $derived(answer?.state === 'done' ? audioLines(answer, appLanguage()) : null);

	$effect(() => {
		const id = tmdb;
		let live = true;
		let timer: ReturnType<typeof setTimeout> | undefined;
		hint = undefined;
		answer = null;
		failed = false;
		why = '';
		const run = async () => {
			// The details first: they also give the server the movie's name in this language, which the Sources are asked by.
			const rich = await richMetadata(api.get, 'movie', id);
			if (!live) return;
			hint = rich?.audio;
			let got = await api.post<AudioAnswer>('/releases/audio', { tmdb: Number(id) });
			for (let n = 0; live && got.state === 'running' && n < TRIES; n++) {
				await new Promise((done) => (timer = setTimeout(done, EVERY)));
				if (live) got = await api.get<AudioAnswer>(`/releases/audio/${id}`);
			}
			if (!live) return;
			if (got.state === 'done') answer = got;
			else {
				failed = true;
				why = got.reason ?? '';
			}
		};
		run().catch((e) => {
			if (!live) return;
			failed = true;
			why = session.can('manage_library') ? message(e) : '';
		});
		return () => {
			live = false;
			clearTimeout(timer);
		};
	});
</script>

<div class="audio" data-testid="audio-check" aria-live="polite">
	{#if lines}
		<p class="head" class:found={lines.found} class:lacking={!lines.found}>{lines.head}</p>
		{#each lines.dubs as line (line)}<p class="small muted">{line}</p>{/each}
		{#each lines.rest as line (line)}<p class="small muted">{line}</p>{/each}
		{#if !lines.found}<p class="small muted">{t('ui.audio.later')}</p>{/if}
	{:else}
		{#if hint}<p class="head">{hintWord(hint)}</p>{/if}
		<p class="small muted">{failed ? t('ui.audio.failed') : t('ui.audio.checking')}</p>
		{#if why}<p class="small muted">{serverWords(why)}</p>{/if}
	{/if}
</div>

<style>
	.audio { display: grid; gap: 2px; margin: 8px 0; padding: 10px 12px; border-radius: var(--r-btn); background: color-mix(in srgb, var(--text) 5%, transparent); }
	.audio p { margin: 0; }
	.head { font: 600 14px/1.4 var(--font-ui); }
	.head.found { color: var(--ok-text); }
	.head.lacking { color: var(--fail-text); }
</style>
