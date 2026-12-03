import { error, fail, redirect } from '@sveltejs/kit';
import { normalizeImportReport, normalizeUserGroup, normalizeUserGroupMember } from '$lib/domain';
import { apiFetch, apiJson, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import { readCsvFile } from '$lib/server/csv';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const { params } = event;
	const query = event.url.searchParams.get('query') ?? '';

	const groupResponse = await apiFetch(event, `/user-groups/${params.uuid}`);
	if (groupResponse.status === 404) {
		throw error(404, 'Groupe introuvable');
	}
	if (!groupResponse.ok) {
		throw error(502, await readApiError(groupResponse));
	}
	const group = normalizeUserGroup(await groupResponse.json());

	const membersUrl = new URLSearchParams({ limit: '200' });
	if (query) membersUrl.set('query', query);
	const membersResponse = await apiFetch(
		event,
		`/user-groups/${params.uuid}/members?${membersUrl.toString()}`
	);

	let members: ReturnType<typeof normalizeUserGroupMember>[] = [];
	let total = 0;
	if (membersResponse.ok) {
		const payload = (await membersResponse.json().catch(() => null)) as {
			members?: unknown[];
			total?: number;
		} | null;
		members = Array.isArray(payload?.members) ? payload.members.map(normalizeUserGroupMember) : [];
		total = typeof payload?.total === 'number' ? payload.total : members.length;
	}

	return { group, members, total, query };
};

// parseMemberLines turns a textarea into the JSON member list expected by the
// API. Each line is "email" or "email, nom".
function parseMemberLines(value: string) {
	return value
		.split(/\r?\n/)
		.map((line) => line.trim())
		.filter(Boolean)
		.map((line, index) => {
			const [email, ...rest] = line.split(/[,;]/);
			const name = rest.join(' ').trim();
			return { email: email.trim(), name, line: index + 1 };
		});
}

export const actions: Actions = {
	update: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const name = String(form.get('name') ?? '').trim();
		const description = String(form.get('description') ?? '').trim();

		if (!name) {
			return fail(400, { action: 'update', message: 'Le nom du groupe est obligatoire.' });
		}

		const response = await apiFetch(event, `/user-groups/${event.params.uuid}`, {
			method: 'PUT',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ name, description })
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'update',
				message: await readApiError(response)
			});
		}

		throw redirect(303, `/admin/groups/${event.params.uuid}`);
	},

	add: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const raw = String(form.get('members') ?? '').trim();

		const members = parseMemberLines(raw);
		if (members.length === 0) {
			return fail(400, {
				action: 'add',
				message: 'Saisissez au moins une adresse email.'
			});
		}

		const result = await apiJson<unknown>(event, `/user-groups/${event.params.uuid}/members`, {
			method: 'POST',
			body: { members }
		});

		if (!result.ok) {
			return fail(result.status, { action: 'add', message: result.message });
		}

		return {
			action: 'add',
			report: normalizeImportReport(result.data)
		};
	},

	import: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const { csv, error: csvError } = await readCsvFile(form.get('csv'));
		if (csvError) {
			return fail(400, { action: 'import', message: csvError });
		}

		const response = await apiFetch(event, '/user-groups/import', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ group_uuid: event.params.uuid, csv })
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'import',
				message: await readApiError(response)
			});
		}

		const payload = (await response.json().catch(() => null)) as { report?: unknown } | null;
		return {
			action: 'import',
			report: normalizeImportReport(payload?.report)
		};
	},

	remove: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();
		const userUuid = String(form.get('user_uuid') ?? '');

		if (!userUuid) {
			return fail(400, { action: 'remove', message: 'Membre invalide.' });
		}

		const response = await apiFetch(
			event,
			`/user-groups/${event.params.uuid}/members/${userUuid}`,
			{ method: 'DELETE' }
		);

		if (!response.ok) {
			return fail(response.status, {
				action: 'remove',
				message: await readApiError(response)
			});
		}

		throw redirect(303, `/admin/groups/${event.params.uuid}`);
	},

	delete: async (event) => {
		await requireAdmin(event);
		const response = await apiFetch(event, `/user-groups/${event.params.uuid}`, {
			method: 'DELETE'
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'delete',
				message: await readApiError(response)
			});
		}

		throw redirect(303, '/admin/groups');
	}
};
