import { error, fail, redirect } from '@sveltejs/kit';
import { normalizeElection } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import { loadUserGroups } from '$lib/server/user-groups';
import { readSchedule, toLocalInputValue } from '$lib/server/schedule';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const response = await apiFetch(event, `/elections/${event.params.uuid}`);
	if (response.status === 404) {
		throw error(404, 'Élection introuvable');
	}
	if (!response.ok) {
		throw error(502, await readApiError(response));
	}
	const [election, userGroups] = await Promise.all([
		response.json().then(normalizeElection),
		loadUserGroups(event)
	]);
	return {
		election,
		userGroups,
		opensAtValue: toLocalInputValue(election.opensAt),
		closesAtValue: toLocalInputValue(election.closesAt),
		candidacyOpensAtValue: toLocalInputValue(election.candidacyOpensAt)
	};
};

function selectedAudience(form: FormData, name: string): string[] {
	if (String(form.get(`${name}_mode`) ?? 'all') !== 'groups') return [];
	return form.getAll(name).map(String).filter(Boolean);
}

export const actions: Actions = {
	default: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const title = String(form.get('title') ?? '').trim();
		const description = String(form.get('description') ?? '').trim();
		const isLiveResults = form.get('is_live_results') === 'on';
		const applyToGroup = form.get('apply_to_group') === 'on';
		const voterGroups = selectedAudience(form, 'voter_group_uuids');
		const candidateGroups = selectedAudience(form, 'candidate_group_uuids');
		const schedule = readSchedule(form);

		const values = {
			title,
			description,
			isLiveResults,
			applyToGroup,
			voterGroups,
			candidateGroups,
			opensAt: schedule.values.opensAt,
			closesAt: schedule.values.closesAt,
			candidacyOpensAt: schedule.values.candidacyOpensAt,
			opensAtValue: toLocalInputValue(schedule.values.opensAt ?? ''),
			closesAtValue: toLocalInputValue(schedule.values.closesAt ?? ''),
			candidacyOpensAtValue: toLocalInputValue(schedule.values.candidacyOpensAt ?? '')
		};

		if (schedule.error) {
			return fail(400, { message: schedule.error, ...values });
		}

		if (!title) {
			return fail(400, {
				message: 'Le titre est obligatoire.',
				...values
			});
		}

		const response = await apiFetch(event, `/elections/${event.params.uuid}`, {
			method: 'PUT',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({
				title,
				description,
				is_live_results: isLiveResults,
				apply_to_group: applyToGroup,
				opens_at: schedule.values.opensAt,
				closes_at: schedule.values.closesAt,
				candidacy_opens_at: schedule.values.candidacyOpensAt,
				voter_group_uuids: voterGroups,
				candidate_group_uuids: candidateGroups
			})
		});

		if (!response.ok) {
			return fail(response.status, {
				message: await readApiError(response),
				...values
			});
		}

		throw redirect(303, '/admin/elections');
	}
};
