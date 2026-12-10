import { fail, redirect } from '@sveltejs/kit';
import { loadElectionOverview } from '$lib/server/elections';
import { loadUserGroups } from '$lib/server/user-groups';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const [overview, userGroups] = await Promise.all([
		loadElectionOverview(event),
		loadUserGroups(event)
	]);
	return { ...overview, userGroups, deleted: event.url.searchParams.get('deleted') === '1' };
};

export const actions: Actions = {
	toggle: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');
		const isOpen = form.get('is_open') === 'true';

		if (!uuid) {
			return fail(400, { message: 'Élection invalide.' });
		}

		const response = await apiFetch(event, `/elections/${uuid}/open`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ is_open: isOpen })
		});

		if (!response.ok) {
			return fail(response.status, { message: await readApiError(response) });
		}

		throw redirect(303, '/admin/elections');
	},

	delete: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');

		if (!uuid) {
			return fail(400, { message: 'Élection invalide.' });
		}

		const response = await apiFetch(event, `/elections/${uuid}`, { method: 'DELETE' });
		if (!response.ok) {
			return fail(response.status, { message: await readApiError(response) });
		}

		throw redirect(303, '/admin/elections?deleted=1');
	},

	toggleGroup: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');
		const isOpen = form.get('is_open') === 'true';

		if (!uuid) {
			return fail(400, { message: 'Groupe invalide.' });
		}

		const response = await apiFetch(event, `/election-groups/${uuid}/open`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ is_open: isOpen })
		});

		if (!response.ok) {
			return fail(response.status, { message: await readApiError(response) });
		}

		throw redirect(303, '/admin/elections');
	},

	deleteGroup: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');

		if (!uuid) {
			return fail(400, { message: 'Groupe invalide.' });
		}

		const response = await apiFetch(event, `/election-groups/${uuid}`, { method: 'DELETE' });
		if (!response.ok) {
			return fail(response.status, { message: await readApiError(response) });
		}

		throw redirect(303, '/admin/elections');
	}
};
