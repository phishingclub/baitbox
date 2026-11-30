<script>
	// A small label for what kind of thing something is (a package type, a tag), placed
	// after the name. A state uses StatusPill instead: a dot and plain text. Uppercase
	// with no letter spacing, as Titillium splits letters apart at small sizes. colors
	// replaces the default grayblue, for tags whose color is data such as the colors an
	// operator gives registry tags; style carries a custom hex tint.
	let { colors = '', style = undefined, title = undefined, children, class: cls = '' } = $props();
	const palette = $derived(colors || 'bg-grayblue-light text-slate-700 dark:bg-gray-700 dark:text-gray-200');
</script>

<span
	class="inline-flex shrink-0 items-center gap-1 whitespace-nowrap rounded px-2 py-0.5 align-middle text-xs font-semibold uppercase leading-4 {palette} {cls}"
	{style}
	{title}
>
	{@render children?.()}
</span>
