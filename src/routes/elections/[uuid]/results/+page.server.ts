import { error } from '@sveltejs/kit';
import { normalizeElection, normalizeResults } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;
	const { user } = await parent();

	const electionResponse = await apiFetch(event, `/elections/${params.uuid}`);
	if (electionResponse.status === 404) {
		throw error(404, 'Élection introuvable');
	}
	if (!electionResponse.ok) {
		throw error(502, await readApiError(electionResponse));
	}
	const election = normalizeElection(await electionResponse.json());

	const canView = election.isLiveResults || user?.isAdmin === true;
	if (!canView) {
		throw error(403, 'Les résultats de cette élection ne sont pas publics.');
	}

	const endpoint = user?.isAdmin
		? `/elections/${params.uuid}/results`
		: `/elections/${params.uuid}/live`;

	const resultsResponse = await apiFetch(event, endpoint);
	if (!resultsResponse.ok) {
		throw error(resultsResponse.status, await readApiError(resultsResponse));
	}

	const results = normalizeResults(await resultsResponse.json());

	return { election, results, canPoll: election.isLiveResults };
};
