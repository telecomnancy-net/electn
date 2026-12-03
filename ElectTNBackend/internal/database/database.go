package database

import (
	"fmt"

	"elect-tn-backend/internal/config"
	"elect-tn-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewConnection creates a new database connection
func NewConnection(cfg *config.Config) (*gorm.DB, error) {
	// Configure GORM logger based on application mode
	var logLevel logger.LogLevel
	if cfg.IsDevelopment() {
		logLevel = logger.Warn
	} else {
		logLevel = logger.Error
	}

	// Open database connection using PostgreSQL
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger:         logger.Default.LogMode(logLevel),
		TranslateError: true, // maps driver errors to gorm.ErrDuplicatedKey, etc.
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto-migrate all models
	if err := db.AutoMigrate(
		&models.User{},
		&models.UserGroup{},
		&models.UserGroupMember{},
		&models.ElectionGroup{},
		&models.Election{},
		&models.ElectionAudience{},
		&models.Candidacy{},
		&models.CandidacyLogo{},
		&models.UserVoteTracking{},
		&models.VoteCount{},
		&models.BlankVoteCount{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// AutoMigrate normally relaxes the column when UserUUID becomes a pointer,
	// but an existing NOT NULL constraint is fatal for manually created
	// candidates. The statement is idempotent when the column is already
	// nullable.
	if err := db.Exec("ALTER TABLE candidacies ALTER COLUMN user_uuid DROP NOT NULL").Error; err != nil {
		return nil, fmt.Errorf("failed to relax candidacies.user_uuid: %w", err)
	}

	// Existing elections that were already opened, or that already received
	// votes, must not fall back into the candidacy phase. This backfill is
	// idempotent and only ever sets the flag to true.
	if err := db.Exec(`
		UPDATE elections
		SET has_been_opened = true
		WHERE is_open = true
		   OR EXISTS (
			SELECT 1 FROM user_vote_trackings
			WHERE user_vote_trackings.election_uuid = elections.uuid
		   )
	`).Error; err != nil {
		return nil, fmt.Errorf("failed to backfill elections.has_been_opened: %w", err)
	}
	return db, nil
}

// Ping tests the database connection
func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}

// Close closes the database connection
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	return sqlDB.Close()
}
