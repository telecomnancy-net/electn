import { error, fail, redirect } from '@sveltejs/kit';
import { candidacyDisplayName, normalizeBallot, roleLabel } from '$lib/domain';
import { apiFetch, apiJson, readApiError } from '$lib/server/api';
import { loginRedirect, requireUser } from '$lib/server/auth';
import type { Ballot, BallotElection, BallotGroup } from '$lib/types';
import type { Actions, PageServerLoad, RequestEvent } from './$types';

type Selection = {
	electionUuid: string;
	candidacyUuid: string;
	blank: boolean;
};

type ReviewLine = {
	electionUuid: string;
	candidacyUuid: string;
	blank: boolean;
	groupTitle: string;
	role: string;
	electionTitle: string;
	choice: string;
};

type BallotIndex = Map<string, { group: BallotGroup; item: BallotElection }>;

async function fetchBallot(event: RequestEvent): Promise<Ballot> {
	const response = await apiFetch(event, '/ballot');
	if (response.status === 401) loginRedirect(event);
	if (!response.ok) throw error(502, await readApiError(response));

	return normalizeBallot(await response.json());
}

// The form uses one radio group per election, named vote_<electionUuid>. An
// election without a checked radio is an implicit abstention: it is simply
// absent from the returned selections.
function readSelections(form: FormData): Selection[] {
	const byElection = new Map<string, Selection>();

	for (const [key, value] of form.entries()) {
		if (!key.startsWith('vote_') || typeof value !== 'string') continue;

		const electionUuid = key.slice('vote_'.length);
		if (!electionUuid) continue;

		if (value === 'blank') {
			byElection.set(electionUuid, { electionUuid, candidacyUuid: '', blank: true });
		} else if (value) {
			byElection.set(electionUuid, { electionUuid, candidacyUuid: value, blank: false });
		}
	}

	return [...byElection.values()];
}

function indexBallot(ballot: Ballot): BallotIndex {
	const index: BallotIndex = new Map();
	for (const group of ballot.groups) {
		for (const item of group.elections) {
			index.set(item.election.uuid, { group, item });
		}
	}
	return index;
}

// buildReview validates the selections against the freshly loaded ballot, so a
// stale page cannot submit a candidate from another election or a closed one.
function buildReview(
	ballot: Ballot,
	selections: Selection[]
): { lines: ReviewLine[] } | { error: string } {
	const index = indexBallot(ballot);
	const lines: ReviewLine[] = [];

	for (const selection of selections) {
		const entry = index.get(selection.electionUuid);
		if (!entry) {
			return { error: "Un des scrutins sélectionnés n'est plus disponible. Rechargez la page." };
		}

		if (entry.item.hasVoted) {
			return { error: `Vous avez déjà voté pour « ${entry.item.election.title} ».` };
		}

		let choice = 'Vote blanc';
		if (!selection.blank) {
			const candidacy = entry.item.candidacies.find(
				(candidate) => candidate.uuid === selection.candidacyUuid
			);
			if (!candidacy) {
				return {
					error: `Le candidat sélectionné pour « ${entry.item.election.title} » n'est plus disponible.`
				};
			}
			choice = candidacyDisplayName(candidacy);
		}

		lines.push({
			electionUuid: selection.electionUuid,
			candidacyUuid: selection.candidacyUuid,
			blank: selection.blank,
			groupTitle: entry.group.title,
			role: roleLabel(entry.item.election.role),
			electionTitle: entry.item.election.title,
			choice
		});
	}

	return { lines };
}

function voteErrorMessage(result: { status: number; data: unknown; message: string }): string {
	const code = (result.data as { error?: string } | null)?.error;

	switch (code) {
		case 'conflict':
			return 'Vous avez déjà voté pour ce scrutin.';
		case 'election_closed':
			return 'Le scrutin est fermé.';
		case 'not_eligible':
			return "Vous n'êtes pas éligible pour ce scrutin.";
		case 'not_found':
			return 'Scrutin ou candidat introuvable.';
		default:
			return result.message || "Le vote n'a pas pu être enregistré.";
	}
}

export const load: PageServerLoad = async (event) => {
	await requireUser(event);
	return { ballot: await fetchBallot(event) };
};

export const actions: Actions = {
	submit: async (event) => {
		await requireUser(event);

		const form = await event.request.formData();
		const step = form.get('step');
		const selections = readSelections(form);

		if (selections.length === 0) {
			return fail(400, { message: 'Sélectionnez au moins un candidat ou un vote blanc.' });
		}

		const ballot = await fetchBallot(event);
		const review = buildReview(ballot, selections);
		if ('error' in review) {
			return fail(409, { message: review.error });
		}

		// The first submit only shows a recap: votes are irreversible, so the
		// user must confirm explicitly on a second submit.
		if (step !== 'confirm') {
			return { review: { lines: review.lines } };
		}

		const index = indexBallot(ballot);
		const failures: { title: string; message: string }[] = [];
		let saved = 0;

		// One request per election keeps the existing per-election transaction
		// and validation. A failure on one election does not roll back the
		// others, which is the desired behaviour if a poll just closed.
		for (const selection of selections) {
			const entry = index.get(selection.electionUuid);
			const title = entry
				? `${entry.group.title} — ${roleLabel(entry.item.election.role)}`
				: 'Scrutin';

			const result = await apiJson<{ error?: string; message?: string }>(
				event,
				`/elections/${selection.electionUuid}/vote`,
				{
					method: 'POST',
					body: selection.blank ? { blank_vote: true } : { candidacy_uuid: selection.candidacyUuid }
				}
			);

			if (result.ok) {
				saved += 1;
				continue;
			}

			failures.push({ title, message: voteErrorMessage(result) });
		}

		if (failures.length === 0) {
			throw redirect(303, `/vote?voted=${saved}`);
		}

		return { result: { saved, failures } };
	}
};
