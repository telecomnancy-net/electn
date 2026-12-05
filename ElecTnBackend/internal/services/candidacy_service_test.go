package services

import (
	"errors"
	"testing"

	"elect-tn-backend/internal/models"
)

func TestSubmitCandidacyCreatesVoteCount(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "hello")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}
	if candidacy.Message != "hello" {
		t.Fatalf("expected message to be stored, got %q", candidacy.Message)
	}

	if count := assertRowCount(t, db, &models.VoteCount{}, "candidacy_uuid = ? AND election_uuid = ?", candidacy.UUID, election.UUID); count != 1 {
		t.Fatalf("expected one vote count row, got %d", count)
	}
}

func TestSubmitCandidacyRejectsOpenElection(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, true)

	_, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if !errors.Is(err, ErrCandidacyClosed) {
		t.Fatalf("expected ErrCandidacyClosed, got %v", err)
	}

	if count := assertRowCount(t, db, &models.Candidacy{}, "election_uuid = ?", election.UUID); count != 0 {
		t.Fatalf("expected no candidacy, got %d", count)
	}
}

func TestSubmitCandidacyRejectsElectionClosedAfterOpening(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)
	elections := NewElectionService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	if _, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open election: %v", err)
	}
	closed, err := elections.ToggleElectionOpen(election.UUID, false, owner.UUID, true)
	if err != nil {
		t.Fatalf("close election: %v", err)
	}
	if !closed.HasBeenOpened {
		t.Fatalf("expected the election to remember it was opened")
	}

	_, err = candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if !errors.Is(err, ErrCandidacyClosed) {
		t.Fatalf("expected ErrCandidacyClosed after closing the vote, got %v", err)
	}
	if count := assertRowCount(t, db, &models.Candidacy{}, "election_uuid = ?", election.UUID); count != 0 {
		t.Fatalf("expected no candidacy, got %d", count)
	}
}

func TestSubmitCandidacyRejectsDuplicate(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	if _, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, ""); err != nil {
		t.Fatalf("first candidacy: %v", err)
	}

	_, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if !errors.Is(err, ErrCandidacyExists) {
		t.Fatalf("expected ErrCandidacyExists, got %v", err)
	}
}

func TestWithdrawCandidacyRemovesVoteCount(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	if err := candidacies.WithdrawCandidacy(candidacy.UUID, owner.UUID); err != nil {
		t.Fatalf("withdraw candidacy: %v", err)
	}

	if count := assertRawRowCount(t, db, &models.Candidacy{}, "uuid = ?", candidacy.UUID); count != 0 {
		t.Fatalf("expected candidacy row to be physically deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.VoteCount{}, "candidacy_uuid = ?", candidacy.UUID); count != 0 {
		t.Fatalf("expected vote count to be deleted, got %d", count)
	}
}

func TestWithdrawnCandidacyIsNotListed(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}
	if err := candidacies.WithdrawCandidacy(candidacy.UUID, owner.UUID); err != nil {
		t.Fatalf("withdraw candidacy: %v", err)
	}

	listed, err := candidacies.GetCandidaciesWithUserByElection(election.UUID)
	if err != nil {
		t.Fatalf("list candidacies: %v", err)
	}
	if len(listed) != 0 {
		t.Fatalf("expected withdrawn candidacy to be hidden, got %d row(s)", len(listed))
	}
}

func TestUpdateUserCandidacyMessage(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "initial")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	updated, err := candidacies.UpdateUserCandidacyMessage(
		election.UUID,
		owner.UUID,
		"  nouvelle profession de foi  ",
	)
	if err != nil {
		t.Fatalf("update candidacy: %v", err)
	}
	if updated.Message != "nouvelle profession de foi" {
		t.Fatalf("expected trimmed message, got %q", updated.Message)
	}

	reloaded, err := candidacies.GetCandidacyByUUID(candidacy.UUID)
	if err != nil {
		t.Fatalf("reload candidacy: %v", err)
	}
	if reloaded.Message != "nouvelle profession de foi" {
		t.Fatalf("expected message to be persisted, got %q", reloaded.Message)
	}
}

func TestUpdateUserCandidacyMessageRejectsAfterOpening(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)
	elections := NewElectionService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "initial")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}
	if _, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open election: %v", err)
	}

	_, err = candidacies.UpdateUserCandidacyMessage(election.UUID, owner.UUID, "changed")
	if !errors.Is(err, ErrCandidacyClosed) {
		t.Fatalf("expected ErrCandidacyClosed, got %v", err)
	}

	reloaded, err := candidacies.GetCandidacyByUUID(candidacy.UUID)
	if err != nil {
		t.Fatalf("reload candidacy: %v", err)
	}
	if reloaded.Message != "initial" {
		t.Fatalf("expected message to stay unchanged, got %q", reloaded.Message)
	}
}

func TestUpdateUserCandidacyMessageRequiresOwnCandidacy(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	other := createUser(t, db)
	election := createElection(t, db, owner, false)

	if _, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "initial"); err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	_, err := candidacies.UpdateUserCandidacyMessage(election.UUID, other.UUID, "changed")
	if !errors.Is(err, ErrCandidacyNotFound) {
		t.Fatalf("expected ErrCandidacyNotFound, got %v", err)
	}
}

func TestWithdrawUserCandidacy(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	if err := candidacies.WithdrawUserCandidacy(election.UUID, owner.UUID); err != nil {
		t.Fatalf("withdraw candidacy: %v", err)
	}

	if count := assertRawRowCount(t, db, &models.Candidacy{}, "uuid = ?", candidacy.UUID); count != 0 {
		t.Fatalf("expected candidacy row to be deleted, got %d", count)
	}
}

func TestWithdrawUserCandidacyIsIdempotent(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	if _, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, ""); err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	if err := candidacies.WithdrawUserCandidacy(election.UUID, owner.UUID); err != nil {
		t.Fatalf("first withdraw: %v", err)
	}
	// A double click or a concurrent tab must not turn a successful withdrawal
	// into a 404: the desired end state is already reached.
	if err := candidacies.WithdrawUserCandidacy(election.UUID, owner.UUID); err != nil {
		t.Fatalf("second withdraw should be a no-op, got %v", err)
	}
}

func TestGetCandidacyWithUserIncludesDisplayName(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "hello")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	loaded, err := candidacies.GetCandidacyWithUser(candidacy.UUID)
	if err != nil {
		t.Fatalf("get candidacy: %v", err)
	}
	if loaded.UserName != owner.Name {
		t.Fatalf("expected user name %q, got %q", owner.Name, loaded.UserName)
	}
	if loaded.HasLogo {
		t.Fatal("new candidacy should not have a logo")
	}
}

func TestWithdrawCandidacyRejectsOtherUser(t *testing.T) {
	db := newTestDB(t)
	candidacies := NewCandidacyService(db)

	owner := createUser(t, db)
	other := createUser(t, db)
	election := createElection(t, db, owner, false)

	candidacy, err := candidacies.SubmitCandidacy(election.UUID, owner.UUID, "")
	if err != nil {
		t.Fatalf("submit candidacy: %v", err)
	}

	err = candidacies.WithdrawCandidacy(candidacy.UUID, other.UUID)
	if !errors.Is(err, ErrCandidacyNotOwned) {
		t.Fatalf("expected ErrCandidacyNotOwned, got %v", err)
	}
}
