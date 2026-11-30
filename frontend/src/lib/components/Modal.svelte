<script>
	// One modal shell for every dialog: a fading backdrop, a centered panel with a
	// blue title bar and a close button, body scroll lock, a focus trap, initial focus
	// and Escape to close. The width is capped by size and the panel is centered, never
	// stretched edge to edge. open is bindable so a page drives it with a boolean.
	import { fade } from 'svelte/transition';
	import { motionDuration } from '$lib/utils/motion.js';
	import { tick } from 'svelte';

	let {
		open = $bindable(false),
		title = '',
		size = 'md',
		onclose = undefined,
		children,
		footer
	} = $props();

	const SIZE = { sm: 'max-w-md', md: 'max-w-lg', lg: 'max-w-2xl' };
	const titleId = `modal-${Math.random().toString(36).slice(2, 8)}`;
	let dialogEl = $state(null);
	let prevFocus = null;

	function close() {
		open = false;
		onclose?.();
	}
	function focusable() {
		if (!dialogEl) return [];
		return Array.from(
			dialogEl.querySelectorAll(
				'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
			)
		);
	}
	function onKey(e) {
		if (e.key === 'Escape') {
			e.preventDefault();
			close();
			return;
		}
		if (e.key === 'Tab') {
			const els = focusable();
			if (!els.length) return;
			const first = els[0];
			const last = els[els.length - 1];
			if (e.shiftKey && document.activeElement === first) {
				e.preventDefault();
				last.focus();
			} else if (!e.shiftKey && document.activeElement === last) {
				e.preventDefault();
				first.focus();
			}
		}
	}

	$effect(() => {
		if (!open) return;
		prevFocus = document.activeElement;
		document.body.style.overflow = 'hidden';
		window.addEventListener('keydown', onKey);
		// the first control in the body gets focus, not the close button in the title bar
		tick().then(() => (focusable().find((el) => !el.hasAttribute('data-close')) ?? focusable()[0])?.focus());
		return () => {
			window.removeEventListener('keydown', onKey);
			document.body.style.overflow = '';
			if (prevFocus && typeof prevFocus.focus === 'function') prevFocus.focus();
		};
	});
</script>

{#if open}
	<div
		transition:fade={{ duration: motionDuration(120) }}
		class="fixed inset-0 z-40 bg-pc-darkblue/70 dark:bg-black/70"
		onclick={close}
		aria-hidden="true"
	></div>
	<div class="pointer-events-none fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-4" role="dialog" aria-modal="true" aria-labelledby={title ? titleId : undefined}>
		<div
			bind:this={dialogEl}
			class="pointer-events-auto flex max-h-full w-full {SIZE[size] ?? SIZE.md} flex-col overflow-hidden rounded-md bg-white shadow-2xl ring-1 ring-white/10 dark:bg-gray-800"
		>
			<div class="flex shrink-0 items-center justify-between gap-3 bg-cta-blue py-3 pl-5 pr-2 text-white sm:pl-6">
				<h2 id={titleId} class="min-w-0 break-words text-lg font-semibold uppercase sm:text-xl">{title}</h2>
				<button
					type="button"
					data-close
					onclick={close}
					aria-label="Close"
					class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md transition hover:bg-white/15 focus:outline-none focus-visible:ring-2 focus-visible:ring-white"
				>
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.25" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" /></svg>
				</button>
			</div>
			<div class="min-h-0 overflow-y-auto px-5 py-5 sm:px-6">{@render children?.()}</div>
			{#if footer}
				<div class="flex shrink-0 flex-wrap justify-end gap-2 border-t border-gray-200 px-5 py-4 dark:border-gray-700 sm:px-6">{@render footer()}</div>
			{/if}
		</div>
	</div>
{/if}
