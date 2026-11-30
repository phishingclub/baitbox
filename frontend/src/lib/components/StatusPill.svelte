<script>
	// The state of a thing as a colored dot and its name in plain text. No pill, no
	// tint, no ring. It has no font size of its own, so it reads at the size of the
	// row around it. tone picks the dot; the label carries the meaning.
	let { tone = 'neutral', title = undefined, children, class: cls = '' } = $props();

	const DOT = {
		on: 'bg-emerald-500',
		active: 'bg-emerald-500',
		public: 'bg-emerald-500',
		off: 'ring-1 ring-inset ring-gray-400 dark:ring-gray-500',
		warn: 'bg-amber-500',
		yanked: 'bg-amber-500',
		private: 'bg-gray-400 dark:bg-gray-500',
		danger: 'bg-red-500',
		revoked: 'bg-red-500',
		expired: 'bg-red-500',
		failed: 'bg-red-500',
		info: 'bg-cta-blue dark:bg-highlight-blue',
		latest: 'bg-cta-blue dark:bg-highlight-blue',
		neutral: 'ring-1 ring-inset ring-gray-400 dark:ring-gray-500'
	};
	// an off state recedes, a state that needs a look stands out
	const TEXT = {
		off: 'text-slate-500 dark:text-gray-400',
		neutral: 'text-slate-500 dark:text-gray-400',
		danger: 'font-semibold text-slate-800 dark:text-gray-100',
		failed: 'font-semibold text-slate-800 dark:text-gray-100',
		warn: 'font-semibold text-slate-800 dark:text-gray-100'
	};
</script>

<span class="inline-flex items-baseline gap-1.5 whitespace-nowrap align-baseline {TEXT[tone] ?? 'text-slate-700 dark:text-gray-200'} {cls}" {title}>
	<span class="h-2 w-2 shrink-0 self-center rounded-full {DOT[tone] ?? DOT.neutral}" aria-hidden="true"></span>
	<span class="inline-block first-letter:uppercase">{@render children?.()}</span>
</span>
