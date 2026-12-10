package services

import (
	"errors"
	"testing"
	"time"
)

func TestScheduledCandidacyWindowBlocksSubmission(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	candidacies := NewCandidacyService(db)
	owner := createUser(t, db)
	candidate := createUser(t, db)

	opensAt := time.Now().Add(48 * time.Hour)
	candidacyOpensAt := time.Now().Add(24 * time.Hour)
	election, err := elections.CreateElection("Programmée", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt:          &opensAt,
		CandidacyOpensAt: &candidacyOpensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	eligibility, err := elections.GetEligibility(election.UUID, candidate.UUID)
	if err != nil {
		t.Fatalf("get eligibility: %v", err)
	}
	if eligibility.CanCandidacy {
		t.Fatal("candidacies must stay closed before their start date")
	}

	if _, err := candidacies.SubmitCandidacy(election.UUID, candidate.UUID, ""); !errors.Is(err, ErrCandidacyNotOpenYet) {
		t.Fatalf("expected ErrCandidacyNotOpenYet, got %v", err)
	}
}

func TestCandidacyWindowIsOpenOnceStartDatePassed(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	candidacies := NewCandidacyService(db)
	owner := createUser(t, db)
	candidate := createUser(t, db)

	candidacyOpensAt := time.Now().Add(-time.Minute)
	election, err := elections.CreateElection("Ouverte", "", owner.UUID, false, false, ElectionSchedule{
		CandidacyOpensAt: &candidacyOpensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	eligibility, err := elections.GetEligibility(election.UUID, candidate.UUID)
	if err != nil {
		t.Fatalf("get eligibility: %v", err)
	}
	if !eligibility.CanCandidacy {
		t.Fatal("candidacies must be open once their start date has passed")
	}

	if _, err := candidacies.SubmitCandidacy(election.UUID, candidate.UUID, ""); err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}
}

func TestManualCandidaciesIgnoreTheWindow(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	candidacyOpensAt := time.Now().Add(time.Hour)
	election, err := elections.CreateElection("Manuelle", "", owner.UUID, false, true, ElectionSchedule{
		CandidacyOpensAt: &candidacyOpensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if election.CandidacyOpensAt != nil {
		t.Fatalf("expected the window to be ignored for manual candidacies, got %v", election.CandidacyOpensAt)
	}
}

// A hidden form field can still submit a candidacy start after the organiser
// switched to manual candidates. The value must be dropped before validation,
// otherwise the request fails on a field the user can no longer see.
func TestManualCandidaciesIgnoreAnInvalidWindow(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	groups := NewElectionGroupService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(time.Hour)
	lateStart := opensAt.Add(time.Hour)

	election, err := elections.CreateElection("Manuelle", "", owner.UUID, false, true, ElectionSchedule{
		OpensAt:          &opensAt,
		CandidacyOpensAt: &lateStart,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create manual election: %v", err)
	}
	if election.CandidacyOpensAt != nil {
		t.Fatalf("expected the window to be ignored, got %v", election.CandidacyOpensAt)
	}

	group, err := groups.CreateGroup("Club", "", owner.UUID, false, true, ElectionSchedule{
		OpensAt:          &opensAt,
		CandidacyOpensAt: &lateStart,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create manual group: %v", err)
	}
	for _, groupElection := range group.Elections {
		if groupElection.CandidacyOpensAt != nil {
			t.Fatalf("expected the window to be ignored for group election %s, got %v", groupElection.Title, groupElection.CandidacyOpensAt)
		}
	}
}

func TestUpdateElectionSetsAndClearsCandidacyStart(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	election, err := elections.CreateElection("Modifiable", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	candidacyOpensAt := time.Now().Add(2 * time.Hour)
	updated, err := elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeCandidacyOpensAt: true,
		CandidacyOpensAt:       &candidacyOpensAt,
	}, owner.UUID, true)
	if err != nil {
		t.Fatalf("set candidacy start: %v", err)
	}
	if updated.CandidacyOpensAt == nil ||
		updated.CandidacyOpensAt.Sub(candidacyOpensAt).Abs() > time.Millisecond {
		t.Fatalf("expected candidacy start %v, got %v", candidacyOpensAt, updated.CandidacyOpensAt)
	}

	cleared, err := elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeCandidacyOpensAt: true,
	}, owner.UUID, true)
	if err != nil {
		t.Fatalf("clear candidacy start: %v", err)
	}
	if cleared.CandidacyOpensAt != nil {
		t.Fatalf("expected the candidacy start to be cleared, got %v", cleared.CandidacyOpensAt)
	}
}

func TestUpdateElectionRejectsCandidacyStartAfterOpening(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(24 * time.Hour)
	election, err := elections.CreateElection("Déjà programmée", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt: &opensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	lateStart := opensAt.Add(2 * time.Hour)
	_, err = elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeCandidacyOpensAt: true,
		CandidacyOpensAt:       &lateStart,
	}, owner.UUID, true)
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}
