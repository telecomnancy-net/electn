export const SESSION_COOKIE_NAME = 'election-session';
export const RETURN_TO_COOKIE_NAME = 'login-return-to';

export function relaySetCookie(raw: string, secure: boolean): string {
	const parts = raw
		.split(';')
		.map((part) => part.trim())
		.filter((part) => Boolean(part) && !part.toLowerCase().startsWith('domain='));

	const has = (name: string) => parts.some((part) => part.toLowerCase().startsWith(`${name}=`));
	const isFlag = (name: string) => parts.some((part) => part.toLowerCase() === name);

	if (!has('path')) parts.push('Path=/');
	if (!isFlag('httponly')) parts.push('HttpOnly');
	if (!has('samesite')) parts.push('SameSite=Lax');

	if (secure) {
		if (!isFlag('secure')) parts.push('Secure');
	} else if (isFlag('secure')) {
		const index = parts.findIndex((part) => part.toLowerCase() === 'secure');
		parts.splice(index, 1);
	}

	return parts.join('; ');
}

export function clearSessionCookie(secure: boolean): string {
	return `${SESSION_COOKIE_NAME}=; Path=/; HttpOnly; SameSite=Lax; Max-Age=0${
		secure ? '; Secure' : ''
	}`;
}

export function clearReturnToCookie(secure: boolean): string {
	return `${RETURN_TO_COOKIE_NAME}=; Path=/; HttpOnly; SameSite=Lax; Max-Age=0${
		secure ? '; Secure' : ''
	}`;
}
