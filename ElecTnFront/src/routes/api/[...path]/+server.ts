import { API_INTERNAL_URL, clientIp } from '$lib/server/api';
import { relaySetCookie } from '$lib/server/cookies';
import type { RequestHandler } from './$types';

const METHODS_WITH_BODY = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

function jsonError(status: number, error: string, message: string): Response {
	return new Response(JSON.stringify({ error, message }), {
		status,
		headers: { 'content-type': 'application/json' }
	});
}

const handler: RequestHandler = async (event) => {
	const { request, params, url, fetch } = event;
	const method = request.method.toUpperCase();

	if (METHODS_WITH_BODY.has(method)) {
		const origin = request.headers.get('origin');
		if (origin && origin !== url.origin) {
			return jsonError(403, 'forbidden', 'Origine de la requête invalide');
		}
	}

	const path = params.path ?? '';
	if (!path) {
		return jsonError(404, 'not_found', 'Ressource introuvable');
	}

	const headers = new Headers();
	const forwarded = ['cookie', 'accept', 'content-type', 'if-none-match', 'if-modified-since'];
	for (const name of forwarded) {
		const value = request.headers.get(name);
		if (value) headers.set(name, value);
	}
	// The backend keys its rate limits on this address; without it every user
	// shares the frontend container's bucket.
	const ip = clientIp(event);
	if (ip) headers.set('x-forwarded-for', ip);

	let body: ArrayBuffer | undefined;
	if (METHODS_WITH_BODY.has(method)) {
		const buffer = await request.arrayBuffer();
		if (buffer.byteLength > 0) body = buffer;
	}

	let upstream: Response;
	try {
		upstream = await fetch(`${API_INTERNAL_URL}/${path}${url.search}`, {
			method,
			headers,
			body,
			redirect: 'manual'
		});
	} catch {
		return jsonError(502, 'bad_gateway', "Impossible de joindre le service d'élection");
	}

	const responseHeaders = new Headers();
	for (const name of ['content-type', 'cache-control', 'etag', 'last-modified']) {
		const value = upstream.headers.get(name);
		if (value) responseHeaders.set(name, value);
	}
	for (const raw of upstream.headers.getSetCookie()) {
		responseHeaders.append('set-cookie', relaySetCookie(raw, url.protocol === 'https:'));
	}

	if (upstream.status === 204 || upstream.status === 304) {
		return new Response(null, { status: upstream.status, headers: responseHeaders });
	}

	const payload = await upstream.arrayBuffer();
	return new Response(payload, { status: upstream.status, headers: responseHeaders });
};

export const GET = handler;
export const POST = handler;
export const PUT = handler;
export const PATCH = handler;
export const DELETE = handler;

export const OPTIONS: RequestHandler = async () =>
	new Response(null, {
		status: 204,
		headers: {
			allow: 'GET, POST, PUT, PATCH, DELETE, OPTIONS'
		}
	});
