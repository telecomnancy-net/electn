package services

import (
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// fillCandidacyCounts loads the number of active candidacies for every given
// election in one grouped query and stores it on the non-persisted
// Election.CandidacyCount field. Soft-deleted candidacies (withdrawn ones) are
// excluded, matching the candidacy list endpoint.
func fillCandidacyCounts(db *gorm.DB, elections []*models.Election) error {
	if len(elections) == 0 {
		return nil
	}

	uuids := make([]uuid.UUID, len(elections))
	for i, election := range elections {
		uuids[i] = election.UUID
	}

	type countRow struct {
		ElectionUUID uuid.UUID `gorm:"column:election_uuid"`
		Count        int       `gorm:"column:candidacy_count"`
	}

	var rows []countRow
	if err := db.Raw(`
		SELECT election_uuid, COUNT(*) AS candidacy_count
		FROM candidacies
		WHERE deleted_at IS NULL AND election_uuid IN ?
		GROUP BY election_uuid
	`, uuids).Scan(&rows).Error; err != nil {
		return fmt.Errorf("failed to count candidacies: %w", err)
	}

	counts := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		counts[row.ElectionUUID] = row.Count
	}
	for _, election := range elections {
		election.CandidacyCount = counts[election.UUID]
	}
	return nil
}

// fillGroupCandidacyCounts is fillCandidacyCounts for groups and their preloaded
// elections.
func fillGroupCandidacyCounts(db *gorm.DB, groups []*models.ElectionGroup) error {
	elections := make([]*models.Election, 0)
	for _, group := range groups {
		for i := range group.Elections {
			elections = append(elections, &group.Elections[i])
		}
	}
	return fillCandidacyCounts(db, elections)
}
