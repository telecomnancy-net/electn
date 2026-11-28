import type {
	Candidacy,
	Election,
	ElectionGroup,
	ElectionPhase,
	ElectionResults,
	ElectionRole,
	ResultRow,
	User
} from './types';

type Raw = Record<string, unknown>;

function text(value: unknown): string {
	return typeof value === 'string' ? value : '';
}

function bool(value: unknown): boolean {
	return value === true;
}

function num(value: unknown): number {
	return typeof value === 'number' && Number.isFinite(value) ? value : 0;
}

export function normalizeUser(raw: unknown): User {
	const data = (raw ?? {}) as Raw;
	return {
		uuid: text(data.uuid),
		email: text(data.email),
		name: text(data.name),
		isAdmin: bool(data.is_admin)
	};
}

export function normalizeElection(raw: unknown): Election {
	const data = (raw ?? {}) as Raw;
	return {
		uuid: text(data.uuid),
		title: text(data.title),
		description: text(data.description),
		isOpen: bool(data.is_open),
		isLiveResults: bool(data.is_live_results),
		groupUuid: text(data.group_uuid),
		role: normalizeRole(data.role),
		createdByUuid: text(data.created_by_uuid),
		createdAt: text(data.created_at),
		updatedAt: text(data.updated_at)
	};
}

const ROLE_LABELS: Record<ElectionRole, string> = {
	president: 'Président',
	secretary: 'Secrétaire',
	treasurer: 'Trésorier'
};

const ROLE_ORDER: ElectionRole[] = ['president', 'secretary', 'treasurer'];

export function normalizeRole(value: unknown): ElectionRole | '' {
	return typeof value === 'string' && value in ROLE_LABELS ? (value as ElectionRole) : '';
}

export function roleLabel(role: ElectionRole | ''): string {
	return role ? ROLE_LABELS[role] : '';
}

export function sortByRole(elections: Election[]): Election[] {
	const position = (election: Election) =>
		election.role ? ROLE_ORDER.indexOf(election.role) : ROLE_ORDER.length;
	return [...elections].sort((a, b) => position(a) - position(b));
}

export function normalizeElectionGroup(raw: unknown): ElectionGroup {
	const data = (raw ?? {}) as Raw;
	const elections = Array.isArray(data.elections) ? data.elections.map(normalizeElection) : [];
	return {
		uuid: text(data.uuid),
		title: text(data.title),
		description: text(data.description),
		createdByUuid: text(data.created_by_uuid),
		createdAt: text(data.created_at),
		updatedAt: text(data.updated_at),
		elections: sortByRole(elections)
	};
}

export function standaloneElections(elections: Election[]): Election[] {
	return elections.filter((election) => !election.groupUuid);
}

export function groupIsOpen(group: ElectionGroup): boolean {
	return group.elections.length > 0 && group.elections.every((election) => election.isOpen);
}

export function normalizeCandidacy(raw: unknown): Candidacy {
	const data = (raw ?? {}) as Raw;
	return {
		uuid: text(data.uuid),
		userUuid: text(data.user_uuid),
		electionUuid: text(data.election_uuid),
		userName: text(data.user_name),
		message: text(data.message),
		createdAt: text(data.created_at)
	};
}

export function normalizeResults(raw: unknown): ElectionResults {
	const data = (raw ?? {}) as Raw;
	const rows = Array.isArray(data.results) ? data.results : [];
	return {
		electionUuid: text(data.election_uuid),
		electionTitle: text(data.election_title),
		totalVotes: num(data.total_votes),
		results: rows.map((row): ResultRow => {
			const item = (row ?? {}) as Raw;
			return {
				candidacyUuid: text(item.candidacy_uuid),
				candidateName: text(item.candidate_name),
				voteCount: num(item.vote_count),
				percentage: num(item.percentage)
			};
		})
	};
}

export function electionPhase(election: Election): ElectionPhase {
	return election.isOpen ? 'open' : 'preparation';
}

export function phaseLabel(election: Election): string {
	return election.isOpen ? 'Scrutin ouvert' : 'Candidatures';
}

export function isCandidacyPhase(election: Election): boolean {
	return !election.isOpen;
}

export function myCandidacy(candidacies: Candidacy[], user: User | null): Candidacy | undefined {
	if (!user) return undefined;
	return candidacies.find((candidacy) => candidacy.userUuid === user.uuid);
}

export function formatDate(value: string): string {
	if (!value) return '';
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return '';
	return new Intl.DateTimeFormat('fr-FR', {
		dateStyle: 'medium',
		timeStyle: 'short'
	}).format(date);
}

export function formatPercent(value: number): string {
	return `${value.toLocaleString('fr-FR', { maximumFractionDigits: 1 })} %`;
}
