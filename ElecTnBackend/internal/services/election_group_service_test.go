package services

import (
	"testing"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
)

func TestGroupElectionsExposeCandidacyCount(t *testing.T) {
	db := newTestDB(t)
	groups := NewElectionGroupService(db)

	owner := createUser(t, db)
	candidate := createUser(t, db)

	group, err := groups.CreateGroup("Club", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if len(group.Elections) < 3 {
		t.Fatalf("expected three club elections, got %d", len(group.Elections))
	}

	createCandidacy(t, db, &group.Elections[0], owner)
	createCandidacy(t, db, &group.Elections[0], candidate)
	withdrawn := createCandidacy(t, db, &group.Elections[1], owner)
	if err := db.Delete(withdrawn).Error; err != nil {
		t.Fatalf("withdraw candidacy: %v", err)
	}

	listed, err := groups.ListGroups()
	if err != nil {
		t.Fatalf("list groups: %v", err)
	}

	counts := make(map[uuid.UUID]int)
	for _, item := range listed {
		for _, election := range item.Elections {
			counts[election.UUID] = election.CandidacyCount
		}
	}
	if counts[group.Elections[0].UUID] != 2 {
		t.Fatalf("expected 2 candidacies on the first role, got %d", counts[group.Elections[0].UUID])
	}
	if counts[group.Elections[1].UUID] != 0 {
		t.Fatalf("expected the withdrawn candidacy to be ignored, got %d", counts[group.Elections[1].UUID])
	}
	if counts[group.Elections[2].UUID] != 0 {
		t.Fatalf("expected 0 candidacies on the third role, got %d", counts[group.Elections[2].UUID])
	}

	reloaded, err := groups.GetGroup(group.UUID)
	if err != nil {
		t.Fatalf("get group: %v", err)
	}
	for _, election := range reloaded.Elections {
		if election.UUID == group.Elections[0].UUID && election.CandidacyCount != 2 {
			t.Fatalf("expected the group endpoint to expose 2 candidacies, got %d", election.CandidacyCount)
		}
	}
}

func TestDeleteGroupRemovesElectionsAndVotes(t *testing.T) {
	db := newTestDB(t)
	groups := NewElectionGroupService(db)
	votes := NewVoteService(db)

	owner := createUser(t, db)
	voter := createUser(t, db)

	group, err := groups.CreateGroup("Club", "", owner.UUID, false, false, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if len(group.Elections) == 0 {
		t.Fatal("expected the group to contain elections")
	}

	election := group.Elections[0]
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
		Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}
	candidacy := createCandidacy(t, db, &election, owner)

	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("vote: %v", err)
	}

	if err := groups.DeleteGroup(group.UUID, owner.UUID, false); err != nil {
		t.Fatalf("delete group: %v", err)
	}

	if count := assertRawRowCount(t, db, &models.ElectionGroup{}, "uuid = ?", group.UUID); count != 0 {
		t.Fatalf("expected group row to be physically deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.Election{}, "group_uuid = ?", group.UUID); count != 0 {
		t.Fatalf("expected group elections to be physically deleted, got %d", count)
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
