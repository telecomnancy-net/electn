package services

import (
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// deleteElectionData physically removes every row attached to an election:
// candidacies, vote counters and vote trackings. It must run inside the
// transaction that deletes the election, otherwise a failure could leave orphan
// rows behind.
//
// Unscoped is deliberate: Candidacy and UserVoteTracking embed gorm.DeletedAt,
// so a plain Delete would only set deleted_at and keep personal data forever.
// Deleting an election is a purge, not an archive.
func deleteElectionData(tx *gorm.DB, electionUUID uuid.UUID) error {
	if err := tx.Unscoped().Where("election_uuid = ?", electionUUID).
		Delete(&models.VoteCount{}).Error; err != nil {
		return fmt.Errorf("failed to delete vote counts: %w", err)
	}

	if err := tx.Unscoped().Where("election_uuid = ?", electionUUID).
		Delete(&models.UserVoteTracking{}).Error; err != nil {
		return fmt.Errorf("failed to delete vote trackings: %w", err)
	}

	if err := tx.Unscoped().Where("election_uuid = ?", electionUUID).
		Delete(&models.Candidacy{}).Error; err != nil {
		return fmt.Errorf("failed to delete candidacies: %w", err)
	}

	return nil
}
