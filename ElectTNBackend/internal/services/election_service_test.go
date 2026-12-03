package services

import (
	"errors"
	"testing"

	"elect-tn-backend/internal/models"
)

func TestDeleteElectionRemovesDependents(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createElection(t, db, owner, true)
	candidacy := createCandidacy(t, db, election, owner)

	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("vote: %v", err)
	}

	if err := elections.DeleteElection(election.UUID, owner.UUID, false); err != nil {
		t.Fatalf("delete election: %v", err)
	}

	if count := assertRawRowCount(t, db, &models.Election{}, "uuid = ?", election.UUID); count != 0 {
		t.Fatalf("expected election row to be physically deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.Candidacy{}, "election_uuid = ?", election.UUID); count != 0 {
		t.Fatalf("expected candidacies to be physically deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.VoteCount{}, "election_uuid = ?", election.UUID); count != 0 {
		t.Fatalf("expected vote counts to be deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.UserVoteTracking{}, "election_uuid = ?", election.UUID); count != 0 {
		t.Fatalf("expected vote trackings to be physically deleted, got %d", count)
	}
}

func TestDeleteElectionRequiresAdminOrCreator(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)

	owner := createUser(t, db)
	other := createUser(t, db)
	election := createElection(t, db, owner, false)

	err := elections.DeleteElection(election.UUID, other.UUID, false)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}

	if count := assertRowCount(t, db, &models.Election{}, "uuid = ?", election.UUID); count != 1 {
		t.Fatalf("expected election to still exist, got %d", count)
	}
}

func TestDeleteElectionAllowsAdmin(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)

	owner := createUser(t, db)
	admin := createUser(t, db)
	election := createElection(t, db, owner, false)

	if err := elections.DeleteElection(election.UUID, admin.UUID, true); err != nil {
		t.Fatalf("delete election as admin: %v", err)
	}
}
