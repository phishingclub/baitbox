<script>
	// a read only code or command block with a copy button in the corner, for
	// things an operator copies to use elsewhere (CLI commands, generated
	// data.yaml). matches the copy affordance on tokens and the registry url.
	import { toast } from '$lib/stores/toast.svelte.js';

	let { code = '', class: extra = '' } = $props();
	let copied = $state(false);
	let timer;

	async function copy() {
		try {
			await navigator.clipboard.writeText(code);
			copied = true;
			clearTimeout(timer);
			timer = setTimeout(() => (copied = false), 1500);
		} catch (_) {
			toast('Copy failed; select it manually', 'error');
		}
	}
</script>

<div class="relative">
	<pre class="overflow-x-auto rounded-md border border-gray-200 bg-pleasant-gray p-3 pr-16 text-xs text-slate-800 dark:border-gray-700 dark:bg-gray-800/60 dark:text-gray-100 {extra}">{code}</pre>
	<button
		type="button"
		onclick={copy}
		class="pc-btn-xs-neutral absolute right-2 top-2"
	>
		{copied ? 'Copied' : 'Copy'}
	</button>
</div>
