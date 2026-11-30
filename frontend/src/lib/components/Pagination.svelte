<script>
	// Shared list footer: "showing x to y of n" plus previous and next. Works for both
	// client paginated lists and server paged ones; the parent handles the page
	// change through onchange(nextPageNum). Renders nothing until there is more
	// than one page.
	let { pageNum, pageSize, total, onchange } = $props();
	const totalPages = $derived(Math.max(1, Math.ceil(total / pageSize)));
	const from = $derived(total === 0 ? 0 : (pageNum - 1) * pageSize + 1);
	const to = $derived(Math.min(pageNum * pageSize, total));
</script>

{#if total > pageSize}
	<nav aria-label="Pagination" class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-200 px-4 py-3 text-sm dark:border-gray-700">
		<span class="pc-muted">Showing {from} to {to} of {total.toLocaleString()}</span>
		<div class="flex items-center gap-2">
			<button type="button" aria-label="Previous page" title="Previous page" onclick={() => onchange(Math.max(1, pageNum - 1))} disabled={pageNum === 1} class="pc-pager-btn">
				<svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" d="M12.79 5.23a.75.75 0 0 1-.02 1.06L8.832 10l3.938 3.71a.75.75 0 1 1-1.04 1.08l-4.5-4.25a.75.75 0 0 1 0-1.08l4.5-4.25a.75.75 0 0 1 1.06.02Z" clip-rule="evenodd" /></svg>
			</button>
			<span aria-current="page" class="inline-flex h-9 items-center whitespace-nowrap rounded-md bg-grayblue-light px-3 text-slate-700 dark:bg-gray-800 dark:text-gray-200">Page {pageNum} of {totalPages}</span>
			<button type="button" aria-label="Next page" title="Next page" onclick={() => onchange(Math.min(totalPages, pageNum + 1))} disabled={pageNum >= totalPages} class="pc-pager-btn">
				<svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" d="M7.21 14.77a.75.75 0 0 1 .02-1.06L11.168 10 7.23 6.29a.75.75 0 1 1 1.04-1.08l4.5 4.25a.75.75 0 0 1 0 1.08l-4.5 4.25a.75.75 0 0 1-1.06-.02Z" clip-rule="evenodd" /></svg>
			</button>
		</div>
	</nav>
{/if}
