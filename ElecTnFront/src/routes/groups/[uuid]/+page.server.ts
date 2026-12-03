import { error } from '@sveltejs/kit';
import { normalizeElectionGroup } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const response = await apiFetch(event, `/election-groups/${event.params.uuid}`);
	if (response.status === 404) {
		throw error(404, 'Groupe introuvable');
	}
	if (!response.ok) {
		throw error(502, await readApiError(response));
	}

	return { group: normalizeElectionGroup(await response.json()) };
};
