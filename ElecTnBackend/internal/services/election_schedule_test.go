package services

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCreateElectionRejectsInvalidSchedule(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(time.Hour)
	closesAt := opensAt.Add(-time.Minute)

	_, err := elections.CreateElection("Bad", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt:  &opensAt,
		ClosesAt: &closesAt,
	}, nil, nil)
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}

func TestCreateElectionRejectsCandidacyStartAfterOpening(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(time.Hour)
	cases := map[string]time.Time{
		"at the opening": opensAt,
		"after":          opensAt.Add(time.Minute),
	}
	for name, candidacyOpensAt := range cases {
		t.Run(name, func(t *testing.T) {
			start := candidacyOpensAt
			_, err := elections.CreateElection("Bad", "", owner.UUID, false, false, ElectionSchedule{
				OpensAt:          &opensAt,
				CandidacyOpensAt: &start,
			}, nil, nil)
			if !errors.Is(err, ErrInvalidSchedule) {
				t.Fatalf("expected ErrInvalidSchedule, got %v", err)
			}
		})
	}
}

func TestScheduledTransitionOpensElection(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(-time.Minute)
	election, err := elections.CreateElection("Programmée", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt: &opensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if election.IsOpen {
		t.Fatal("a scheduled election must start closed")
	}

	transitions, err := elections.ApplyScheduledTransitions(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("apply transitions: %v", err)
	}
	if transitions.Opened != 1 || transitions.Closed != 0 {
		t.Fatalf("expected one opening, got %+v", transitions)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if !stored.IsOpen || !stored.HasBeenOpened {
		t.Fatalf("expected the election to be open and marked opened, got %+v", stored)
	}
	if stored.OpensAt != nil {
		t.Fatalf("expected the consumed opening date to be cleared, got %v", stored.OpensAt)
	}
}

func TestScheduledTransitionWaitsForOpeningDate(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(time.Hour)
	election, err := elections.CreateElection("Future", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt: &opensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	if _, err := elections.ApplyScheduledTransitions(context.Background(), time.Now()); err != nil {
		t.Fatalf("apply transitions: %v", err)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if stored.IsOpen {
		t.Fatal("the election must not open before its scheduled date")
	}
	if stored.OpensAt == nil {
		t.Fatal("the pending opening date must be kept")
	}
}

func TestScheduledTransitionClosesElection(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	closesAt := time.Now().Add(time.Hour)
	election, err := elections.CreateElection("Fermeture", "", owner.UUID, false, false, ElectionSchedule{
		ClosesAt: &closesAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if _, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open election: %v", err)
	}

	transitions, err := elections.ApplyScheduledTransitions(context.Background(), closesAt.Add(time.Minute))
	if err != nil {
		t.Fatalf("apply transitions: %v", err)
	}
	if transitions.Closed != 1 {
		t.Fatalf("expected one closing, got %+v", transitions)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if stored.IsOpen {
		t.Fatal("expected the election to be closed")
	}
	if stored.ClosesAt != nil {
		t.Fatalf("expected the consumed closing date to be cleared, got %v", stored.ClosesAt)
	}
}

func TestScheduledTransitionAppliesMissedWindow(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(-2 * time.Hour)
	closesAt := time.Now().Add(-time.Hour)
	election, err := elections.CreateElection("Fenêtre manquée", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt:  &opensAt,
		ClosesAt: &closesAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	if _, err := elections.ApplyScheduledTransitions(context.Background(), time.Now()); err != nil {
		t.Fatalf("apply transitions: %v", err)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if stored.IsOpen {
		t.Fatal("an elapsed window must end closed")
	}
	if !stored.HasBeenOpened {
		t.Fatal("an elapsed window must still end the candidacy phase")
	}
	if stored.OpensAt != nil || stored.ClosesAt != nil {
		t.Fatalf("expected both markers to be cleared, got %v / %v", stored.OpensAt, stored.ClosesAt)
	}
}

func TestManualToggleConsumesScheduleMarkers(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(-time.Minute)
	closesAt := time.Now().Add(time.Hour)
	election, err := elections.CreateElection("Manuel", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt:  &opensAt,
		ClosesAt: &closesAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	opened, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true)
	if err != nil {
		t.Fatalf("open election: %v", err)
	}
	if opened.OpensAt != nil {
		t.Fatal("a manual opening must consume the scheduled opening")
	}
	if opened.ClosesAt == nil {
		t.Fatal("a manual opening must keep the scheduled closing")
	}

	closed, err := elections.ToggleElectionOpen(election.UUID, false, owner.UUID, true)
	if err != nil {
		t.Fatalf("close election: %v", err)
	}
	if closed.OpensAt != nil || closed.ClosesAt != nil {
		t.Fatal("a manual closing must cancel both schedule markers")
	}
}

func TestManualCloseCancelsPendingOpening(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(time.Hour)
	election, err := elections.CreateElection("Annulée", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt: &opensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	if _, err := elections.ToggleElectionOpen(election.UUID, false, owner.UUID, true); err != nil {
		t.Fatalf("close election: %v", err)
	}

	if _, err := elections.ApplyScheduledTransitions(context.Background(), opensAt.Add(time.Minute)); err != nil {
		t.Fatalf("apply transitions: %v", err)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if stored.IsOpen {
		t.Fatal("a manual close must cancel the pending automated opening")
	}
}

func TestManualOpenDropsElapsedClosingDate(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	closesAt := time.Now().Add(-time.Minute)
	election, err := elections.CreateElection("Échue", "", owner.UUID, false, false, ElectionSchedule{
		ClosesAt: &closesAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	opened, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true)
	if err != nil {
		t.Fatalf("open election: %v", err)
	}
	if opened.ClosesAt != nil {
		t.Fatal("a manual opening must drop an already elapsed closing date")
	}

	if _, err := elections.ApplyScheduledTransitions(context.Background(), time.Now().Add(time.Minute)); err != nil {
		t.Fatalf("apply transitions: %v", err)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if !stored.IsOpen {
		t.Fatal("the election must stay open after the scheduler tick")
	}
}

func TestScheduledTransitionClearsStaleOpeningMarker(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	election, err := elections.CreateElection("Rétroactive", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}
	if _, err := elections.ToggleElectionOpen(election.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open election: %v", err)
	}

	// A retroactive window added to an already open election leaves both
	// markers in the past while is_open is true.
	opensAt := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	closesAt := opensAt.Add(time.Hour)
	if _, err := elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeOpensAt:  true,
		OpensAt:        &opensAt,
		ChangeClosesAt: true,
		ClosesAt:       &closesAt,
	}, owner.UUID, true); err != nil {
		t.Fatalf("update schedule: %v", err)
	}

	if _, err := elections.ApplyScheduledTransitions(context.Background(), time.Now()); err != nil {
		t.Fatalf("apply transitions: %v", err)
	}

	stored, err := elections.GetElection(election.UUID)
	if err != nil {
		t.Fatalf("get election: %v", err)
	}
	if stored.IsOpen {
		t.Fatal("an elapsed closing date must close the election")
	}
	if stored.OpensAt != nil || stored.ClosesAt != nil {
		t.Fatalf("expected both elapsed markers to be cleared, got %v / %v", stored.OpensAt, stored.ClosesAt)
	}
}

func TestManualGroupOpenDropsElapsedClosingDate(t *testing.T) {
	db := newTestDB(t)
	groups := NewElectionGroupService(db)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	closesAt := time.Now().Add(-time.Minute)
	group, err := groups.CreateGroup("Club échu", "", owner.UUID, false, false, ElectionSchedule{
		ClosesAt: &closesAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if _, err := groups.ToggleGroupOpen(group.UUID, true, owner.UUID, true); err != nil {
		t.Fatalf("open group: %v", err)
	}

	if _, err := elections.ApplyScheduledTransitions(context.Background(), time.Now().Add(time.Minute)); err != nil {
		t.Fatalf("apply transitions: %v", err)
	}

	refreshed, err := groups.GetGroup(group.UUID)
	if err != nil {
		t.Fatalf("get group: %v", err)
	}
	for _, election := range refreshed.Elections {
		if !election.IsOpen {
			t.Fatalf("expected election %s to stay open", election.Title)
		}
		if election.ClosesAt != nil {
			t.Fatalf("expected the elapsed closing date of %s to be cleared", election.Title)
		}
	}
}

func TestUpdateElectionSchedule(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	election, err := elections.CreateElection("Modifiable", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	opensAt := time.Now().Add(time.Hour).Truncate(time.Second)
	closesAt := opensAt.Add(time.Hour)
	updated, err := elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeOpensAt:  true,
		OpensAt:        &opensAt,
		ChangeClosesAt: true,
		ClosesAt:       &closesAt,
	}, owner.UUID, true)
	if err != nil {
		t.Fatalf("update schedule: %v", err)
	}
	if updated.OpensAt == nil || !updated.OpensAt.Equal(opensAt) {
		t.Fatalf("expected opening date %v, got %v", opensAt, updated.OpensAt)
	}
	if updated.ClosesAt == nil || !updated.ClosesAt.Equal(closesAt) {
		t.Fatalf("expected closing date %v, got %v", closesAt, updated.ClosesAt)
	}

	// A nil value with the change flag clears the field; the other one is
	// left untouched.
	cleared, err := elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeOpensAt: true,
	}, owner.UUID, true)
	if err != nil {
		t.Fatalf("clear opening date: %v", err)
	}
	if cleared.OpensAt != nil {
		t.Fatalf("expected the opening date to be cleared, got %v", cleared.OpensAt)
	}
	if cleared.ClosesAt == nil {
		t.Fatal("expected the closing date to be preserved")
	}
}

func TestUpdateElectionRejectsInvalidSchedule(t *testing.T) {
	db := newTestDB(t)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(time.Hour)
	election, err := elections.CreateElection("Invalide", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt: &opensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create election: %v", err)
	}

	closesAt := opensAt.Add(-time.Hour)
	_, err = elections.UpdateElection(election.UUID, UpdateElectionParams{
		ChangeClosesAt: true,
		ClosesAt:       &closesAt,
	}, owner.UUID, true)
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}

func TestScheduledGroupElectionsOpenTogether(t *testing.T) {
	db := newTestDB(t)
	groups := NewElectionGroupService(db)
	elections := NewElectionService(db)
	owner := createUser(t, db)

	opensAt := time.Now().Add(-time.Minute)
	group, err := groups.CreateGroup("Club", "", owner.UUID, false, false, ElectionSchedule{
		OpensAt: &opensAt,
	}, nil, nil)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}

	transitions, err := elections.ApplyScheduledTransitions(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("apply transitions: %v", err)
	}
	if transitions.Opened != int64(len(group.Elections)) {
		t.Fatalf("expected %d openings, got %+v", len(group.Elections), transitions)
	}

	refreshed, err := groups.GetGroup(group.UUID)
	if err != nil {
		t.Fatalf("get group: %v", err)
	}
	for _, election := range refreshed.Elections {
		if !election.IsOpen {
			t.Fatalf("expected election %s to be open", election.Title)
		}
	}
}
