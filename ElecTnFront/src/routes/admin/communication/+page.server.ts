import { fail, redirect } from '@sveltejs/kit';
import type { RequestEvent } from '@sveltejs/kit';
import {
	normalizeAnnouncementCampaign,
	normalizeAnnouncementFailure,
	normalizeAnnouncementPreview
} from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import { loadElectionOverview } from '$lib/server/elections';
import type { AnnouncementCampaign, AnnouncementFailure, AnnouncementPreview } from '$lib/types';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await requireAdmin(event);

	const [overview, campaignsResponse] = await Promise.all([
		loadElectionOverview(event),
		apiFetch(event, '/announcements?limit=20&offset=0')
	]);

	let campaigns: AnnouncementCampaign[] = [];
	let total = 0;
	let campaignsError = '';
	if (campaignsResponse.ok) {
		const payload = (await campaignsResponse.json().catch(() => null)) as {
			campaigns?: unknown[];
			total?: number;
		} | null;
		campaigns = Array.isArray(payload?.campaigns)
			? payload.campaigns.map(normalizeAnnouncementCampaign)
			: [];
		total = typeof payload?.total === 'number' ? payload.total : campaigns.length;
	} else {
		campaignsError = await readApiError(campaignsResponse);
	}

	const groupTitles = new Map(overview.groups.map((group) => [group.uuid, group.title]));
	const elections = overview.elections
		.filter((election) => election.isOpen || !election.hasBeenOpened)
		.map((election) => ({
			uuid: election.uuid,
			title: election.title,
			isOpen: election.isOpen,
			isUpcoming: election.manualCandidacies && !election.isOpen && !election.hasBeenOpened,
			// An election whose candidacy window has not opened yet has nothing
			// to announce: it is listed for context but cannot be selected.
			selectable: election.candidacyPhase !== 'scheduled',
			candidacyPhase: election.candidacyPhase,
			role: election.role,
			groupTitle: election.groupUuid ? (groupTitles.get(election.groupUuid) ?? '') : '',
			opensAt: election.opensAt,
			closesAt: election.closesAt
		}));

	return {
		elections,
		campaigns,
		total,
		error: overview.error || campaignsError,
		sent: event.url.searchParams.get('sent') === '1'
	};
};

function readAnnouncementForm(form: FormData) {
	return {
		subject: String(form.get('subject') ?? '').trim(),
		intro: String(form.get('intro') ?? '').trim(),
		electionUuids: form.getAll('election_uuids').map(String).filter(Boolean)
	};
}

async function postAnnouncement(event: RequestEvent, path: string, form: FormData) {
	const { subject, intro, electionUuids } = readAnnouncementForm(form);
	return apiFetch(event, path, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({
			subject,
			intro,
			election_uuids: electionUuids
		})
	});
}

export const actions: Actions = {
	preview: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const values = readAnnouncementForm(form);

		if (!values.subject) {
			return fail(400, { action: 'preview', message: 'Le sujet est obligatoire.', ...values });
		}
		if (values.electionUuids.length === 0) {
			return fail(400, {
				action: 'preview',
				message: 'Sélectionnez au moins une élection.',
				...values
			});
		}

		const response = await postAnnouncement(event, '/announcements/preview', form);
		if (!response.ok) {
			return fail(response.status, {
				action: 'preview',
				message: await readApiError(response),
				...values
			});
		}

		const preview: AnnouncementPreview = normalizeAnnouncementPreview(
			await response.json().catch(() => null)
		);
		return { action: 'preview', preview, ...values };
	},

	send: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const values = readAnnouncementForm(form);

		if (!values.subject) {
			return fail(400, { action: 'send', message: 'Le sujet est obligatoire.', ...values });
		}
		if (values.electionUuids.length === 0) {
			return fail(400, {
				action: 'send',
				message: 'Sélectionnez au moins une élection.',
				...values
			});
		}

		const response = await postAnnouncement(event, '/announcements', form);
		if (!response.ok) {
			return fail(response.status, {
				action: 'send',
				message: await readApiError(response),
				...values
			});
		}

		throw redirect(303, '/admin/communication?sent=1');
	},

	retry: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');
		if (!uuid) {
			return fail(400, { action: 'retry', message: 'Campagne invalide.' });
		}

		const response = await apiFetch(event, `/announcements/${uuid}/retry`, { method: 'POST' });
		if (!response.ok) {
			return fail(response.status, {
				action: 'retry',
				message: await readApiError(response)
			});
		}
		throw redirect(303, '/admin/communication');
	},

	detail: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const uuid = String(form.get('uuid') ?? '');
		if (!uuid) {
			return fail(400, { action: 'detail', message: 'Campagne invalide.' });
		}

		const response = await apiFetch(event, `/announcements/${uuid}`);
		if (!response.ok) {
			return fail(response.status, {
				action: 'detail',
				message: await readApiError(response)
			});
		}
		const payload = (await response.json().catch(() => null)) as {
			campaign?: unknown;
			failures?: unknown[];
		} | null;
		return {
			action: 'detail',
			campaign: normalizeAnnouncementCampaign(payload?.campaign),
			failures: Array.isArray(payload?.failures)
				? payload.failures.map(normalizeAnnouncementFailure)
				: ([] as AnnouncementFailure[])
		};
	}
};
