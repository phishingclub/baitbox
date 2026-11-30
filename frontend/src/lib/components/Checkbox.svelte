<script>
	// onchange fires after checked updates.
	let { checked = $bindable(false), label = '', disabled = false, onchange = undefined, class: cls = '' } = $props();
</script>

<label class="flex items-center gap-2 text-sm {disabled ? 'opacity-50' : 'cursor-pointer'} {cls}">
	<input
		type="checkbox"
		bind:checked
		{disabled}
		onchange={onchange}
		class="h-4 w-4 shrink-0 cursor-pointer rounded accent-cta-blue focus:outline-none focus-visible:ring-2 focus-visible:ring-cta-blue focus-visible:ring-offset-2 dark:accent-highlight-blue"
	/>
	{#if label}<span class="text-slate-700 dark:text-gray-200">{label}</span>{/if}
</label>
