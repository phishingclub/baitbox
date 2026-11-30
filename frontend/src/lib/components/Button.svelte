<script>
	// The intent is an attribute, not a copied class string, so a destructive action
	// looks the same everywhere. The classes map to the button tiers in app.css.
	// md buttons are UPPERCASE page and card buttons, xs buttons are compact Title Case
	// row and toolbar actions. danger is a red outline; danger-solid is the filled red
	// confirm button inside a modal and is not used on a page.
	let {
		variant = 'secondary',
		size = 'md',
		type = 'button',
		href = null,
		disabled = false,
		title = undefined,
		ariaLabel = undefined,
		class: cls = '',
		onclick = undefined,
		el = $bindable(null),
		children,
		...rest
	} = $props();

	const CLASSES = {
		md: {
			primary: 'pc-btn-primary',
			secondary: 'pc-btn-secondary',
			neutral: 'pc-btn-secondary',
			danger: 'pc-btn-danger',
			'danger-solid': 'pc-btn-danger-solid',
			warn: 'pc-btn-warn',
			blue: 'pc-btn-primary'
		},
		xs: {
			primary: 'pc-btn-xs-blue',
			secondary: 'pc-btn-xs-neutral',
			neutral: 'pc-btn-xs-neutral',
			danger: 'pc-btn-xs-danger',
			'danger-solid': 'pc-btn-xs-danger',
			warn: 'pc-btn-xs-warn',
			blue: 'pc-btn-xs-blue'
		}
	};
	const base = $derived((CLASSES[size] || CLASSES.md)[variant] || (CLASSES[size] || CLASSES.md).secondary);
	const klass = $derived(`${base} ${cls}`.trim());
</script>

{#if href}
	<a
		bind:this={el}
		{href}
		title={title}
		aria-label={ariaLabel}
		aria-disabled={disabled ? 'true' : undefined}
		class="{klass}{disabled ? ' pointer-events-none opacity-40' : ''}"
		{onclick}
		{...rest}
	>{@render children?.()}</a>
{:else}
	<button bind:this={el} {type} {disabled} {title} aria-label={ariaLabel} class={klass} {onclick} {...rest}>{@render children?.()}</button>
{/if}
