export interface ScheduleValues {
	opensAt: string | null;
	closesAt: string | null;
	candidacyOpensAt: string | null;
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
	candidacy_opens_at?: string;
} {
	const payload: { opens_at?: string; closes_at?: string; candidacy_opens_at?: string } = {};
	if (values.opensAt) payload.opens_at = values.opensAt;
	if (values.closesAt) payload.closes_at = values.closesAt;
	if (values.candidacyOpensAt) payload.candidacy_opens_at = values.candidacyOpensAt;
	return payload;
}

// readSchedule turns the form fields into the ISO values expected by the API.
// The hidden `opens_at`/`closes_at`/`candidacy_opens_at` fields carry the exact
// instants converted by the browser. The visible datetime fields are inputs
// only: they are disabled without JavaScript because a timezone-less wall clock
// cannot be resolved on the server.
//
// ignoreCandidacy drops the candidacy start (and its validation) for manual
// candidacies: the field is hidden then, and its hidden input still carries the
// last typed value.
export function readSchedule(
	form: FormData,
	options: { ignoreCandidacy?: boolean } = {}
): ScheduleResult {
	const opensIso = String(form.get('opens_at') ?? '').trim();
	const closesIso = String(form.get('closes_at') ?? '').trim();
	const candidacyOpensIso = options.ignoreCandidacy
		? ''
		: String(form.get('candidacy_opens_at') ?? '').trim();

	const opensDate = opensIso ? new Date(opensIso) : null;
	const closesDate = closesIso ? new Date(closesIso) : null;
	const candidacyOpensDate = candidacyOpensIso ? new Date(candidacyOpensIso) : null;

	// Keep the submitted values so the form can be re-rendered as-is when they
	// are rejected, instead of making the user select the dates again.
	const values: ScheduleValues = {
		opensAt: opensIso || null,
		closesAt: closesIso || null,
		candidacyOpensAt: candidacyOpensIso || null
	};

	if (
		(opensDate && Number.isNaN(opensDate.getTime())) ||
		(closesDate && Number.isNaN(closesDate.getTime())) ||
		(candidacyOpensDate && Number.isNaN(candidacyOpensDate.getTime()))
	) {
		return { values, error: 'La date ou l’heure programmée est invalide.' };
	}
	if (opensDate && closesDate && closesDate.getTime() <= opensDate.getTime()) {
		return { values, error: 'La fermeture doit être postérieure à l’ouverture.' };
	}
	// Candidacies end when the vote opens, so the start of their window must
	// come strictly before the vote opening (or its closing when no opening is
	// scheduled).
	if (candidacyOpensDate && opensDate && candidacyOpensDate.getTime() >= opensDate.getTime()) {
		return {
			values,
			error: 'Le début des candidatures doit être antérieur à l’ouverture du scrutin.'
		};
	}
	if (candidacyOpensDate && closesDate && candidacyOpensDate.getTime() >= closesDate.getTime()) {
		return {
			values,
			error: 'Le début des candidatures doit être antérieur à la fermeture du scrutin.'
		};
	}

	return {
		values: {
			opensAt: opensDate ? opensDate.toISOString() : null,
			closesAt: closesDate ? closesDate.toISOString() : null,
			candidacyOpensAt: candidacyOpensDate ? candidacyOpensDate.toISOString() : null
		},
		error: ''
	};
}
