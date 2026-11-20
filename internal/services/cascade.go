package services

import (
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// deleteElectionData removes every row attached to an election: candidacies,
// vote counters and vote trackings. It must run inside the transaction that
// deletes the election, otherwise a failure could leave orphan rows behind.
func deleteElectionData(tx *gorm.DB, electionUUID uuid.UUID) error {
	if err := tx.Where("election_uuid = ?", electionUUID).
		Delete(&models.VoteCount{}).Error; err != nil {
		return fmt.Errorf("failed to delete vote counts: %w", err)
	}

	if err := tx.Where("election_uuid = ?", electionUUID).
		Delete(&models.UserVoteTracking{}).Error; err != nil {
		return fmt.Errorf("failed to delete vote trackings: %w", err)
	}

	if err := tx.Where("election_uuid = ?", electionUUID).
		Delete(&models.Candidacy{}).Error; err != nil {
		return fmt.Errorf("failed to delete candidacies: %w", err)
	}

	return nil
}
