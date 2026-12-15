import type {
	AnnouncementCampaign,
	AnnouncementCampaignStatus,
	AnnouncementFailure,
	AnnouncementPreview,
	Ballot,
	BallotElection,
	BallotGroup,
	Candidacy,
	CandidacyPhase,
	Election,
	ElectionEligibility,
	ElectionGroup,
	ElectionPhase,
	ElectionResults,
	ElectionRole,
	ImportSkip,
	ResultRow,
	User,
	UserGroup,
	UserGroupMember,
	UserImportReport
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

function stringArray(value: unknown): string[] {
	if (!Array.isArray(value)) return [];
	return value.map(text).filter((item) => item !== '');
}

export function normalizeUser(raw: unknown): User {
	const data = (raw ?? {}) as Raw;
	return {
		uuid: text(data.uuid),
		email: text(data.email),
		name: text(data.name),
		isAdmin: bool(data.is_admin),
		lastLoginAt: text(data.last_login_at)
	};
}

export function normalizeElection(raw: unknown): Election {
	const data = (raw ?? {}) as Raw;
	const isOpen = bool(data.is_open);
	const hasBeenOpened = bool(data.has_been_opened);
	const manualCandidacies = bool(data.manual_candidacies);
	return {
		uuid: text(data.uuid),
		title: text(data.title),
		description: text(data.description),
		isOpen,
		hasBeenOpened,
		opensAt: text(data.opens_at),
		closesAt: text(data.closes_at),
		candidacyOpensAt: text(data.candidacy_opens_at),
		candidacyPhase: normalizeCandidacyPhase(data.candidacy_phase, {
			isOpen,
			hasBeenOpened,
			manualCandidacies
		}),
		candidacyCount: num(data.candidacy_count),
		isLiveResults: bool(data.is_live_results),
		manualCandidacies,
		groupUuid: text(data.group_uuid),
		role: normalizeRole(data.role),
		voterGroupUuids: stringArray(data.voter_group_uuids),
		candidateGroupUuids: stringArray(data.candidate_group_uuids),
		createdByUuid: text(data.created_by_uuid),
		createdAt: text(data.created_at),
		updatedAt: text(data.updated_at)
	};
}

// normalizeCandidacyPhase trusts the API value but falls back to the stored
// flags, so an older response without the derived field still renders sanely.
function normalizeCandidacyPhase(
	value: unknown,
	flags: { isOpen: boolean; hasBeenOpened: boolean; manualCandidacies: boolean }
): CandidacyPhase {
	if (value === 'manual' || value === 'scheduled' || value === 'open' || value === 'closed') {
		return value;
	}
	if (flags.manualCandidacies) return 'manual';
	if (flags.isOpen || flags.hasBeenOpened) return 'closed';
	return 'open';
}

export function normalizeUserGroup(raw: unknown): UserGroup {
	const data = (raw ?? {}) as Raw;
	return {
		uuid: text(data.uuid),
		name: text(data.name),
		description: text(data.description),
		createdByUuid: text(data.created_by_uuid),
		memberCount: num(data.member_count),
		electionCount: num(data.election_count),
		createdAt: text(data.created_at),
		updatedAt: text(data.updated_at)
	};
}

export function normalizeUserGroupMember(raw: unknown): UserGroupMember {
	const data = (raw ?? {}) as Raw;
	return {
		userUuid: text(data.user_uuid),
		email: text(data.email),
		name: text(data.name),
		addedAt: text(data.added_at),
		lastLoginAt: text(data.last_login_at)
	};
}

export function normalizeImportSkip(raw: unknown): ImportSkip {
	const data = (raw ?? {}) as Raw;
	return {
		line: num(data.line),
		email: text(data.email),
		reason: text(data.reason)
	};
}

export function normalizeImportReport(raw: unknown): UserImportReport {
	const data = (raw ?? {}) as Raw;
	const skipped = Array.isArray(data.skipped) ? data.skipped.map(normalizeImportSkip) : [];
	return {
		totalRows: num(data.total_rows),
		createdUsers: num(data.created_users),
		existingUsers: num(data.existing_users),
		addedMembers: num(data.added_members),
		alreadyMembers: num(data.already_members),
		skipped
	};
}

export function normalizeEligibility(raw: unknown): ElectionEligibility {
	const data = (raw ?? {}) as Raw;
	return {
		isOpen: bool(data.is_open),
		voterRestricted: bool(data.voter_restricted),
		candidateRestricted: bool(data.candidate_restricted),
		isVoter: bool(data.is_voter),
		isCandidate: bool(data.is_candidate),
		canVote: bool(data.can_vote),
		canCandidacy: bool(data.can_candidacy)
	};
}

function normalizeCampaignStatus(value: unknown): AnnouncementCampaignStatus {
	switch (value) {
		case 'queued':
		case 'sending':
		case 'completed':
		case 'failed':
			return value;
		default:
			return 'failed';
	}
}

export function normalizeAnnouncementCampaign(raw: unknown): AnnouncementCampaign {
	const data = (raw ?? {}) as Raw;
	return {
		uuid: text(data.uuid),
		subject: text(data.subject),
		intro: text(data.intro),
		status: normalizeCampaignStatus(data.status),
		totalRecipients: num(data.total_recipients),
		sentCount: num(data.sent_count),
		failedCount: num(data.failed_count),
		lastError: text(data.last_error),
		createdByUuid: text(data.created_by_uuid),
		createdAt: text(data.created_at),
		startedAt: text(data.started_at),
		finishedAt: text(data.finished_at)
	};
}

export function normalizeAnnouncementFailure(raw: unknown): AnnouncementFailure {
	const data = (raw ?? {}) as Raw;
	return {
		email: text(data.email),
		error: text(data.error)
	};
}

export function normalizeAnnouncementPreview(raw: unknown): AnnouncementPreview {
	const data = (raw ?? {}) as Raw;
	return {
		recipientCount: num(data.recipient_count),
		skippedUserCount: num(data.skipped_user_count),
		subject: text(data.subject),
		html: text(data.html),
		text: text(data.text)
	};
}

export function announcementStatusLabel(status: AnnouncementCampaignStatus): string {
	switch (status) {
		case 'queued':
			return 'En attente';
		case 'sending':
			return 'Envoi en cours';
		case 'completed':
			return 'Terminée';
		default:
			return 'Échec';
	}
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

export function normalizeBallotElection(raw: unknown): BallotElection {
	const data = (raw ?? {}) as Raw;
	const candidacies = Array.isArray(data.candidacies)
		? data.candidacies.map(normalizeCandidacy)
		: [];
	return {
		election: normalizeElection(data.election),
		candidacies,
		hasVoted: bool(data.has_voted)
	};
}

export function normalizeBallotGroup(raw: unknown): BallotGroup {
	const data = (raw ?? {}) as Raw;
	const elections = Array.isArray(data.elections)
		? data.elections.map(normalizeBallotElection)
		: [];
	return {
		uuid: text(data.uuid),
		title: text(data.title),
		description: text(data.description),
		elections: sortBallotByRole(elections)
	};
}

export function normalizeBallot(raw: unknown): Ballot {
	const data = (raw ?? {}) as Raw;
	const groups = Array.isArray(data.groups) ? data.groups.map(normalizeBallotGroup) : [];
	return { groups };
}

export function sortBallotByRole(elections: BallotElection[]): BallotElection[] {
	const position = (item: BallotElection) =>
		item.election.role ? ROLE_ORDER.indexOf(item.election.role) : ROLE_ORDER.length;
	return [...elections].sort((a, b) => position(a) - position(b));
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
		name: text(data.name),
		message: text(data.message),
		hasLogo: bool(data.has_logo),
		logoUpdatedAt: text(data.logo_updated_at),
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
		blankVotes: num(data.blank_votes),
		blankPercentage: num(data.blank_percentage),
		results: rows.map((row): ResultRow => {
			const item = (row ?? {}) as Raw;
			return {
				candidacyUuid: text(item.candidacy_uuid),
				candidateName: text(item.candidate_name),
				voteCount: num(item.vote_count),
				percentage: num(item.percentage),
				hasLogo: bool(item.has_logo),
				logoUpdatedAt: text(item.logo_updated_at)
			};
		})
	};
}

export function electionPhase(election: Election): ElectionPhase {
	if (election.isOpen) return 'open';
	// Once an election has been opened, closing it ends the candidacy phase
	// for good: it never falls back to the preparation phase.
	return election.hasBeenOpened ? 'closed' : 'preparation';
}

export function phaseLabel(election: Election): string {
	switch (electionPhase(election)) {
		case 'open':
			return 'Scrutin ouvert';
		case 'closed':
			return 'Scrutin clôturé';
		default:
			if (election.manualCandidacies) {
				return election.opensAt ? 'Scrutin à venir' : 'Candidats désignés';
			}
			return election.candidacyPhase === 'scheduled' ? 'Candidatures à venir' : 'Candidatures';
	}
}

// isCandidacyPhase marks elections users can still apply to. Elections whose
// candidates are picked by the organiser are not a candidacy phase at all.
export function isCandidacyPhase(election: Election): boolean {
	return electionPhase(election) === 'preparation' && !election.manualCandidacies;
}

// isUpcomingElection marks an organiser-managed election that has not opened
// yet: there is nothing to do but wait for the vote.
export function isUpcomingElection(election: Election): boolean {
	return electionPhase(election) === 'preparation' && election.manualCandidacies;
}

// candidacyIsOpen mirrors the backend rule: users may submit a candidacy only
// during the open candidacy phase, which ends with the first opening.
export function candidacyIsOpen(election: Election): boolean {
	return election.candidacyPhase === 'open';
}

// resultsAvailable mirrors the backend rule: live results are public while the
// organiser enables them, otherwise final results wait for the election to be
// closed. Admins get no bypass.
export function resultsAvailable(election: Election): boolean {
	return election.isLiveResults || electionPhase(election) === 'closed';
}

// scheduleSummary lists the pending automatic transitions, if any. Dates are
// cleared by the backend once they fire, except the candidacy start which stays
// as the opening marker of its window.
export function scheduleSummary(election: Election): string {
	const parts: string[] = [];
	if (election.candidacyPhase === 'scheduled' && election.candidacyOpensAt) {
		parts.push(`Candidatures dès le ${formatDate(election.candidacyOpensAt)}`);
	}
	if (election.opensAt) parts.push(`Ouverture le ${formatDate(election.opensAt)}`);
	if (election.closesAt) parts.push(`Fermeture le ${formatDate(election.closesAt)}`);
	return parts.join(' · ');
}

export function myCandidacy(candidacies: Candidacy[], user: User | null): Candidacy | undefined {
	if (!user) return undefined;
	return candidacies.find((candidacy) => candidacy.userUuid === user.uuid);
}

// candidacyDisplayName picks the entity name for a manually created candidate
// and falls back to the account name for a user candidacy.
export function candidacyDisplayName(candidacy: Candidacy): string {
	return candidacy.name || candidacy.userName || 'Candidat';
}

export function logoUrl(uuid: string, hasLogo: boolean, logoUpdatedAt: string): string {
	if (!hasLogo || !uuid) return '';
	const version = logoUpdatedAt ? `?v=${encodeURIComponent(logoUpdatedAt)}` : '';
	return `/api/candidacies/${uuid}/logo${version}`;
}

export function candidacyLogoUrl(candidacy: Candidacy): string {
	return logoUrl(candidacy.uuid, candidacy.hasLogo, candidacy.logoUpdatedAt);
}

export function resultLogoUrl(row: ResultRow): string {
	return logoUrl(row.candidacyUuid, row.hasLogo, row.logoUpdatedAt);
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

// audienceSummary renders the group names allowed for one action. An empty
// audience means the election is open to everyone.
export function audienceSummary(groups: UserGroup[], groupUuids: string[]): string {
	if (groupUuids.length === 0) return 'Tous';
	const names = groupUuids.map(
		(uuid) => groups.find((group) => group.uuid === uuid)?.name ?? 'Groupe supprimé'
	);
	return names.join(', ');
}

export function candidateAudienceSummary(election: Election, groups: UserGroup[]): string {
	if (election.manualCandidacies) return "Désignés par l'organisateur";
	return audienceSummary(groups, election.candidateGroupUuids);
}

export function isPreRegistered(user: User): boolean {
	return !user.lastLoginAt;
}
