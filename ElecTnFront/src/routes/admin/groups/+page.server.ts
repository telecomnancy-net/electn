import { fail, redirect } from '@sveltejs/kit';
import { requireAdmin } from '$lib/server/auth';
import { apiFetch, readApiError } from '$lib/server/api';
import { loadUserGroups } from '$lib/server/user-groups';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	return { groups: await loadUserGroups(event) };
};

export const actions: Actions = {
	delete: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');

		if (!uuid) {
			return fail(400, { message: 'Groupe invalide.' });
		}

		const response = await apiFetch(event, `/user-groups/${uuid}`, { method: 'DELETE' });
		if (!response.ok) {
			return fail(response.status, { message: await readApiError(response) });
		}

		throw redirect(303, '/admin/groups');
	}
};
