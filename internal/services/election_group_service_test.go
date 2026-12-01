package services

import (
	"testing"

	"elect-tn-backend/internal/models"
)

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
