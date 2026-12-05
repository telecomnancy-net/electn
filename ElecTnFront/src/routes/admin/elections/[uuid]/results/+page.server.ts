import { error } from '@sveltejs/kit';
import { normalizeElection, normalizeResults, resultsAvailable } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const electionResponse = await apiFetch(event, `/elections/${event.params.uuid}`);
	if (electionResponse.status === 404) {
		throw error(404, 'Élection introuvable');
	}
	if (!electionResponse.ok) {
		throw error(502, await readApiError(electionResponse));
	}
	const election = normalizeElection(await electionResponse.json());

	if (!resultsAvailable(election)) {
		throw error(403, "Les résultats seront disponibles une fois l'élection clôturée.");
	}

	const resultsResponse = await apiFetch(event, `/elections/${event.params.uuid}/results`);
	if (!resultsResponse.ok) {
		throw error(resultsResponse.status, await readApiError(resultsResponse));
	}
	const results = normalizeResults(await resultsResponse.json());

	return { election, results };
};
