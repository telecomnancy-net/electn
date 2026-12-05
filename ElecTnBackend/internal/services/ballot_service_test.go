package services

import (
	"testing"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
)

func electionByRole(t *testing.T, group *models.ElectionGroup, role string) *models.Election {
	t.Helper()
	for i := range group.Elections {
		if group.Elections[i].Role == role {
			return &group.Elections[i]
		}
	}
	t.Fatalf("group has no %s election", role)
	return nil
}

func TestBallotIncludesOpenClubElectionsWithCandidatesAndVoteStatus(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	clubs := NewElectionGroupService(db)
	candidacies := NewCandidacyService(db)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)

	club, err := clubs.CreateGroup("BDE", "Bureau des élèves", owner.UUID, false, true, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create club: %v", err)
	}

	// Candidates are added before the vote opens; manual candidacies are only
	// accepted while the election is still in its preparation phase.
	president := electionByRole(t, club, models.RolePresident)
	secretary := electionByRole(t, club, models.RoleSecretary)

	listA, err := candidacies.AddManualCandidacy(president.UUID, owner.UUID, false, "Liste A", "Profession de foi A", nil)
	if err != nil {
		t.Fatalf("add candidate A: %v", err)
	}
	if _, err := candidacies.AddManualCandidacy(president.UUID, owner.UUID, false, "Liste B", "Profession de foi B", nil); err != nil {
		t.Fatalf("add candidate B: %v", err)
	}

	if _, err := clubs.ToggleGroupOpen(club.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open club: %v", err)
	}

	if err := votes.Vote(president.UUID, voter.UUID, listA.UUID); err != nil {
		t.Fatalf("vote for Liste A: %v", err)
	}
	if err := votes.VoteBlank(secretary.UUID, voter.UUID); err != nil {
		t.Fatalf("blank vote: %v", err)
	}

	// A standalone open election must not leak into the club ballot.
	createElection(t, db, owner, true)

	ballot, err := elections.GetBallot(voter.UUID)
	if err != nil {
		t.Fatalf("get ballot: %v", err)
	}

	if len(ballot.Groups) != 1 {
		t.Fatalf("expected 1 club, got %d", len(ballot.Groups))
	}
	group := ballot.Groups[0]
	if group.Title != "BDE" || group.Description != "Bureau des élèves" {
		t.Fatalf("unexpected group: %+v", group)
	}
	if len(group.Elections) != 3 {
		t.Fatalf("expected 3 elections, got %d", len(group.Elections))
	}

	// The three roles must keep their canonical order.
	wantRoles := []string{models.RolePresident, models.RoleSecretary, models.RoleTreasurer}
	for i, want := range wantRoles {
		if group.Elections[i].Election.Role != want {
			t.Fatalf("election %d: expected role %q, got %q", i, want, group.Elections[i].Election.Role)
		}
	}

	presidentBallot := group.Elections[0]
	if !presidentBallot.HasVoted || presidentBallot.VotedBlank {
		t.Fatalf("expected a candidate vote on the presidency, got %+v", presidentBallot)
	}
	if len(presidentBallot.Candidacies) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(presidentBallot.Candidacies))
	}
	messages := map[string]string{}
	for _, candidacy := range presidentBallot.Candidacies {
		messages[candidacy.Name] = candidacy.Message
	}
	if messages["Liste A"] != "Profession de foi A" || messages["Liste B"] != "Profession de foi B" {
		t.Fatalf("unexpected candidate messages: %+v", messages)
	}

	secretaryBallot := group.Elections[1]
	if !secretaryBallot.HasVoted || !secretaryBallot.VotedBlank {
		t.Fatalf("expected a blank vote on the secretary election, got %+v", secretaryBallot)
	}
	if len(secretaryBallot.Candidacies) != 0 {
		t.Fatalf("expected no candidate on the secretary election, got %d", len(secretaryBallot.Candidacies))
	}

	treasurerBallot := group.Elections[2]
	if treasurerBallot.HasVoted {
		t.Fatalf("expected no vote on the treasurer election, got %+v", treasurerBallot)
	}
}

func TestBallotFiltersIneligibleAndClosedElections(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	clubs := NewElectionGroupService(db)
	userGroups := NewUserGroupService(db)

	owner := createUser(t, db)
	member := createUser(t, db)
	outsider := createUser(t, db)

	electorate, err := userGroups.CreateGroup("Corps électoral", "", owner.UUID)
	if err != nil {
		t.Fatalf("create electorate group: %v", err)
	}
	if _, err := userGroups.AddMembers(electorate.UUID, []MemberInput{{Email: member.Email}}); err != nil {
		t.Fatalf("add member: %v", err)
	}

	club, err := clubs.CreateGroup("BDE", "", owner.UUID, false, false, ElectionSchedule{},
		[]uuid.UUID{electorate.UUID}, nil)
	if err != nil {
		t.Fatalf("create club: %v", err)
	}
	if _, err := clubs.ToggleGroupOpen(club.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open club: %v", err)
	}

	memberBallot, err := elections.GetBallot(member.UUID)
	if err != nil {
		t.Fatalf("member ballot: %v", err)
	}
	if len(memberBallot.Groups) != 1 || len(memberBallot.Groups[0].Elections) != 3 {
		t.Fatalf("expected the member to see the three club elections, got %+v", memberBallot)
	}

	outsiderBallot, err := elections.GetBallot(outsider.UUID)
	if err != nil {
		t.Fatalf("outsider ballot: %v", err)
	}
	if len(outsiderBallot.Groups) != 0 {
		t.Fatalf("expected the outsider to see no club, got %+v", outsiderBallot)
	}

	if _, err := clubs.ToggleGroupOpen(club.UUID, false, owner.UUID, true); err != nil {
		t.Fatalf("close club: %v", err)
	}

	closedBallot, err := elections.GetBallot(member.UUID)
	if err != nil {
		t.Fatalf("closed ballot: %v", err)
	}
	if len(closedBallot.Groups) != 0 {
		t.Fatalf("expected no election once the club is closed, got %+v", closedBallot)
	}
}
