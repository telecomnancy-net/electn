package services

import (
	"os"
	"strings"
	"testing"

	"elect-tn-backend/internal/database"
	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// defaultTestDSN points at a dedicated test database created for the suite.
// Override with TEST_DATABASE_URL to run against another instance.
const defaultTestDSN = "postgres://electTN:devpassword@localhost:5432/electtn_test?sslmode=disable"

// newTestDB opens the dedicated test database and resets its tables.
// Tests are skipped when the database is unreachable, and refuse to run against
// a database whose name does not contain "test" so a misconfigured
// TEST_DATABASE_URL cannot wipe development data.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = defaultTestDSN
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Skipf("test database unavailable: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get underlying sql.DB: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Skipf("test database unavailable: %v", err)
	}
	// Each test opens its own pool. Close it when the test ends so the
	// concurrency test cannot exhaust the server's connection limit.
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	var databaseName string
	if err := db.Raw("SELECT current_database()").Scan(&databaseName).Error; err != nil {
		t.Fatalf("read database name: %v", err)
	}
	if !strings.Contains(databaseName, "test") {
		t.Fatalf("refusing to run destructive tests against database %q (name must contain \"test\")", databaseName)
	}

	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate test schema: %v", err)
	}

	resetTestDB(t, db)
	return db
}

func resetTestDB(t *testing.T, db *gorm.DB) {
	t.Helper()
	const truncate = `TRUNCATE TABLE users, user_groups, user_group_members, election_groups, elections, election_audiences, candidacies, candidacy_logos, user_vote_trackings, vote_counts, blank_vote_counts, email_campaigns, email_campaign_elections, email_campaign_recipients RESTART IDENTITY CASCADE`
	if err := db.Exec(truncate).Error; err != nil {
		t.Fatalf("truncate test tables: %v", err)
	}
}

func assertRowCount(t *testing.T, db *gorm.DB, model interface{}, query string, args ...interface{}) int64 {
	t.Helper()
	var count int64
	if err := db.Model(model).Where(query, args...).Count(&count).Error; err != nil {
		t.Fatalf("count %T: %v", model, err)
	}
	return count
}

// assertRawRowCount counts rows without GORM's soft-delete filter. Deletion
// tests must use it: db.Model(...).Count would report 0 for a row that is only
// soft-deleted, hiding a data-retention bug.
func assertRawRowCount(t *testing.T, db *gorm.DB, model interface{}, query string, args ...interface{}) int64 {
	t.Helper()
	var count int64
	if err := db.Unscoped().Model(model).Where(query, args...).Count(&count).Error; err != nil {
		t.Fatalf("raw count %T: %v", model, err)
	}
	return count
}

func createUser(t *testing.T, db *gorm.DB) *models.User {
	t.Helper()
	user := &models.User{
		Email: uuid.NewString() + "@example.com",
		Name:  "Test User",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

// closeElection simulates the normal lifecycle: the election has been opened
// and is now closed, which is what makes its final results public.
func closeElection(t *testing.T, db *gorm.DB, election *models.Election) {
	t.Helper()
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).
		Updates(map[string]interface{}{"is_open": false, "has_been_opened": true}).Error; err != nil {
		t.Fatalf("close election: %v", err)
	}
}

func createElection(t *testing.T, db *gorm.DB, owner *models.User, isOpen bool) *models.Election {
	t.Helper()
	election := &models.Election{
		Title:         "Test election",
		IsOpen:        isOpen,
		CreatedByUUID: owner.UUID,
	}
	if err := db.Create(election).Error; err != nil {
		t.Fatalf("create election: %v", err)
	}
	return election
}

// createCandidacy mirrors SubmitCandidacy: it creates the candidacy and the
// matching vote count row.
func createCandidacy(t *testing.T, db *gorm.DB, election *models.Election, user *models.User) *models.Candidacy {
	t.Helper()
	candidacy := &models.Candidacy{
		ElectionUUID: election.UUID,
		UserUUID:     &user.UUID,
	}
	if err := db.Create(candidacy).Error; err != nil {
		t.Fatalf("create candidacy: %v", err)
	}
	voteCount := &models.VoteCount{
		ElectionUUID:  election.UUID,
		CandidacyUUID: candidacy.UUID,
	}
	if err := db.Create(voteCount).Error; err != nil {
		t.Fatalf("create vote count: %v", err)
	}
	return candidacy
}
