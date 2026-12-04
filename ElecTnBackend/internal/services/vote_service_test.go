package services

import (
	"errors"
	"sync"
	"testing"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestVoteRecordsOneVote(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)
	candidacy := createCandidacy(t, db, election, owner)

	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("vote: %v", err)
	}

	count, err := votes.GetVoteCount(election.UUID, candidacy.UUID)
	if err != nil {
		t.Fatalf("get vote count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 vote, got %d", count)
	}

	hasVoted, err := votes.HasVoted(election.UUID, voter.UUID)
	if err != nil {
		t.Fatalf("has voted: %v", err)
	}
	if !hasVoted {
		t.Fatal("expected voter to be marked as having voted")
	}
}

func TestVoteRejectsClosedElection(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, false)
	candidacy := createCandidacy(t, db, election, owner)

	err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID)
	if !errors.Is(err, ErrElectionClosed) {
		t.Fatalf("expected ErrElectionClosed, got %v", err)
	}

	count := countVoteTrackings(t, db, election.UUID)
	if count != 0 {
		t.Fatalf("expected no vote to be recorded, got %d", count)
	}
}

func TestVoteRejectsUnknownElection(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)
	candidacy := createCandidacy(t, db, election, owner)

	err := votes.Vote(uuid.New(), voter.UUID, candidacy.UUID)
	if !errors.Is(err, ErrElectionNotFound) {
		t.Fatalf("expected ErrElectionNotFound, got %v", err)
	}
}

func TestVoteRejectsCandidacyFromAnotherElection(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)
	otherElection := createElection(t, db, owner, true)
	otherCandidacy := createCandidacy(t, db, otherElection, owner)
	_ = createCandidacy(t, db, election, owner)

	err := votes.Vote(election.UUID, voter.UUID, otherCandidacy.UUID)
	if !errors.Is(err, ErrCandidacyNotFound) {
		t.Fatalf("expected ErrCandidacyNotFound, got %v", err)
	}
}

func TestVoteRejectsDoubleVote(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)
	candidacy := createCandidacy(t, db, election, owner)

	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("first vote: %v", err)
	}

	err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID)
	if !errors.Is(err, ErrAlreadyVoted) {
		t.Fatalf("expected ErrAlreadyVoted, got %v", err)
	}

	count, err := votes.GetVoteCount(election.UUID, candidacy.UUID)
	if err != nil {
		t.Fatalf("get vote count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 vote after duplicate, got %d", count)
	}
}

// TestVoteConcurrentVotesAreCounted is the regression test for the lost update:
// every concurrent vote must be reflected in vote_count.
func TestVoteConcurrentVotesAreCounted(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, true)
	candidacy := createCandidacy(t, db, election, owner)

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
			errs <- votes.Vote(election.UUID, user.UUID, candidacy.UUID)
		}(user)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Errorf("concurrent vote failed: %v", err)
		}
	}

	count, err := votes.GetVoteCount(election.UUID, candidacy.UUID)
	if err != nil {
		t.Fatalf("get vote count: %v", err)
	}
	if count != voters {
		t.Fatalf("expected %d votes, got %d (lost update)", voters, count)
	}

	recorded := countVoteTrackings(t, db, election.UUID)
	if recorded != voters {
		t.Fatalf("expected %d vote trackings, got %d", voters, recorded)
	}
}

func TestHasVotedPropagatesDatabaseError(t *testing.T) {
	db := newTestDB(t)
	votes := NewVoteService(db)

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get underlying sql.DB: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	if _, err := votes.HasVoted(uuid.New(), uuid.New()); err == nil {
		t.Fatal("expected HasVoted to return a database error, got nil")
	}
}

func countVoteTrackings(t *testing.T, db *gorm.DB, electionUUID uuid.UUID) int64 {
	t.Helper()
	var count int64
	if err := db.Model(&models.UserVoteTracking{}).
		Where("election_uuid = ?", electionUUID).
		Count(&count).Error; err != nil {
		t.Fatalf("count vote trackings: %v", err)
	}
	return count
}
