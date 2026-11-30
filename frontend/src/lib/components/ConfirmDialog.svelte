<script>
	// a styled confirm modal driven by the confirm store, replacing native
	// confirm() for destructive actions. handles escape, overlay click, initial
	// focus, a focus trap between its two buttons, and body scroll lock.
	import { fade } from 'svelte/transition';
	import { motionDuration } from '$lib/utils/motion.js';
	import { tick } from 'svelte';
	import { confirmState, settleConfirm } from '$lib/stores/confirm.svelte.js';
	import Button from '$lib/components/Button.svelte';

	let dialogEl = $state(null);
	let confirmBtn = $state(null);
	let prevFocus = null;
	const destructive = $derived(confirmState.tone !== 'affirmative');

	function focusable() {
		if (!dialogEl) return [];
		return Array.from(dialogEl.querySelectorAll('button:not([disabled])'));
	}

	function onKey(e) {
		if (e.key === 'Escape') {
			e.preventDefault();
			settleConfirm(false);
			return;
		}
		if (e.key === 'Tab') {
			const els = focusable();
			if (els.length === 0) return;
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
		if (!confirmState.open) return;
		prevFocus = document.activeElement;
		document.body.style.overflow = 'hidden';
		window.addEventListener('keydown', onKey);
		tick().then(() => confirmBtn?.focus());
		return () => {
			window.removeEventListener('keydown', onKey);
			document.body.style.overflow = '';
			if (prevFocus && typeof prevFocus.focus === 'function') prevFocus.focus();
		};
	});
</script>

{#if confirmState.open}
	<div
		transition:fade={{ duration: motionDuration(120) }}
		class="fixed inset-0 z-[60] bg-pc-darkblue/70 dark:bg-black/70"
		onclick={() => settleConfirm(false)}
		aria-hidden="true"
	></div>
	<!-- the confirm sits above any open Modal (z-50), so a confirm raised from inside a
	     modal, such as the move or rename dependents warning, is never hidden behind it. -->
	<div class="pointer-events-none fixed inset-0 z-[70] flex items-center justify-center p-3 sm:p-4" role="alertdialog" aria-modal="true" aria-labelledby="confirm-title" aria-describedby={confirmState.body ? 'confirm-body' : undefined}>
		<div bind:this={dialogEl} class="pointer-events-auto flex max-h-full w-full max-w-md flex-col overflow-hidden rounded-md bg-white shadow-2xl ring-1 ring-white/10 dark:bg-gray-800">
			<div class="shrink-0 px-5 py-3 text-white sm:px-6 {destructive ? 'bg-red-700' : 'bg-cta-blue'}">
				<h2 id="confirm-title" class="break-words text-lg font-semibold uppercase sm:text-xl">{confirmState.title}</h2>
			</div>
			{#if confirmState.body}
				<p id="confirm-body" class="min-h-0 overflow-y-auto px-5 py-5 text-sm text-slate-700 dark:text-gray-200 sm:px-6">{confirmState.body}</p>
			{/if}
			<div class="flex shrink-0 flex-wrap justify-end gap-2 border-t border-gray-200 px-5 py-4 dark:border-gray-700 sm:px-6">
				<Button variant="secondary" onclick={() => settleConfirm(false)}>Cancel</Button>
				<Button
					bind:el={confirmBtn}
					variant={destructive ? 'danger-solid' : 'primary'}
					onclick={() => settleConfirm(true)}
				>{confirmState.confirmLabel}</Button>
			</div>
		</div>
	</div>
{/if}
