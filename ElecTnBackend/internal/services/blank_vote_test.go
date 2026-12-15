package services

import (
	"errors"
	"sync"
	"testing"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
)

func TestVoteBlankLeavesNoBlankTrace(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)

	if err := votes.VoteBlank(election.UUID, voter.UUID); err != nil {
		t.Fatalf("blank vote: %v", err)
	}

	tracking, err := votes.GetVoteStatus(election.UUID, voter.UUID)
	if err != nil {
		t.Fatalf("get vote status: %v", err)
	}
	if tracking == nil {
		t.Fatal("expected a vote tracking row")
	}
	if count := countVoteTrackings(t, db, election.UUID); count != 1 {
		t.Fatalf("expected 1 tracking row, got %d", count)
	}

	// The tracking row must not carry a blank marker: the database only knows
	// that the voter took part, never how they voted.
	var hasBlankColumn bool
	if err := db.Raw(`SELECT EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_name = 'user_vote_trackings' AND column_name = 'is_blank'
	)`).Scan(&hasBlankColumn).Error; err != nil {
		t.Fatalf("check tracking columns: %v", err)
	}
	if hasBlankColumn {
		t.Fatal("user_vote_trackings must not store a blank marker")
	}

	// Blank votes must not have a dedicated table either: they are derived.
	var hasBlankTable bool
	if err := db.Raw(`SELECT EXISTS (
		SELECT 1 FROM information_schema.tables WHERE table_name = 'blank_vote_counts'
	)`).Scan(&hasBlankTable).Error; err != nil {
		t.Fatalf("check blank vote table: %v", err)
	}
	if hasBlankTable {
		t.Fatal("blank votes must not be stored in a dedicated table")
	}

	closeElection(t, db, election)

	results, err := NewElectionService(db).GetElectionResults(election.UUID)
	if err != nil {
		t.Fatalf("get results: %v", err)
	}
	if results.TotalVotes != 1 || results.BlankVotes != 1 {
		t.Fatalf("expected 1 total and 1 blank vote, got %+v", results)
	}
	if results.BlankPercentage != 100 {
		t.Fatalf("expected 100%% blank, got %f", results.BlankPercentage)
	}
}

func TestVoteBlankRejectsClosedElection(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, false)

	if err := votes.VoteBlank(election.UUID, voter.UUID); !errors.Is(err, ErrElectionClosed) {
		t.Fatalf("expected ErrElectionClosed, got %v", err)
	}
	if count := countVoteTrackings(t, db, election.UUID); count != 0 {
		t.Fatalf("expected no vote tracking, got %d", count)
	}
}

func TestVoteBlankRejectsDoubleVote(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)

	if err := votes.VoteBlank(election.UUID, voter.UUID); err != nil {
		t.Fatalf("first blank vote: %v", err)
	}
	if err := votes.VoteBlank(election.UUID, voter.UUID); !errors.Is(err, ErrAlreadyVoted) {
		t.Fatalf("expected ErrAlreadyVoted, got %v", err)
	}
	if count := countVoteTrackings(t, db, election.UUID); count != 1 {
		t.Fatalf("expected 1 tracking row after duplicate, got %d", count)
	}
}

func TestVoteBlankRespectsAudience(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)
	elections := NewElectionService(db)
	groups := NewUserGroupService(db)

	owner := createUser(t, db)
	member := createUser(t, db)
	outsider := createUser(t, db)

	voters, err := groups.CreateGroup("Corps électoral", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if _, err := groups.AddMembers(voters.UUID, []MemberInput{{Email: member.Email}}); err != nil {
		t.Fatalf("add member: %v", err)
	}

	election, err := elections.CreateElection("Restreinte", "", owner.UUID, true, false, ElectionSchedule{}, []uuid.UUID{voters.UUID}, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
		Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}

	if err := votes.VoteBlank(election.UUID, outsider.UUID); !errors.Is(err, ErrNotEligibleToVote) {
		t.Fatalf("expected ErrNotEligibleToVote for outsider, got %v", err)
	}
	if err := votes.VoteBlank(election.UUID, member.UUID); err != nil {
		t.Fatalf("expected member to vote blank, got %v", err)
	}
}

func TestResultsMixCandidateAndBlankVotes(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	candidateVoter := createUser(t, db)
	blankVoter := createUser(t, db)
	election := createElection(t, db, owner, true)
	candidacy := createCandidacy(t, db, election, owner)

	if err := votes.Vote(election.UUID, candidateVoter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("candidate vote: %v", err)
	}
	if err := votes.VoteBlank(election.UUID, blankVoter.UUID); err != nil {
		t.Fatalf("blank vote: %v", err)
	}

	closeElection(t, db, election)

	results, err := NewElectionService(db).GetElectionResults(election.UUID)
	if err != nil {
		t.Fatalf("get results: %v", err)
	}
	if results.TotalVotes != 2 || results.BlankVotes != 1 {
		t.Fatalf("expected 2 total and 1 blank vote, got %+v", results)
	}
	if results.BlankPercentage != 50 {
		t.Fatalf("expected 50%% blank, got %f", results.BlankPercentage)
	}
	if len(results.Results) != 1 || results.Results[0].Percentage != 50 {
		t.Fatalf("expected one candidate at 50%%, got %+v", results.Results)
	}
}

func TestVoteBlankConcurrentVotesAreCounted(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, true)

	const voters = 25
	users := make([]*models.User, voters)
	for i := range users {
		users[i] = createUser(t, db)
	}

	var wg sync.WaitGroup
	errs := make(chan error, voters)
	for _, user := range users {
		wg.Add(1)
		go func(user *models.User) {
			defer wg.Done()
			errs <- votes.VoteBlank(election.UUID, user.UUID)
		}(user)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Errorf("concurrent blank vote failed: %v", err)
		}
	}

	if recorded := countVoteTrackings(t, db, election.UUID); recorded != voters {
		t.Fatalf("expected %d vote trackings, got %d", voters, recorded)
	}

	closeElection(t, db, election)

	results, err := NewElectionService(db).GetElectionResults(election.UUID)
	if err != nil {
		t.Fatalf("get results: %v", err)
	}
	if results.BlankVotes != voters || results.TotalVotes != voters {
		t.Fatalf("expected %d blank votes out of %d, got %+v", voters, voters, results)
	}
}
