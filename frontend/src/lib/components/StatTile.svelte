<script>
	// A single count tile: a neutral card with a 1px ring, a small icon chip that
	// carries the color, the label beside it and the number below. Numbers and labels
	// stay neutral. value is formatted by the caller (toLocaleString or a date).
	// icon is a key of ICONS; tone is the text color class the chip takes.
	let { value, label, icon = '', tone = 'text-cta-blue dark:text-highlight-blue', class: cls = '' } = $props();

	const ICONS = {
		namespace: ['M2.25 12.75V12A2.25 2.25 0 0 1 4.5 9.75h15A2.25 2.25 0 0 1 21.75 12v.75m-8.69-6.44-2.12-2.12a1.5 1.5 0 0 0-1.061-.44H4.5A2.25 2.25 0 0 0 2.25 6v12a2.25 2.25 0 0 0 2.25 2.25h15A2.25 2.25 0 0 0 21.75 18V9a2.25 2.25 0 0 0-2.25-2.25h-5.379a1.5 1.5 0 0 1-1.06-.44Z'],
		package: ['m21 7.5-9-5.25L3 7.5m18 0-9 5.25m9-5.25v9l-9 5.25M3 7.5l9 5.25M3 7.5v9l9 5.25m0-9v9'],
		version: ['M6.429 9.75 2.25 12l4.179 2.25m0-4.5 5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0L21.75 12l-4.179 2.25m0 0 4.179 2.25L12 21.75 2.25 16.5l4.179-2.25m11.142 0-5.571 3-5.571-3'],
		download: ['M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3'],
		calendar: ['M6.75 3v2.25M17.25 3v2.25M3 18.75V7.5a2.25 2.25 0 0 1 2.25-2.25h13.5A2.25 2.25 0 0 1 21 7.5v11.25m-18 0A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75m-18 0v-7.5A2.25 2.25 0 0 1 5.25 9h13.5A2.25 2.25 0 0 1 21 11.25v7.5']
	};
	const parts = $derived(ICONS[icon] ?? null);
</script>

<div class="flex h-full min-w-0 flex-col rounded-lg bg-white p-4 ring-1 ring-slate-200 dark:bg-gray-900 dark:ring-gray-600/40 sm:p-5 {cls}">
	<div class="flex min-w-0 items-center gap-3">
		{#if parts}
			<span class="relative inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg {tone}" aria-hidden="true">
				<span class="absolute inset-0 rounded-lg bg-current opacity-[0.14] dark:opacity-20"></span>
				<span class="absolute inset-0 rounded-lg border border-current opacity-25"></span>
				<svg class="relative h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.75">
					{#each parts as d}<path stroke-linecap="round" stroke-linejoin="round" {d} />{/each}
				</svg>
			</span>
		{/if}
		<div class="min-w-0 truncate text-sm font-medium text-slate-700 dark:text-gray-200">{label}</div>
	</div>
	<div class="mt-auto truncate pt-3 text-2xl font-semibold leading-none tabular-nums sm:text-3xl text-pc-darkblue dark:text-gray-100">{value}</div>
</div>
