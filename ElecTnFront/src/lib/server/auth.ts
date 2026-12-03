import { error, redirect } from '@sveltejs/kit';
import type { RequestEvent } from '@sveltejs/kit';
import { normalizeUser } from '$lib/domain';
import type { User } from '$lib/types';
import { apiFetch } from './api';

export async function getCurrentUser(event: RequestEvent): Promise<User | null> {
	const response = await apiFetch(event, '/auth/me');
	if (!response.ok) return null;

	try {
		const data = await response.json();
		const user = normalizeUser(data);
		return user.uuid ? user : null;
	} catch {
		return null;
	}
}

// safeReturnTo accepts only same-origin paths. A `startsWith('/')` check is not
// enough: browsers normalise `/\evil.com` to `https://evil.com`, which turns the
// login flow into an open redirect.
export function safeReturnTo(value: string | null | undefined, origin: string): string {
	if (!value) return '/elections';

	try {
		const target = new URL(value, origin);
		if (target.origin !== origin) return '/elections';
		return `${target.pathname}${target.search}${target.hash}`;
	} catch {
		return '/elections';
	}
}

export function loginRedirect(event: RequestEvent): never {
	const returnTo = `${event.url.pathname}${event.url.search}`;
	throw redirect(303, `/auth/login?returnTo=${encodeURIComponent(returnTo)}`);
}

export async function requireUser(event: RequestEvent): Promise<User> {
	const user = await getCurrentUser(event);
	if (!user) loginRedirect(event);
	return user;
}

export async function requireAdmin(event: RequestEvent): Promise<User> {
	const user = await requireUser(event);
	if (!user.isAdmin) {
		throw error(403, 'Accès administrateur requis');
	}
	return user;
}
