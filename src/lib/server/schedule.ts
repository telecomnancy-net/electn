export interface ScheduleValues {
	opensAt: string | null;
	closesAt: string | null;
}

export interface ScheduleResult {
	values: ScheduleValues;
	error: string;
}

// toLocalInputValue formats an ISO instant for a datetime-local input. It runs
// on the server to render a consistent initial value during SSR and hydration;
// the browser recomputes it in the user's own timezone after mount.
export function toLocalInputValue(value: string): string {
	if (!value) return '';
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return '';
	const pad = (part: number) => String(part).padStart(2, '0');
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

// schedulePayload builds the schedule part of a creation body. Empty dates are
// omitted instead of being sent as null: the creation schemas are not
// nullable, and the request validator rejects an explicit null.
export function schedulePayload(values: ScheduleValues): {
	opens_at?: string;
	closes_at?: string;
} {
	const payload: { opens_at?: string; closes_at?: string } = {};
	if (values.opensAt) payload.opens_at = values.opensAt;
	if (values.closesAt) payload.closes_at = values.closesAt;
	return payload;
}

// readSchedule turns the form fields into the ISO values expected by the API.
// The hidden `opens_at`/`closes_at` fields carry the browser-converted UTC
// values; the visible `_local` fields are the fallback when JavaScript is
// disabled.
export function readSchedule(form: FormData): ScheduleResult {
	const opensIso = String(form.get('opens_at') ?? '').trim();
	const closesIso = String(form.get('closes_at') ?? '').trim();
	const opensLocal = String(form.get('opens_at_local') ?? '').trim();
	const closesLocal = String(form.get('closes_at_local') ?? '').trim();

	const opensRaw = opensIso || opensLocal;
	const closesRaw = closesIso || closesLocal;
	const opensDate = opensRaw ? new Date(opensRaw) : null;
	const closesDate = closesRaw ? new Date(closesRaw) : null;

	const values: ScheduleValues = { opensAt: null, closesAt: null };

	if (
		(opensDate && Number.isNaN(opensDate.getTime())) ||
		(closesDate && Number.isNaN(closesDate.getTime()))
	) {
		return { values, error: 'La date ou l’heure programmée est invalide.' };
	}
	if (opensDate && closesDate && closesDate.getTime() <= opensDate.getTime()) {
		return { values, error: 'La fermeture doit être postérieure à l’ouverture.' };
	}

	return {
		values: {
			opensAt: opensDate ? opensDate.toISOString() : null,
			closesAt: closesDate ? closesDate.toISOString() : null
		},
		error: ''
	};
}
