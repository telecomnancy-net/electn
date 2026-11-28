import { API_INTERNAL_URL } from '$lib/server/api';
import { RETURN_TO_COOKIE_NAME, clearReturnToCookie, relaySetCookie } from '$lib/server/cookies';
import type { RequestHandler } from './$types';

function safeReturnTo(value: string | undefined): string {
	if (value && value.startsWith('/') && !value.startsWith('//')) return value;
	return '/elections';
}

export const GET: RequestHandler = async ({ request, url, cookies, fetch }) => {
	const secure = url.protocol === 'https:';
	const returnTo = safeReturnTo(cookies.get(RETURN_TO_COOKIE_NAME));

	const responseHeaders = new Headers();
	responseHeaders.append('set-cookie', clearReturnToCookie(secure));

	let upstream: Response;
	try {
		upstream = await fetch(`${API_INTERNAL_URL}/auth/callback${url.search}`, {
			redirect: 'manual',
			headers: { cookie: request.headers.get('cookie') ?? '' }
		});
	} catch {
		return new Response(
			JSON.stringify({
				error: 'bad_gateway',
				message: "Impossible de joindre le service d'authentification"
			}),
			{ status: 502, headers: { 'content-type': 'application/json' } }
		);
	}

	for (const raw of upstream.headers.getSetCookie()) {
		responseHeaders.append('set-cookie', relaySetCookie(raw, secure));
	}

	if (upstream.status >= 300 && upstream.status < 400) {
		responseHeaders.set('location', returnTo);
		return new Response(null, { status: 302, headers: responseHeaders });
	}

	responseHeaders.set('content-type', upstream.headers.get('content-type') ?? 'application/json');
	return new Response(await upstream.text(), {
		status: upstream.status,
		headers: responseHeaders
	});
};
