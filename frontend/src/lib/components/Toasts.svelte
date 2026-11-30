<script>
	import { fly } from 'svelte/transition';
	import { toastStore } from '$lib/stores/toast.svelte.js';
	import { motionDuration } from '$lib/utils/motion.js';
	// every toast sits on the same neutral surface; only a small line icon carries
	// the color of its kind.
	const ICON = {
		success: { d: 'm4.5 12.75 6 6 9-13.5', c: 'text-emerald-500' },
		error: { d: 'M6 18 18 6M6 6l12 12', c: 'text-red-500' },
		info: { d: 'm11.25 11.25.041-.02a.75.75 0 0 1 1.063.852l-.708 2.836a.75.75 0 0 0 1.063.853l.041-.021M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9-3.75h.008v.008H12V8.25Z', c: 'text-cta-blue dark:text-highlight-blue' }
	};
	const iconOf = (t) => ICON[t] ?? ICON.info;
</script>

<div class="pointer-events-none fixed bottom-4 right-4 z-[80] flex w-[calc(100%-2rem)] max-w-sm flex-col gap-2">
	{#each toastStore.items as t (t.id)}
		{@const ic = iconOf(t.type)}
		<div
			transition:fly={{ y: 12, duration: motionDuration(150) }}
			role={t.type === 'error' ? 'alert' : 'status'}
			aria-live={t.type === 'error' ? 'assertive' : 'polite'}
			class="pointer-events-auto flex items-center gap-3 rounded-md border border-gray-200 bg-pleasant-gray px-3 py-2.5 text-sm text-slate-700 shadow-lg dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
		>
			<svg class="h-5 w-5 shrink-0 {ic.c}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={ic.d} /></svg>
			<span class="min-w-0 flex-1 select-text break-words first-letter:uppercase">{t.message}</span>
			<button
				type="button"
				onclick={() => toastStore.remove(t.id)}
				aria-label="Dismiss"
				class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-md text-gray-500 hover:bg-gray-200 hover:text-gray-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-cta-blue dark:text-gray-400 dark:hover:bg-gray-700 dark:hover:text-white"
			>
				<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" /></svg>
			</button>
		</div>
	{/each}
</div>
