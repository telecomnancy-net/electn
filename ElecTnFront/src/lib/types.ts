export interface User {
	uuid: string;
	email: string;
	name: string;
	isAdmin: boolean;
	lastLoginAt: string;
}

export interface Election {
	uuid: string;
	title: string;
	description: string;
	isOpen: boolean;
	hasBeenOpened: boolean;
	opensAt: string;
	closesAt: string;
	candidacyOpensAt: string;
	candidacyPhase: CandidacyPhase;
	candidacyCount: number;
	isLiveResults: boolean;
	manualCandidacies: boolean;
	groupUuid: string;
	role: ElectionRole | '';
	voterGroupUuids: string[];
	candidateGroupUuids: string[];
	createdByUuid: string;
	createdAt: string;
	updatedAt: string;
}

export interface UserGroup {
	uuid: string;
	name: string;
	description: string;
	createdByUuid: string;
	memberCount: number;
	electionCount: number;
	createdAt: string;
	updatedAt: string;
}

export interface UserGroupMember {
	userUuid: string;
	email: string;
	name: string;
	addedAt: string;
	lastLoginAt: string;
}

export interface ImportSkip {
	line: number;
	email: string;
	reason: string;
}

export interface UserImportReport {
	totalRows: number;
	createdUsers: number;
	existingUsers: number;
	addedMembers: number;
	alreadyMembers: number;
	skipped: ImportSkip[];
}

export interface ElectionEligibility {
	isOpen: boolean;
	voterRestricted: boolean;
	candidateRestricted: boolean;
	isVoter: boolean;
	isCandidate: boolean;
	canVote: boolean;
	canCandidacy: boolean;
}

export interface Candidacy {
	uuid: string;
	userUuid: string;
	electionUuid: string;
	userName: string;
	name: string;
	message: string;
	hasLogo: boolean;
	logoUpdatedAt: string;
	createdAt: string;
}

export interface ResultRow {
	candidacyUuid: string;
	candidateName: string;
	voteCount: number;
	percentage: number;
	hasLogo: boolean;
	logoUpdatedAt: string;
}

export interface ElectionResults {
	electionUuid: string;
	electionTitle: string;
	totalVotes: number;
	blankVotes: number;
	blankPercentage: number;
	results: ResultRow[];
}

export type ElectionPhase = 'preparation' | 'open' | 'closed';

export type ElectionRole = 'president' | 'secretary' | 'treasurer';

export type CandidacyPhase = 'manual' | 'scheduled' | 'open' | 'closed';

export interface ElectionGroup {
	uuid: string;
	title: string;
	description: string;
	createdByUuid: string;
	createdAt: string;
	updatedAt: string;
	elections: Election[];
}

export interface BallotElection {
	election: Election;
	candidacies: Candidacy[];
	hasVoted: boolean;
}

export interface BallotGroup {
	uuid: string;
	title: string;
	description: string;
	elections: BallotElection[];
}

export interface Ballot {
	groups: BallotGroup[];
}

export type AnnouncementCampaignStatus = 'queued' | 'sending' | 'completed' | 'failed';

export interface AnnouncementCampaign {
	uuid: string;
	subject: string;
	intro: string;
	status: AnnouncementCampaignStatus;
	totalRecipients: number;
	sentCount: number;
	failedCount: number;
	lastError: string;
	createdByUuid: string;
	createdAt: string;
	startedAt: string;
	finishedAt: string;
}

export interface AnnouncementFailure {
	email: string;
	error: string;
}

export interface AnnouncementPreview {
	recipientCount: number;
	skippedUserCount: number;
	subject: string;
	html: string;
	text: string;
}
