import { error, redirect } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ parent, url }) => {
	const { user } = await parent();

	if (!user) {
		throw redirect(303, `/auth/login?returnTo=${encodeURIComponent(url.pathname)}`);
	}
	if (!user.isAdmin) {
		throw error(403, 'Accès administrateur requis');
	}

	return { user };
};
