import { fail, redirect } from '@sveltejs/kit';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import type { Actions } from './$types';

export const actions: Actions = {
	default: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const title = String(form.get('title') ?? '').trim();
		const description = String(form.get('description') ?? '').trim();
		const isLiveResults = form.get('is_live_results') === 'on';
		const isGroup = form.get('is_group') === 'on';

		if (!title) {
			return fail(400, {
				message: isGroup ? 'Le nom du club est obligatoire.' : 'Le titre est obligatoire.',
				title,
				description,
				isLiveResults,
				isGroup
			});
		}

		const response = await apiFetch(event, isGroup ? '/election-groups' : '/elections', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({
				title,
				description,
				is_live_results: isLiveResults
			})
		});

		if (!response.ok) {
			return fail(response.status, {
				message: await readApiError(response),
				title,
				description,
				isLiveResults,
				isGroup
			});
		}

		throw redirect(303, '/admin/elections');
	}
};
