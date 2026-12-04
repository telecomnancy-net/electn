import { env } from '$env/dynamic/private';
import type { RequestEvent } from '@sveltejs/kit';

export const API_INTERNAL_URL = (env.API_INTERNAL_URL || 'http://localhost:8080').replace(
	/\/+$/,
	''
);

// clientIp returns the browser address as seen by this server. adapter-node
// reads it from ADDRESS_HEADER when configured, otherwise from the socket. It
// throws when ADDRESS_HEADER is set but missing, so callers get null and the
// backend falls back to the connection address instead of failing the request.
export function clientIp(event: Pick<RequestEvent, 'getClientAddress'>): string | null {
	try {
		return event.getClientAddress();
	} catch {
		return null;
	}
}

function forwardHeaders(event: RequestEvent, init: RequestInit): Headers {
	const headers = new Headers(init.headers);
	const cookie = event.request.headers.get('cookie');
	if (cookie) headers.set('cookie', cookie);
	if (!headers.has('accept')) headers.set('accept', 'application/json');
	const ip = clientIp(event);
	if (ip) headers.set('x-forwarded-for', ip);
	return headers;
}

export async function apiFetch(
	event: RequestEvent,
	path: string,
	init: RequestInit = {}
): Promise<Response> {
	try {
		return await event.fetch(`${API_INTERNAL_URL}${path}`, {
			...init,
			headers: forwardHeaders(event, init),
			redirect: init.redirect ?? 'manual'
		});
	} catch {
		return new Response(
			JSON.stringify({
				error: 'bad_gateway',
				message: "Impossible de joindre le service d'élection"
			}),
			{ status: 502, headers: { 'content-type': 'application/json' } }
		);
	}
}

export interface JsonOptions {
	method?: string;
	body?: unknown;
}

export async function apiJson<T>(
	event: RequestEvent,
	path: string,
	options: JsonOptions = {}
): Promise<{ ok: boolean; status: number; data: T | null; message: string }> {
	const init: RequestInit = { method: options.method ?? 'GET' };
	if (options.body !== undefined) {
		init.body = JSON.stringify(options.body);
		init.headers = { 'content-type': 'application/json' };
	}

	const response = await apiFetch(event, path, init);
	const data =
		response.status === 204 ? null : ((await response.json().catch(() => null)) as T | null);

	return {
		ok: response.ok,
		status: response.status,
		data,
		message: response.ok ? '' : await readApiError(response, data)
	};
}

export async function readApiError(response: Response, body?: unknown): Promise<string> {
	const data = (body ?? (await response.json().catch(() => null))) as {
		message?: string;
		error?: string;
	} | null;

	if (data?.message) return data.message;
	if (data?.error) return data.error;
	return `Erreur inattendue (${response.status})`;
}
