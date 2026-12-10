import { fail, redirect } from '@sveltejs/kit';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import { loadUserGroups } from '$lib/server/user-groups';
import { readSchedule, schedulePayload, toLocalInputValue } from '$lib/server/schedule';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	return { userGroups: await loadUserGroups(event) };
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
		const isGroup = form.get('is_group') === 'on';
		const manualCandidacies = form.get('manual_candidacies') === 'on';
		const voterGroups = selectedAudience(form, 'voter_group_uuids');
		const candidateGroups = manualCandidacies
			? []
			: selectedAudience(form, 'candidate_group_uuids');
		const schedule = readSchedule(form, { ignoreCandidacy: manualCandidacies });

		const values = {
			title,
			description,
			isLiveResults,
			isGroup,
			manualCandidacies,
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
				message: isGroup ? 'Le nom du club est obligatoire.' : 'Le titre est obligatoire.',
				...values
			});
		}

		const response = await apiFetch(event, isGroup ? '/election-groups' : '/elections', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({
				title,
				description,
				is_live_results: isLiveResults,
				manual_candidacies: manualCandidacies,
				...schedulePayload(schedule.values),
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
