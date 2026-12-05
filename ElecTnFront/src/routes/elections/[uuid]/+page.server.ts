import { error, fail, redirect } from '@sveltejs/kit';
import {
	normalizeCandidacy,
	normalizeElection,
	normalizeElectionGroup,
	normalizeEligibility
} from '$lib/domain';
import { apiFetch, apiJson, readApiError } from '$lib/server/api';
import { requireUser } from '$lib/server/auth';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { params, parent } = event;

	const electionResponse = await apiFetch(event, `/elections/${params.uuid}`);
	if (electionResponse.status === 404) {
		throw error(404, 'Élection introuvable');
	}
	if (!electionResponse.ok) {
		throw error(502, await readApiError(electionResponse));
	}

	const election = normalizeElection(await electionResponse.json());

	const candidaciesResponse = await apiFetch(event, `/elections/${params.uuid}/candidacies`);
	const candidacies = candidaciesResponse.ok
		? ((
				(await candidaciesResponse.json().catch(() => null)) as { candidacies?: unknown[] } | null
			)?.candidacies?.map(normalizeCandidacy) ?? [])
		: [];

	const { user } = await parent();
	let hasVoted = false;
	let votedBlank = false;
	let eligibility = null;
	if (user) {
		const [votedResponse, eligibilityResponse] = await Promise.all([
			apiFetch(event, `/elections/${params.uuid}/vote`),
			apiFetch(event, `/elections/${params.uuid}/eligibility`)
		]);

		if (votedResponse.ok) {
			const payload = (await votedResponse.json().catch(() => null)) as {
				hasVoted?: boolean;
				is_blank?: boolean;
			} | null;
			hasVoted = payload?.hasVoted === true;
			votedBlank = hasVoted && payload?.is_blank === true;
		}

		if (eligibilityResponse.ok) {
			eligibility = normalizeEligibility(await eligibilityResponse.json().catch(() => null));
		}
	}

	let group = null;
	if (election.groupUuid) {
		const groupResponse = await apiFetch(event, `/election-groups/${election.groupUuid}`);
		if (groupResponse.ok) {
			group = normalizeElectionGroup(await groupResponse.json());
		}
	}

	return { election, candidacies, hasVoted, votedBlank, eligibility, group };
};

export const actions: Actions = {
	vote: async (event) => {
		await requireUser(event);
		const form = await event.request.formData();
		const blankVote = form.get('blank_vote') === 'on';
		const candidacyValue = form.get('candidacy_uuid');
		const candidacyUuid = typeof candidacyValue === 'string' ? candidacyValue : '';

		if (!blankVote && !candidacyUuid) {
			return fail(400, { action: 'vote', message: 'Sélectionnez un candidat ou votez blanc.' });
		}

		const result = await apiJson<unknown>(event, `/elections/${event.params.uuid}/vote`, {
			method: 'POST',
			body: blankVote ? { blank_vote: true } : { candidacy_uuid: candidacyUuid }
		});

		if (result.status === 409) {
			return fail(409, {
				action: 'vote',
				message: 'Vous avez déjà voté pour cette élection.'
			});
		}

		if (!result.ok) {
			return fail(result.status, {
				action: 'vote',
				message: result.message || "Le vote n'a pas pu être enregistré."
			});
		}

		throw redirect(303, `${event.url.pathname}?voted=${blankVote ? 'blank' : '1'}`);
	},

	candidacy: async (event) => {
		await requireUser(event);
		const form = await event.request.formData();
		const message = String(form.get('message') ?? '').trim();

		if ([...message].length > 500) {
			return fail(400, {
				action: 'candidacy',
				message: 'Le message ne doit pas dépasser 500 caractères.',
				candidacyMessage: message
			});
		}

		const result = await apiJson<unknown>(event, `/elections/${event.params.uuid}/candidacies`, {
			method: 'POST',
			body: { message }
		});

		if (!result.ok) {
			return fail(result.status, {
				action: 'candidacy',
				message: result.message || "La candidature n'a pas pu être déposée.",
				candidacyMessage: message
			});
		}

		throw redirect(303, `${event.url.pathname}?candidacy=1`);
	},

	updateCandidacy: async (event) => {
		await requireUser(event);
		const form = await event.request.formData();
		const message = String(form.get('message') ?? '').trim();

		if ([...message].length > 500) {
			return fail(400, {
				action: 'updateCandidacy',
				message: 'Le message ne doit pas dépasser 500 caractères.',
				candidacyMessage: message
			});
		}

		const result = await apiJson<unknown>(event, `/elections/${event.params.uuid}/candidacy`, {
			method: 'PATCH',
			body: { message }
		});

		if (!result.ok) {
			return fail(result.status, {
				action: 'updateCandidacy',
				message: result.message || "Le message n'a pas pu être enregistré.",
				candidacyMessage: message
			});
		}

		throw redirect(303, `${event.url.pathname}?updated=1`);
	},

	withdrawCandidacy: async (event) => {
		await requireUser(event);

		const result = await apiJson<unknown>(event, `/elections/${event.params.uuid}/candidacy`, {
			method: 'DELETE'
		});

		if (!result.ok) {
			return fail(result.status, {
				action: 'withdrawCandidacy',
				message: result.message || "La candidature n'a pas pu être retirée."
			});
		}

		throw redirect(303, `${event.url.pathname}?withdrawn=1`);
	}
};
