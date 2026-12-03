import { error, fail, redirect } from '@sveltejs/kit';
import { normalizeCandidacy, normalizeElection } from '$lib/domain';
import type { Candidacy } from '$lib/types';
import { apiFetch, apiJson, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import type { Actions, PageServerLoad } from './$types';

const MAX_LOGO_SIZE = 256 * 1024;

interface LogoPayload {
	data: string;
	contentType: string;
}

async function readLogo(
	value: FormDataEntryValue | null
): Promise<{ logo: LogoPayload | null; error: string }> {
	if (!value || typeof value === 'string' || value.size === 0) {
		return { logo: null, error: '' };
	}
	if (value.size > MAX_LOGO_SIZE) {
		return { logo: null, error: 'Le logo ne doit pas dépasser 256 Ko.' };
	}

	const buffer = Buffer.from(new Uint8Array(await value.arrayBuffer()));
	return {
		logo: {
			data: buffer.toString('base64'),
			contentType: value.type || 'application/octet-stream'
		},
		error: ''
	};
}

export const load: PageServerLoad = async (event) => {
	const electionResponse = await apiFetch(event, `/elections/${event.params.uuid}`);
	if (electionResponse.status === 404) {
		throw error(404, 'Élection introuvable');
	}
	if (!electionResponse.ok) {
		throw error(502, await readApiError(electionResponse));
	}
	const election = normalizeElection(await electionResponse.json());

	const candidaciesResponse = await apiFetch(event, `/elections/${event.params.uuid}/candidacies`);
	let candidacies: Candidacy[] = [];
	if (candidaciesResponse.ok) {
		const payload = (await candidaciesResponse.json().catch(() => null)) as {
			candidacies?: unknown[];
		} | null;
		candidacies = Array.isArray(payload?.candidacies)
			? payload.candidacies.map(normalizeCandidacy)
			: [];
	}

	return { election, candidacies };
};

export const actions: Actions = {
	add: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const name = String(form.get('name') ?? '').trim();
		const message = String(form.get('message') ?? '').trim();
		if (!name) {
			return fail(400, { action: 'add', message: 'Le nom du candidat est obligatoire.' });
		}
		if ([...message].length > 500) {
			return fail(400, {
				action: 'add',
				message: 'La description ne doit pas dépasser 500 caractères.'
			});
		}

		const { logo, error: logoError } = await readLogo(form.get('logo'));
		if (logoError) {
			return fail(400, { action: 'add', message: logoError });
		}

		const body: Record<string, unknown> = { name, message };
		if (logo) body.logo = { data: logo.data, content_type: logo.contentType };

		const result = await apiJson<unknown>(
			event,
			`/elections/${event.params.uuid}/candidacies/manual`,
			{
				method: 'POST',
				body
			}
		);
		if (!result.ok) {
			return fail(result.status, {
				action: 'add',
				message: result.message || "Le candidat n'a pas pu être ajouté."
			});
		}

		throw redirect(303, `${event.url.pathname}?created=1`);
	},

	logo: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const candidacyUuid = String(form.get('candidacy_uuid') ?? '');
		if (!candidacyUuid) {
			return fail(400, { action: 'logo', message: 'Candidat invalide.' });
		}

		const { logo, error: logoError } = await readLogo(form.get('logo'));
		if (logoError) {
			return fail(400, { action: 'logo', message: logoError });
		}
		if (!logo) {
			return fail(400, { action: 'logo', message: 'Sélectionnez une image.' });
		}

		const response = await apiFetch(
			event,
			`/elections/${event.params.uuid}/candidacies/${candidacyUuid}/logo`,
			{
				method: 'PUT',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ data: logo.data, content_type: logo.contentType })
			}
		);
		if (!response.ok) {
			return fail(response.status, {
				action: 'logo',
				message: await readApiError(response)
			});
		}

		throw redirect(303, event.url.pathname);
	},

	removeLogo: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const candidacyUuid = String(form.get('candidacy_uuid') ?? '');
		if (!candidacyUuid) {
			return fail(400, { action: 'removeLogo', message: 'Candidat invalide.' });
		}

		const response = await apiFetch(
			event,
			`/elections/${event.params.uuid}/candidacies/${candidacyUuid}/logo`,
			{ method: 'DELETE' }
		);
		if (!response.ok) {
			return fail(response.status, {
				action: 'removeLogo',
				message: await readApiError(response)
			});
		}

		throw redirect(303, event.url.pathname);
	},

	remove: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const candidacyUuid = String(form.get('candidacy_uuid') ?? '');
		if (!candidacyUuid) {
			return fail(400, { action: 'remove', message: 'Candidat invalide.' });
		}

		const response = await apiFetch(
			event,
			`/elections/${event.params.uuid}/candidacies/${candidacyUuid}`,
			{ method: 'DELETE' }
		);
		if (!response.ok) {
			return fail(response.status, {
				action: 'remove',
				message: await readApiError(response)
			});
		}

		throw redirect(303, event.url.pathname);
	}
};
