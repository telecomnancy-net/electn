package database

import (
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
	"gorm.io/gorm"
)

// migrations embeds the versioned SQL migrations in the binary so a deploy is a
// single artefact, with no extra files to ship alongside it.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Migrate applies every pending migration, in order, and records the applied
// versions in goose_db_version. It replaces the previous AutoMigrate call:
// schema changes are now explicit, reviewable and replayable.
func Migrate(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set migration dialect: %w", err)
	}

	if err := goose.Up(sqlDB, "migrations"); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	return nil
}
