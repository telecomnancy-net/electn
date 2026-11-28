import type { RequestEvent } from '@sveltejs/kit';
import { normalizeElection, normalizeElectionGroup } from '$lib/domain';
import type { Election, ElectionGroup } from '$lib/types';
import { apiFetch, readApiError } from './api';

export interface ElectionOverview {
	elections: Election[];
	groups: ElectionGroup[];
	error: string;
}

export async function loadElectionOverview(event: RequestEvent): Promise<ElectionOverview> {
	const [electionsResponse, groupsResponse] = await Promise.all([
		apiFetch(event, '/elections'),
		apiFetch(event, '/election-groups')
	]);

	if (!electionsResponse.ok) {
		return { elections: [], groups: [], error: await readApiError(electionsResponse) };
	}

	const electionsPayload = (await electionsResponse.json().catch(() => null)) as {
		elections?: unknown[];
	} | null;
	const elections = Array.isArray(electionsPayload?.elections)
		? electionsPayload.elections.map(normalizeElection)
		: [];

	let groups: ElectionGroup[] = [];
	if (groupsResponse.ok) {
		const groupsPayload = (await groupsResponse.json().catch(() => null)) as {
			groups?: unknown[];
		} | null;
		groups = Array.isArray(groupsPayload?.groups)
			? groupsPayload.groups.map(normalizeElectionGroup)
			: [];
	}

	return { elections, groups, error: '' };
}
