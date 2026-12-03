package services

import (
	"errors"
	"testing"

	"elect-tn-backend/internal/models"
)

func TestImportGroupCreatesUsersAndMembers(t *testing.T) {
	db := newTestDB(t)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)

	group, report, err := groups.ImportGroup(nil, "L1", "Première année",
		"email,nom\nalice@example.com,Alice\nbob@example.com,Bob\n", owner.UUID)
	if err != nil {
		t.Fatalf("import group: %v", err)
	}
	if group == nil || group.Name != "L1" {
		t.Fatalf("unexpected group: %+v", group)
	}
	if report.CreatedUsers != 2 || report.AddedMembers != 2 {
		t.Fatalf("unexpected report: %+v", report)
	}

	members, total, err := groups.ListMembers(group.UUID, "", 100, 0)
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	if total != 2 || len(members) != 2 {
		t.Fatalf("expected 2 members, got total=%d len=%d", total, len(members))
	}

	// Importing the same file again must not duplicate accounts or memberships.
	group, report, err = groups.ImportGroup(&group.UUID, "", "",
		"email,nom\nalice@example.com,Alice\nbob@example.com,Bob\n", owner.UUID)
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if report.CreatedUsers != 0 || report.ExistingUsers != 2 || report.AddedMembers != 0 || report.AlreadyMembers != 2 {
		t.Fatalf("unexpected idempotent report: %+v", report)
	}
}

func TestImportGroupWithoutValidRowsCreatesNoGroup(t *testing.T) {
	db := newTestDB(t)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)

	group, report, err := groups.ImportGroup(nil, "Empty", "", "email\ninvalid\n", owner.UUID)
	if err != nil {
		t.Fatalf("import group: %v", err)
	}
	if group != nil {
		t.Fatalf("expected no group, got %+v", group)
	}
	if report == nil || len(report.Skipped) != 1 {
		t.Fatalf("expected a skipped row, got %+v", report)
	}
	if count := assertRawRowCount(t, db, &models.UserGroup{}, "name = ?", "Empty"); count != 0 {
		t.Fatalf("expected no group row, got %d", count)
	}
}

func TestAddMembersReportsInvalidEmails(t *testing.T) {
	db := newTestDB(t)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)

	group, err := groups.CreateGroup("L2", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}

	report, err := groups.AddMembers(group.UUID, []MemberInput{
		{Email: "not-an-email", Line: 2},
		{Email: "carol@example.com", Name: "Carol", Line: 3},
		{Email: "carol@example.com", Line: 4},
	})
	if err != nil {
		t.Fatalf("add members: %v", err)
	}
	if report.CreatedUsers != 1 || report.AddedMembers != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if len(report.Skipped) != 2 {
		t.Fatalf("expected 2 skipped rows, got %+v", report.Skipped)
	}
}

func TestDeleteGroupInUseIsRefused(t *testing.T) {
	db := newTestDB(t)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)

	group, err := groups.CreateGroup("L3", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	election := createElection(t, db, owner, false)
	if err := db.Create(&models.ElectionAudience{
		ElectionUUID:  election.UUID,
		UserGroupUUID: group.UUID,
		Kind:          models.AudienceKindVote,
	}).Error; err != nil {
		t.Fatalf("create audience: %v", err)
	}

	if err := groups.DeleteGroup(group.UUID); !errors.Is(err, ErrUserGroupInUse) {
		t.Fatalf("expected ErrUserGroupInUse, got %v", err)
	}

	if err := db.Where("election_uuid = ?", election.UUID).Delete(&models.ElectionAudience{}).Error; err != nil {
		t.Fatalf("delete audience: %v", err)
	}
	if err := groups.DeleteGroup(group.UUID); err != nil {
		t.Fatalf("delete unused group: %v", err)
	}
}

func TestRemoveMember(t *testing.T) {
	db := newTestDB(t)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)
	member := createUser(t, db)

	group, err := groups.CreateGroup("L4", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if _, err := groups.AddMembers(group.UUID, []MemberInput{{Email: member.Email}}); err != nil {
		t.Fatalf("add member: %v", err)
	}

	if err := groups.RemoveMember(group.UUID, member.UUID); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	if count := assertRawRowCount(t, db, &models.UserGroupMember{}, "user_group_uuid = ?", group.UUID); count != 0 {
		t.Fatalf("expected no membership row, got %d", count)
	}
	if err := groups.RemoveMember(group.UUID, member.UUID); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestCreateGroupRejectsDuplicateName(t *testing.T) {
	db := newTestDB(t)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)

	if _, err := groups.CreateGroup("Doublon", "", owner.UUID); err != nil {
		t.Fatalf("create group: %v", err)
	}
	if _, err := groups.CreateGroup("doublon", "", owner.UUID); !errors.Is(err, ErrUserGroupNameExists) {
		t.Fatalf("expected ErrUserGroupNameExists, got %v", err)
	}
}
