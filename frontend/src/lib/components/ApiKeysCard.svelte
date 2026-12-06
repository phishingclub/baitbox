<script>
	// The API keys card. It lists the signed in operator's own keys, creates a new
	// one in a modal and shows the full key once, and deletes a key after a confirm.
	// Creating a key asks the operator to confirm it is them first.
	import { onMount } from 'svelte';
	import { api } from '$lib/api/api.js';
	import { toast } from '$lib/stores/toast.svelte.js';
	import { askConfirm } from '$lib/stores/confirm.svelte.js';
	import Button from '$lib/components/Button.svelte';
	import Card from '$lib/components/Card.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import ErrorCard from '$lib/components/ErrorCard.svelte';
	import Field from '$lib/components/Field.svelte';
	import Help from '$lib/components/Help.svelte';
	import Modal from '$lib/components/Modal.svelte';
	import RelTime from '$lib/components/RelTime.svelte';
	import Skeleton from '$lib/components/Skeleton.svelte';
	import StatusPill from '$lib/components/StatusPill.svelte';
	import StepUpDialog from '$lib/components/StepUpDialog.svelte';

	let { class: cls = '' } = $props();

	const expiryOptions = [
		{ value: 30, label: '30 days' },
		{ value: 90, label: '90 days' },
		{ value: 365, label: '1 year' },
		{ value: 0, label: 'No expiry' }
	];
	const formId = `apikey-${Math.random().toString(36).slice(2, 8)}`;

	let keys = $state([]);
	let loaded = $state(false);
	let loadError = $state('');
	let stepUp = $state(null);

	let createOpen = $state(false);
	let form = $state({ name: '', expiresInDays: 90 });
	let busy = $state(false);
	let fresh = $state(''); // the full key, shown once after create

	async function load() {
		loadError = '';
		const res = await api.apiKeys.list();
		if (res.ok) keys = res.data?.keys || [];
		else loadError = res.error || 'Could not load API keys';
		loaded = true;
	}
	onMount(load);

	// the server rejects a key past its expiry, so the list shows it as expired.
	function isExpired(s) {
		if (!s) return false;
		const d = new Date(s);
		return !isNaN(d) && d.getTime() < Date.now();
	}

	function openCreate() {
		form = { name: '', expiresInDays: 90 };
		fresh = '';
		createOpen = true;
	}
	// closing the modal drops the full key from the page
	function closeCreate() {
		createOpen = false;
		fresh = '';
	}

	async function create() {
		if (busy) return;
		const name = form.name.trim();
		if (!name) {
			toast('Name is required', 'error');
			return;
		}
		busy = true;
		// a key is a credential, so the server asks for a fresh proof of identity
		// first. null means the operator cancelled that prompt.
		const res = await stepUp.withStepUp(() =>
			api.apiKeys.create({ name, expiresInDays: Number(form.expiresInDays) || 0 })
		);
		busy = false;
		if (!res) return;
		if (res.ok) {
			fresh = res.data.key;
			// the modal may have been closed while the identity prompt was open
			createOpen = true;
			await load();
		} else {
			toast(res.error || 'Could not create API key', 'error');
		}
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(fresh);
			toast('Copied to clipboard', 'success');
		} catch (_) {
			toast('Copy failed; select it manually', 'error');
		}
	}

	async function remove(k) {
		if (
			!(await askConfirm({
				title: 'Delete API key',
				body: `Delete API key "${k.name}"? Anything using it stops working immediately. This cannot be undone.`,
				confirmLabel: 'Delete'
			}))
		)
			return;
		const res = await stepUp.withStepUp(() => api.apiKeys.remove(k.id));
		if (!res) return;
		if (res.ok) {
			toast('API key deleted', 'success');
			await load();
		} else toast(res.error || 'Could not delete API key', 'error');
	}
</script>

<Card padding="none" class="overflow-hidden {cls}">
	<div class="flex flex-wrap items-start justify-between gap-4 p-6">
		<div class="min-w-0 flex-1 basis-72">
			<div class="flex items-center gap-2">
				<h3 class="pc-card-title">API Keys</h3>
				<Help title="API keys">
					<p>An API key lets a script work with packages without your password or passkey. Send it with each request as <code>Authorization: Bearer &lt;key&gt;</code>.</p>
					<p>A key acts as you, for package work only: publishing and updating packages, yanking versions, listing and creating namespaces, and tag colors. It cannot manage operators, tokens, passkeys, passwords, updates or other keys.</p>
					<p>A key works until it expires or you delete it. Changing your password or second factors does not remove it, so delete any key you do not recognise. A namespace created with a key is private.</p>
					<p>The full key is shown once, when you create it.</p>
				</Help>
			</div>
		</div>
		<Button variant="secondary" onclick={openCreate}>Create API key</Button>
	</div>

	<div class="border-t border-gray-200 dark:border-gray-700">
		{#if !loaded}
			<Skeleton rows={2} />
		{:else if loadError}
			<ErrorCard bare message={loadError} onretry={load} />
		{:else if keys.length === 0}
			<EmptyState message="No API keys yet." />
		{:else}
			<div class="overflow-x-auto">
				<table class="w-full text-sm">
					<thead class="pc-thead">
						<tr>
							<th class="text-left px-4 py-3">Name</th>
							<th class="text-left px-4 py-3">Prefix</th>
							<th class="text-left px-4 py-3">Created</th>
							<th class="text-left px-4 py-3">Expires</th>
							<th class="text-left px-4 py-3">Last used</th>
							<th class="px-4 py-3"><span class="sr-only">Actions</span></th>
						</tr>
					</thead>
					<tbody>
						{#each keys as k (k.id)}
							<tr class="border-t border-gray-200 text-slate-700 hover:bg-pleasant-gray dark:border-gray-700 dark:text-gray-200 dark:hover:bg-gray-800/40">
								<td class="px-4 py-3 font-medium text-slate-800 dark:text-gray-100">{k.name}</td>
								<td class="px-4 py-3"><code class="text-xs text-slate-600 dark:text-gray-300">{k.prefix}…</code></td>
								<td class="px-4 py-3 whitespace-nowrap"><RelTime value={k.createdAt} /></td>
								<td class="px-4 py-3 whitespace-nowrap">
									{#if isExpired(k.expiresAt)}
										<StatusPill tone="expired">Expired</StatusPill>
									{:else}
										<RelTime value={k.expiresAt} fallback="Never" />
									{/if}
								</td>
								<td class="px-4 py-3 whitespace-nowrap {k.lastUsedAt ? '' : 'pc-muted'}"><RelTime value={k.lastUsedAt} fallback="Never" /></td>
								<td class="px-4 py-2 text-right whitespace-nowrap">
									<Button variant="danger" size="xs" ariaLabel={`Delete API key ${k.name}`} onclick={() => remove(k)}>Delete</Button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>
</Card>

<Modal bind:open={createOpen} title={fresh ? 'API key created' : 'Create API key'} onclose={closeCreate}>
	{#if fresh}
		<div class="flex flex-wrap items-center gap-2">
			<code class="min-w-0 flex-1 break-all rounded-md bg-grayblue-light px-3 py-2 text-sm text-slate-800 dark:bg-gray-900 dark:text-gray-100">{fresh}</code>
			<Button variant="primary" onclick={copy}>Copy</Button>
		</div>
		<p class="mt-2 text-sm pc-muted">Only the hash is stored. Copy it now; you cannot see it again.</p>
		<p class="mt-4 pc-desc">Send it with each request as a header:</p>
		<code class="mt-1 block rounded-md bg-grayblue-light px-3 py-2 text-xs text-slate-800 dark:bg-gray-900 dark:text-gray-100">Authorization: Bearer &lt;key&gt;</code>
	{:else}
		<form id={formId} class="space-y-4" onsubmit={(e) => { e.preventDefault(); create(); }}>
			<Field label="Name">
				<input bind:value={form.name} maxlength="128" autocomplete="off" placeholder="e.g. ci push" class="pc-control" />
			</Field>
			<Field label="Expires">
				<select bind:value={form.expiresInDays} class="pc-control">
					{#each expiryOptions as o}
						<option value={o.value}>{o.label}</option>
					{/each}
				</select>
			</Field>
		</form>
	{/if}
	{#snippet footer()}
		{#if fresh}
			<Button variant="primary" onclick={closeCreate}>Done</Button>
		{:else}
			<Button variant="secondary" onclick={closeCreate}>Cancel</Button>
			<Button variant="primary" type="submit" form={formId} disabled={busy || !form.name.trim()}>{busy ? 'Creating…' : 'Create API key'}</Button>
		{/if}
	{/snippet}
</Modal>

<StepUpDialog bind:this={stepUp} />
