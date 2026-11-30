import { fail } from '@sveltejs/kit';
import { normalizeImportReport, normalizeUser } from '$lib/domain';
import { apiFetch, readApiError } from '$lib/server/api';
import { requireAdmin } from '$lib/server/auth';
import { readCsvFile } from '$lib/server/csv';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const query = event.url.searchParams.get('query') ?? '';
	const search = new URLSearchParams({ limit: '100', offset: '0' });
	if (query) search.set('query', query);

	const response = await apiFetch(event, `/users?${search.toString()}`);
	if (!response.ok) {
		return { users: [], total: 0, query, error: await readApiError(response) };
	}

	const payload = (await response.json().catch(() => null)) as {
		users?: unknown[];
		total?: number;
	} | null;

	return {
		users: Array.isArray(payload?.users) ? payload.users.map(normalizeUser) : [],
		total: typeof payload?.total === 'number' ? payload.total : 0,
		query,
		error: ''
	};
};

export const actions: Actions = {
	create: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const email = String(form.get('email') ?? '').trim();
		const name = String(form.get('name') ?? '').trim();
		const isAdmin = form.get('is_admin') === 'on';

		if (!email) {
			return fail(400, { action: 'create', message: "L'adresse email est obligatoire." });
		}

		const response = await apiFetch(event, '/users', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ email, name, is_admin: isAdmin })
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'create',
				message: await readApiError(response)
			});
		}

		const payload = (await response.json().catch(() => null)) as {
			user?: unknown;
			created?: boolean;
		} | null;

		return {
			action: 'create',
			created: payload?.created === true,
			user: payload?.user ? normalizeUser(payload.user) : null
		};
	},

	import: async (event) => {
		await requireAdmin(event);
		const form = await event.request.formData();

		const { csv, error } = await readCsvFile(form.get('csv'));
		if (error) {
			return fail(400, { action: 'import', message: error });
		}

		const response = await apiFetch(event, '/users/import', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ csv })
		});

		if (!response.ok) {
			return fail(response.status, {
				action: 'import',
				message: await readApiError(response)
			});
		}

		return {
			action: 'import',
			report: normalizeImportReport(await response.json().catch(() => null))
		};
	}
};
