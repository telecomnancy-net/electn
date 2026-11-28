import { error, fail, redirect } from '@sveltejs/kit';
import { normalizeElection } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const response = await apiFetch(event, `/elections/${event.params.uuid}`);
	if (response.status === 404) {
		throw error(404, 'Élection introuvable');
	}
	if (!response.ok) {
		throw error(502, await readApiError(response));
	}
	return { election: normalizeElection(await response.json()) };
};

export const actions: Actions = {
	default: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const title = String(form.get('title') ?? '').trim();
		const description = String(form.get('description') ?? '').trim();
		const isLiveResults = form.get('is_live_results') === 'on';

		if (!title) {
			return fail(400, {
				message: 'Le titre est obligatoire.',
				title,
				description,
				isLiveResults
			});
		}

		const response = await apiFetch(event, `/elections/${event.params.uuid}`, {
			method: 'PUT',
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
				isLiveResults
			});
		}

		throw redirect(303, '/admin/elections');
	}
};
