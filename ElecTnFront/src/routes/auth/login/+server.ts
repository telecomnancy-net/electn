import { API_INTERNAL_URL, clientIp } from '$lib/server/api';
import { safeReturnTo } from '$lib/server/auth';
import { RETURN_TO_COOKIE_NAME, relaySetCookie } from '$lib/server/cookies';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async (event) => {
	const { request, url, fetch } = event;
	const responseHeaders = new Headers();
	const secure = url.protocol === 'https:';

	const upstreamHeaders = new Headers({ cookie: request.headers.get('cookie') ?? '' });
	const ip = clientIp(event);
	if (ip) upstreamHeaders.set('x-forwarded-for', ip);

	let upstream: Response;
	try {
		upstream = await fetch(`${API_INTERNAL_URL}/auth/google`, {
			redirect: 'manual',
			headers: upstreamHeaders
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

	// safeReturnTo resolves the value against the current origin, so a
	// protocol-relative payload such as `/\evil.com` cannot escape it.
	const rawReturnTo = url.searchParams.get('returnTo');
	if (rawReturnTo) {
		const returnTo = safeReturnTo(rawReturnTo, url.origin);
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
