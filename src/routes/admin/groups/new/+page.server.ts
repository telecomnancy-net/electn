import { fail, redirect } from '@sveltejs/kit';
import { normalizeImportReport, normalizeUserGroup } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import { readCsvFile } from '$lib/server/csv';
import type { Actions } from './$types';

export const actions: Actions = {
	create: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const name = String(form.get('name') ?? '').trim();
		const description = String(form.get('description') ?? '').trim();

		if (!name) {
			return fail(400, { action: 'create', message: 'Le nom du groupe est obligatoire.', name });
		}

		const response = await apiFetch(event, '/user-groups', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ name, description })
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'create',
				message: await readApiError(response),
				name
			});
		}

		const group = normalizeUserGroup(await response.json());
		throw redirect(303, `/admin/groups/${group.uuid}`);
	},

	import: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const name = String(form.get('name') ?? '').trim();
		const description = String(form.get('description') ?? '').trim();

		if (!name) {
			return fail(400, { action: 'import', message: 'Le nom du groupe est obligatoire.', name });
		}

		const { csv, error } = await readCsvFile(form.get('csv'));
		if (error) {
			return fail(400, { action: 'import', message: error, name });
		}

		const response = await apiFetch(event, '/user-groups/import', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ name, description, csv })
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'import',
				message: await readApiError(response),
				name
			});
		}

		const payload = (await response.json().catch(() => null)) as {
			group?: unknown;
			report?: unknown;
		} | null;

		const group = payload?.group ? normalizeUserGroup(payload.group) : null;
		return {
			action: 'import',
			name,
			groupUuid: group?.uuid ?? '',
			groupName: group?.name ?? name,
			report: normalizeImportReport(payload?.report)
		};
	}
};
