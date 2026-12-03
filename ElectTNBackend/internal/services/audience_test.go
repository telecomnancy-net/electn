package services

import (
	"errors"
	"testing"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
)

func TestEligibilityOpenElection(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)
	user := createUser(t, db)

	election, err := elections.CreateElection("Ouverte", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	eligibility, err := elections.GetEligibility(election.UUID, user.UUID)
	if err != nil {
		t.Fatalf("get eligibility: %v", err)
	}
	if eligibility.VoterRestricted || eligibility.CandidateRestricted {
		t.Fatalf("expected an open election, got %+v", eligibility)
	}
	if !eligibility.IsVoter || !eligibility.IsCandidate {
		t.Fatalf("expected everyone to be eligible, got %+v", eligibility)
	}
	if eligibility.CanVote || !eligibility.CanCandidacy {
		t.Fatalf("expected candidacy only while closed, got %+v", eligibility)
	}
}

func TestEligibilityClosedAfterOpening(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	election, err := elections.CreateElection("Clôturée", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if _, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open election: %v", err)
	}
	if _, err := elections.ToggleElectionOpen(election.UUID, false, owner.UUID, true); err != nil {
		t.Fatalf("close election: %v", err)
	}

	eligibility, err := elections.GetEligibility(election.UUID, owner.UUID)
	if err != nil {
		t.Fatalf("get eligibility: %v", err)
	}
	if eligibility.CanVote {
		t.Fatalf("expected voting to be closed, got %+v", eligibility)
	}
	if eligibility.CanCandidacy {
		t.Fatalf("expected candidacies to be closed after the vote, got %+v", eligibility)
	}
}

func TestEligibilityRestrictedVoteAndCandidacy(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)
	member := createUser(t, db)
	outsider := createUser(t, db)
	admin := createUser(t, db)
	if err := db.Model(admin).Update("is_admin", true).Error; err != nil {
		t.Fatalf("promote admin: %v", err)
	}

	voters, err := groups.CreateGroup("Corps électoral", "", owner.UUID)
	if err != nil {
		t.Fatalf("create voter group: %v", err)
	}
	candidates, err := groups.CreateGroup("Candidats", "", owner.UUID)
	if err != nil {
		t.Fatalf("create candidate group: %v", err)
	}
	if _, err := groups.AddMembers(voters.UUID, []MemberInput{{Email: member.Email}}); err != nil {
		t.Fatalf("add voter: %v", err)
	}
	if _, err := groups.AddMembers(candidates.UUID, []MemberInput{{Email: member.Email}}); err != nil {
		t.Fatalf("add candidate: %v", err)
	}

	election, err := elections.CreateElection("Restreinte", "", owner.UUID, true, false, ElectionSchedule{},
		[]uuid.UUID{voters.UUID}, []uuid.UUID{candidates.UUID})
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
		Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}
	if len(election.Audiences) != 2 {
		t.Fatalf("expected 2 audiences, got %d", len(election.Audiences))
	}

	memberEligibility, err := elections.GetEligibility(election.UUID, member.UUID)
	if err != nil {
		t.Fatalf("member eligibility: %v", err)
	}
	if !memberEligibility.IsVoter || !memberEligibility.IsCandidate || !memberEligibility.CanVote {
		t.Fatalf("expected member to be eligible, got %+v", memberEligibility)
	}

	for _, user := range []*models.User{outsider, admin} {
		eligibility, err := elections.GetEligibility(election.UUID, user.UUID)
		if err != nil {
			t.Fatalf("eligibility: %v", err)
		}
		if eligibility.IsVoter || eligibility.IsCandidate || eligibility.CanVote {
			t.Fatalf("expected %s to be excluded (admins do not bypass), got %+v", user.Email, eligibility)
		}
	}
}

func TestEligibilityUnionOfGroups(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)
	member := createUser(t, db)

	first, err := groups.CreateGroup("L1", "", owner.UUID)
	if err != nil {
		t.Fatalf("create first group: %v", err)
	}
	second, err := groups.CreateGroup("L2", "", owner.UUID)
	if err != nil {
		t.Fatalf("create second group: %v", err)
	}
	if _, err := groups.AddMembers(second.UUID, []MemberInput{{Email: member.Email}}); err != nil {
		t.Fatalf("add member: %v", err)
	}

	election, err := elections.CreateElection("Union", "", owner.UUID, true, false, ElectionSchedule{},
		[]uuid.UUID{first.UUID, second.UUID}, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
		Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}

	eligibility, err := elections.GetEligibility(election.UUID, member.UUID)
	if err != nil {
		t.Fatalf("get eligibility: %v", err)
	}
	if !eligibility.IsVoter || !eligibility.CanVote {
		t.Fatalf("expected membership of one group to be enough, got %+v", eligibility)
	}
}

func TestVoteRejectsIneligibleUser(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	groups := NewUserGroupService(db)
	votes := NewVoteService(db)
	owner := createUser(t, db)
	voter := createUser(t, db)
	candidate := createUser(t, db)

	group, err := groups.CreateGroup("Corps électoral", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}

	election, err := elections.CreateElection("Vote restreint", "", owner.UUID, true, false, ElectionSchedule{},
		[]uuid.UUID{group.UUID}, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
		Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}
	candidacy := createCandidacy(t, db, election, candidate)

	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); !errors.Is(err, ErrNotEligibleToVote) {
		t.Fatalf("expected ErrNotEligibleToVote, got %v", err)
	}
	if count := assertRawRowCount(t, db, &models.VoteCount{}, "candidacy_uuid = ? AND vote_count > 0", candidacy.UUID); count != 0 {
		t.Fatalf("expected no vote to be recorded, got %d", count)
	}
}

func TestCandidacyRejectsIneligibleUser(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	groups := NewUserGroupService(db)
	candidacies := NewCandidacyService(db)
	owner := createUser(t, db)
	outsider := createUser(t, db)

	group, err := groups.CreateGroup("Candidats", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	election, err := elections.CreateElection("Candidature restreinte", "", owner.UUID, false, false, ElectionSchedule{},
		nil, []uuid.UUID{group.UUID})
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	if _, err := candidacies.SubmitCandidacy(election.UUID, outsider.UUID, ""); !errors.Is(err, ErrNotEligibleCandidacy) {
		t.Fatalf("expected ErrNotEligibleCandidacy, got %v", err)
	}
}

func TestUpdateElectionApplyToGroupPropagatesAudiences(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	groups := NewElectionGroupService(db)
	userGroups := NewUserGroupService(db)
	owner := createUser(t, db)

	audience, err := userGroups.CreateGroup("Corps électoral", "", owner.UUID)
	if err != nil {
		t.Fatalf("create user group: %v", err)
	}
	club, err := groups.CreateGroup("Club", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create club: %v", err)
	}
	if len(club.Elections) != 3 {
		t.Fatalf("expected 3 elections, got %d", len(club.Elections))
	}

	target := club.Elections[0]
	groupUUIDs := []uuid.UUID{audience.UUID}
	updated, err := elections.UpdateElection(target.UUID, UpdateElectionParams{
		VoterGroupUUIDs: &groupUUIDs,
		ApplyToGroup:    true,
	}, owner.UUID, false)
	if err != nil {
		t.Fatalf("update election: %v", err)
	}
	if len(updated.Audiences) != 1 {
		t.Fatalf("expected the updated election to have one audience, got %d", len(updated.Audiences))
	}

	var count int64
	if err := db.Model(&models.ElectionAudience{}).
		Where("user_group_uuid = ? AND kind = ?", audience.UUID, models.AudienceKindVote).
		Count(&count).Error; err != nil {
		t.Fatalf("count audiences: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected audiences on all 3 club elections, got %d", count)
	}
}

func TestCreateElectionRejectsUnknownGroup(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	if _, err := elections.CreateElection("Bad", "", owner.UUID, false, false, ElectionSchedule{},
		[]uuid.UUID{uuid.New()}, nil); !errors.Is(err, ErrUserGroupNotFound) {
		t.Fatalf("expected ErrUserGroupNotFound, got %v", err)
	}
}
