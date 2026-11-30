<script>
	// A small outlined "?" badge (matching the phishingclub heading help) that opens a
	// modal with short, to the point help instead of linking out to docs. Pass the help
	// body as children; title names the modal.
	import { fade } from 'svelte/transition';
	import { motionDuration } from '$lib/utils/motion.js';
	import { tick } from 'svelte';

	let { title = 'Help', children } = $props();

	let open = $state(false);
	let closeBtn = $state(null);
	let prevFocus = null;

	function openHelp() {
		prevFocus = document.activeElement;
		open = true;
		tick().then(() => closeBtn?.focus());
	}
	function close() {
		open = false;
		if (prevFocus && typeof prevFocus.focus === 'function') prevFocus.focus();
	}
	function onKey(e) {
		if (e.key === 'Escape') {
			e.preventDefault();
			close();
		}
	}

	$effect(() => {
		if (!open) return;
		document.body.style.overflow = 'hidden';
		window.addEventListener('keydown', onKey);
		return () => {
			window.removeEventListener('keydown', onKey);
			document.body.style.overflow = '';
		};
	});
</script>

<button
	type="button"
	onclick={openHelp}
	title={`Help: ${title}`}
	aria-label={`Help: ${title}`}
	class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded-full border border-gray-400 text-[10px] font-medium leading-none text-gray-500 transition-colors hover:border-cta-blue hover:text-cta-blue focus:outline-none focus-visible:ring-2 focus-visible:ring-cta-blue dark:border-gray-500 dark:text-gray-400 dark:hover:border-highlight-blue dark:hover:text-highlight-blue"
>?</button>

{#if open}
	<div
		transition:fade={{ duration: motionDuration(120) }}
		class="fixed inset-0 z-40 bg-pc-darkblue/70 dark:bg-black/70"
		onclick={close}
		aria-hidden="true"
	></div>
	<div
		class="fixed inset-0 z-50 flex items-center justify-center p-4"
		role="dialog"
		aria-modal="true"
		aria-labelledby="help-title"
	>
		<div
			class="flex max-h-[85vh] w-full max-w-lg flex-col overflow-hidden rounded-md bg-white shadow-2xl ring-1 ring-white/10 dark:bg-gray-800"
		>
			<div class="flex shrink-0 items-center justify-between gap-3 bg-cta-blue py-3 pl-5 pr-2 text-white sm:pl-6">
				<h2 id="help-title" class="min-w-0 break-words text-lg font-semibold uppercase sm:text-xl">{title}</h2>
				<button
					bind:this={closeBtn}
					type="button"
					onclick={close}
					aria-label="Close help"
					class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md transition hover:bg-white/15 focus:outline-none focus-visible:ring-2 focus-visible:ring-white"
				><svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.25" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" /></svg></button>
			</div>
			<div class="help-body overflow-y-auto px-5 py-5 text-sm leading-relaxed text-slate-700 dark:text-gray-200 sm:px-6">
				{@render children?.()}
			</div>
		</div>
	</div>
{/if}

<style>
	/* readable rhythm for help content without each caller repeating classes */
	.help-body :global(p + p) {
		margin-top: 0.75rem;
	}
	.help-body :global(ul) {
		margin-top: 0.5rem;
		list-style: disc;
		padding-left: 1.1rem;
	}
	.help-body :global(li + li) {
		margin-top: 0.3rem;
	}
	.help-body :global(code) {
		border-radius: 0.25rem;
		background-color: #ebeaf9; /* grayblue-light */
		padding: 0.05rem 0.3rem;
		font-size: 0.8125rem;
	}
	:global(.dark) .help-body :global(code) {
		background-color: rgb(17 24 39);
	}
	.help-body :global(strong) {
		font-weight: 600;
		color: rgb(17 24 39);
	}
	:global(.dark) .help-body :global(strong) {
		color: rgb(255 255 255);
	}
</style>
