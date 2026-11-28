import { error, fail, redirect } from '@sveltejs/kit';
import { normalizeCandidacy, normalizeElection, normalizeElectionGroup } from '$lib/domain';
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
	if (user) {
		const votedResponse = await apiFetch(event, `/elections/${params.uuid}/vote`);
		if (votedResponse.ok) {
			const payload = (await votedResponse.json().catch(() => null)) as {
				hasVoted?: boolean;
			} | null;
			hasVoted = payload?.hasVoted === true;
		}
	}

	let group = null;
	if (election.groupUuid) {
		const groupResponse = await apiFetch(event, `/election-groups/${election.groupUuid}`);
		if (groupResponse.ok) {
			group = normalizeElectionGroup(await groupResponse.json());
		}
	}

	return { election, candidacies, hasVoted, group };
};

export const actions: Actions = {
	vote: async (event) => {
		await requireUser(event);
		const form = await event.request.formData();
		const candidacyUuid = form.get('candidacy_uuid');

		if (typeof candidacyUuid !== 'string' || !candidacyUuid) {
			return fail(400, { action: 'vote', message: 'Sélectionnez un candidat.' });
		}

		const result = await apiJson<unknown>(event, `/elections/${event.params.uuid}/vote`, {
			method: 'POST',
			body: { candidacy_uuid: candidacyUuid }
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

		throw redirect(303, `${event.url.pathname}?voted=1`);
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
	}
};
