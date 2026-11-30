<script>
	// A time as a short relative text ("3h ago", "in 2d") with the full local date
	// and time on hover. fallback shows when there is no time. It refreshes once a
	// minute so an open page does not go stale.
	import { shortRelative } from '$lib/utils/shortRelative.js';
	let { value = null, fallback = '', class: cls = '' } = $props();

	let now = $state(Date.now());
	$effect(() => {
		const id = setInterval(() => (now = Date.now()), 60000);
		return () => clearInterval(id);
	});
	const date = $derived(value ? new Date(value) : null);
	const valid = $derived(!!date && !isNaN(date.getTime()));
</script>

{#if valid}
	<time datetime={date.toISOString()} title={date.toLocaleString()} class="whitespace-nowrap {cls}">{shortRelative(date, now)}</time>
{:else}
	<span class={cls}>{fallback}</span>
{/if}
