export interface User {
	uuid: string;
	email: string;
	name: string;
	isAdmin: boolean;
}

export interface Election {
	uuid: string;
	title: string;
	description: string;
	isOpen: boolean;
	isLiveResults: boolean;
	groupUuid: string;
	role: ElectionRole | '';
	createdByUuid: string;
	createdAt: string;
	updatedAt: string;
}

export interface Candidacy {
	uuid: string;
	userUuid: string;
	electionUuid: string;
	userName: string;
	message: string;
	createdAt: string;
}

export interface ResultRow {
	candidacyUuid: string;
	candidateName: string;
	voteCount: number;
	percentage: number;
}

export interface ElectionResults {
	electionUuid: string;
	electionTitle: string;
	totalVotes: number;
	results: ResultRow[];
}

export type ElectionPhase = 'preparation' | 'open';

export type ElectionRole = 'president' | 'secretary' | 'treasurer';

export interface ElectionGroup {
	uuid: string;
	title: string;
	description: string;
	createdByUuid: string;
	createdAt: string;
	updatedAt: string;
	elections: Election[];
}
