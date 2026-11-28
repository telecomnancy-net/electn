import { API_INTERNAL_URL } from '$lib/server/api';
import { clearSessionCookie, relaySetCookie } from '$lib/server/cookies';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, url, fetch }) => {
	const secure = url.protocol === 'https:';
	const headers = new Headers();

	try {
		const upstream = await fetch(`${API_INTERNAL_URL}/auth/logout`, {
			redirect: 'manual',
			headers: { cookie: request.headers.get('cookie') ?? '' }
		});
		for (const raw of upstream.headers.getSetCookie()) {
			headers.append('set-cookie', relaySetCookie(raw, secure));
		}
	} catch {
		// The local session is cleared even if the backend is unreachable.
	}

	headers.append('set-cookie', clearSessionCookie(secure));
	headers.set('location', '/');
	return new Response(null, { status: 303, headers });
};

export const GET: RequestHandler = async ({ request, url, fetch }) => {
	const secure = url.protocol === 'https:';
	const headers = new Headers();

	try {
		const upstream = await fetch(`${API_INTERNAL_URL}/auth/logout`, {
			redirect: 'manual',
			headers: { cookie: request.headers.get('cookie') ?? '' }
		});
		for (const raw of upstream.headers.getSetCookie()) {
			headers.append('set-cookie', relaySetCookie(raw, secure));
		}
	} catch {
		// ignore
	}

	headers.append('set-cookie', clearSessionCookie(secure));
	headers.set('location', '/');
	return new Response(null, { status: 303, headers });
};
