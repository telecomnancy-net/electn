package services

import (
	"errors"
	"testing"

	"elect-tn-backend/internal/models"
)

func TestPreRegisterUserThenClaimOnLogin(t *testing.T) {
	db := newTestDB(t)
	users := NewUserService(db)
	groups := NewUserGroupService(db)
	owner := createUser(t, db)

	precreated, created, err := users.PreRegisterUser("  Alice@Example.COM ", "", false)
	if err != nil {
		t.Fatalf("pre-register: %v", err)
	}
	if !created {
		t.Fatal("expected the account to be created")
	}
	if precreated.Email != "alice@example.com" {
		t.Fatalf("expected a normalised email, got %q", precreated.Email)
	}
	if precreated.Name != "alice" {
		t.Fatalf("expected a default name, got %q", precreated.Name)
	}
	if precreated.LastLoginAt != nil {
		t.Fatal("a pre-created account must not look active before its first login")
	}

	group, err := groups.CreateGroup("L1", "", owner.UUID)
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if _, err := groups.AddMembers(group.UUID, []MemberInput{{Email: precreated.Email}}); err != nil {
		t.Fatalf("add member: %v", err)
	}

	claimed, err := users.CreateOrUpdateUser("ALICE@example.com", "Alice Martin")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if claimed.UUID != precreated.UUID {
		t.Fatalf("expected the same UUID, got %s then %s", precreated.UUID, claimed.UUID)
	}
	if claimed.Name != "Alice Martin" {
		t.Fatalf("expected the Google name to be stored, got %q", claimed.Name)
	}
	if claimed.LastLoginAt == nil {
		t.Fatal("expected last_login_at to be set on login")
	}
	if count := assertRawRowCount(t, db, &models.UserGroupMember{}, "user_uuid = ?", claimed.UUID); count != 1 {
		t.Fatalf("expected the membership to survive, got %d rows", count)
	}

	// Registering the same address again must not create a duplicate account.
	if _, created, err := users.PreRegisterUser("alice@example.com", "", false); err != nil || created {
		t.Fatalf("expected existing account, created=%v err=%v", created, err)
	}
}

func TestPreRegisterUserPreservesAdminRole(t *testing.T) {
	db := newTestDB(t)
	users := NewUserService(db)

	admin, created, err := users.PreRegisterUser("admin@example.com", "Admin", true)
	if err != nil || !created {
		t.Fatalf("pre-register admin: created=%v err=%v", created, err)
	}

	existing, created, err := users.PreRegisterUser("admin@example.com", "Autre nom", false)
	if err != nil {
		t.Fatalf("pre-register again: %v", err)
	}
	if created {
		t.Fatal("expected the account to already exist")
	}
	if existing.UUID != admin.UUID || !existing.IsAdmin {
		t.Fatalf("expected the admin role to be preserved, got %+v", existing)
	}
}

func TestPreRegisterUserRejectsInvalidEmail(t *testing.T) {
	db := newTestDB(t)
	users := NewUserService(db)

	if _, _, err := users.PreRegisterUser("not-an-email", "", false); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestImportUsersCSV(t *testing.T) {
	db := newTestDB(t)
	users := NewUserService(db)

	report, err := users.ImportUsersCSV("email,nom\nalice@example.com,Alice\ninvalid,Bob\n")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if report.CreatedUsers != 1 || len(report.Skipped) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}

	loaded, err := users.GetUserByEmail("ALICE@EXAMPLE.COM")
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if loaded.Name != "Alice" {
		t.Fatalf("unexpected name: %q", loaded.Name)
	}
}
