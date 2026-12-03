import type { RequestEvent } from '@sveltejs/kit';
import { normalizeUserGroup } from '$lib/domain';
import type { UserGroup } from '$lib/types';
import { apiFetch } from './api';

// loadUserGroups returns the reusable people groups, used by the admin pages
// and by the election audience selectors. Failures are non-fatal: the pages
// still work with an empty list and show their own error message.
export async function loadUserGroups(event: RequestEvent): Promise<UserGroup[]> {
	const response = await apiFetch(event, '/user-groups');
	if (!response.ok) return [];

	const payload = (await response.json().catch(() => null)) as { groups?: unknown[] } | null;
	return Array.isArray(payload?.groups) ? payload.groups.map(normalizeUserGroup) : [];
}
