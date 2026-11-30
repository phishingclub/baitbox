<script>
	// A sortable table header cell. Clicking asks the parent to sort by `column`;
	// the parent owns sortKey/sortDir and toggles direction. Shows a chevron and
	// sets aria-sort for the active column.
	let { label, column, sortKey, sortDir, onsort, align = 'left' } = $props();
	const active = $derived(sortKey === column);
	const ariaSort = $derived(active ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none');
</script>

<th class="px-4 py-3 font-semibold {align === 'right' ? 'text-right' : 'text-left'}" aria-sort={ariaSort}>
	<button
		type="button"
		onclick={() => onsort(column)}
		aria-label={`Sort by ${label}`}
		class="group inline-flex select-none items-center gap-1 rounded-sm font-semibold hover:text-slate-900 focus:outline-none focus-visible:ring-2 focus-visible:ring-cta-blue dark:hover:text-white"
		>{label}<svg
			class="h-3.5 w-3.5 shrink-0 transition-opacity {active ? 'opacity-80' : 'opacity-0 group-hover:opacity-40'} {active && sortDir === 'desc' ? 'rotate-180' : ''}"
			viewBox="0 0 20 20"
			fill="currentColor"
			aria-hidden="true"><path fill-rule="evenodd" d="M14.77 12.79a.75.75 0 0 1-1.06-.02L10 8.832 6.29 12.77a.75.75 0 1 1-1.08-1.04l4.25-4.5a.75.75 0 0 1 1.08 0l4.25 4.5a.75.75 0 0 1-.02 1.06Z" clip-rule="evenodd" /></svg
		></button
	>
</th>
