package services

import (
	"errors"
	"testing"

	"elect-tn-backend/internal/models"
)

func TestElectionMutationsExposeCandidacyCount(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)

	owner := createUser(t, db)
	election, err := elections.CreateElection("Scrutin", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	createCandidacy(t, db, election, owner)

	title := "Scrutin renommé"
	updated, err := elections.UpdateElection(election.UUID, UpdateElectionParams{Title: &title}, owner.UUID, false)
	if err != nil {
		t.Fatalf("update election: %v", err)
	}
	if updated.CandidacyCount != 1 {
		t.Fatalf("expected the update response to expose 1 candidacy, got %d", updated.CandidacyCount)
	}

	opened, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, false)
	if err != nil {
		t.Fatalf("open election: %v", err)
	}
	if opened.CandidacyCount != 1 {
		t.Fatalf("expected the open response to expose 1 candidacy, got %d", opened.CandidacyCount)
	}
}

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

func TestGetElectionResultsVisibility(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	setLiveResults := func(t *testing.T, election *models.Election) {
		t.Helper()
		if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
			Update("is_live_results", true).Error; err != nil {
			t.Fatalf("enable live results: %v", err)
		}
	}

	t.Run("preparation hides results", func(t *testing.T) {
		election := createElection(t, db, owner, false)
		if _, err := elections.GetElectionResults(election.UUID); !errors.Is(err, ErrResultsNotAvailable) {
			t.Fatalf("expected ErrResultsNotAvailable, got %v", err)
		}
	})

	t.Run("live results are public during preparation", func(t *testing.T) {
		election := createElection(t, db, owner, false)
		setLiveResults(t, election)
		if _, err := elections.GetElectionResults(election.UUID); err != nil {
			t.Fatalf("expected live results to be available, got %v", err)
		}
	})

	t.Run("open election hides results", func(t *testing.T) {
		election := createElection(t, db, owner, true)
		if _, err := elections.GetElectionResults(election.UUID); !errors.Is(err, ErrResultsNotAvailable) {
			t.Fatalf("expected ErrResultsNotAvailable, got %v", err)
		}
	})

	t.Run("open election exposes live results", func(t *testing.T) {
		election := createElection(t, db, owner, true)
		setLiveResults(t, election)
		if _, err := elections.GetElectionResults(election.UUID); err != nil {
			t.Fatalf("expected live results to be available, got %v", err)
		}
	})

	t.Run("closed election exposes final results", func(t *testing.T) {
		election := createElection(t, db, owner, false)
		if _, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true); err != nil {
			t.Fatalf("open election: %v", err)
		}
		if _, err := elections.ToggleElectionOpen(election.UUID, false, owner.UUID, true); err != nil {
			t.Fatalf("close election: %v", err)
		}
		if _, err := elections.GetElectionResults(election.UUID); err != nil {
			t.Fatalf("expected final results to be available once closed, got %v", err)
		}
	})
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
