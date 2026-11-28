import { loadElectionOverview } from '$lib/server/elections';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	return loadElectionOverview(event);
};
