import { API_INTERNAL_URL } from '$lib/server/api';
import { RETURN_TO_COOKIE_NAME, relaySetCookie } from '$lib/server/cookies';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ request, url, fetch }) => {
	const responseHeaders = new Headers();
	const secure = url.protocol === 'https:';

	let upstream: Response;
	try {
		upstream = await fetch(`${API_INTERNAL_URL}/auth/google`, {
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

	const returnTo = url.searchParams.get('returnTo');
	if (returnTo && returnTo.startsWith('/') && !returnTo.startsWith('//')) {
		responseHeaders.append(
			'set-cookie',
			`${RETURN_TO_COOKIE_NAME}=${encodeURIComponent(returnTo)}; Path=/; HttpOnly; SameSite=Lax; Max-Age=600${
				secure ? '; Secure' : ''
			}`
		);
	}

	const location = upstream.headers.get('location');
	if (location) {
		responseHeaders.set('location', location);
		return new Response(null, { status: 302, headers: responseHeaders });
	}

	responseHeaders.set('content-type', upstream.headers.get('content-type') ?? 'application/json');
	return new Response(await upstream.text(), {
		status: upstream.status,
		headers: responseHeaders
	});
};
