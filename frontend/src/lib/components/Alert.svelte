<script>
	// A short note on something to look at: plain text in a neutral grey box. No
	// icon, no color accent and no tint; the words carry the meaning. variant is kept
	// so callers can say what kind of note it is, and a danger note gets the alert
	// role so a screen reader reads it out. boxed false gives plain text for a note
	// that sits inline under the control it is about.
	let { variant = 'warning', title = '', boxed = true, children, class: cls = '' } = $props();
</script>

<div
	role={variant === 'danger' ? 'alert' : undefined}
	data-tone={variant}
	class="{boxed ? 'pc-note-box' : 'text-sm text-slate-700 dark:text-gray-200'} {cls}"
>
	{#if title}<span class="font-semibold text-slate-800 dark:text-gray-100">{title}</span>{' '}{/if}{@render children?.()}
</div>
