package services

import (
	"errors"
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ElectionService struct {
	db *gorm.DB
}

func NewElectionService(db *gorm.DB) *ElectionService {
	return &ElectionService{db: db}
}

func (s *ElectionService) CreateElection(title, description string, createdByUUID uuid.UUID, isLiveResults bool) (*models.Election, error) {
	election := &models.Election{
		UUID:          uuid.New(),
		Title:         title,
		Description:   description,
		IsOpen:        false,
		IsLiveResults: isLiveResults,
		CreatedByUUID: createdByUUID,
	}

	if err := s.db.Create(election).Error; err != nil {
		return nil, fmt.Errorf("failed to create election: %w", err)
	}

	return election, nil
}

func (s *ElectionService) GetElection(electionUUID uuid.UUID) (*models.Election, error) {
	var election models.Election
	if err := s.db.Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrElectionNotFound
		}
		return nil, fmt.Errorf("failed to get election: %w", err)
	}
	return &election, nil
}

func (s *ElectionService) ListElections() ([]*models.Election, error) {
	var elections []*models.Election
	if err := s.db.Find(&elections).Error; err != nil {
		return nil, fmt.Errorf("failed to list elections: %w", err)
	}
	return elections, nil
}

func (s *ElectionService) UpdateElection(electionUUID uuid.UUID, title, description *string, isLiveResults *bool, userUUID uuid.UUID, isAdmin bool) (*models.Election, error) {
	var election models.Election

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		if !isAdmin && election.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		updates := make(map[string]interface{})
		if title != nil {
			updates["title"] = *title
		}
		if description != nil {
			updates["description"] = *description
		}
		if isLiveResults != nil {
			updates["is_live_results"] = *isLiveResults
		}

		if len(updates) > 0 {
			if err := tx.Model(&election).Updates(updates).Error; err != nil {
				return fmt.Errorf("failed to update election: %w", err)
			}
		}

		// Reload once, inside the transaction, so the returned row matches what
		// was stored without a second racing query.
		if err := tx.Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			return fmt.Errorf("failed to refresh election: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &election, nil
}

func (s *ElectionService) DeleteElection(electionUUID uuid.UUID, userUUID uuid.UUID, isAdmin bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the election so no vote can be recorded while it is deleted.
		var election models.Election
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		if !isAdmin && election.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		if err := deleteElectionData(tx, electionUUID); err != nil {
			return err
		}

		if err := tx.Unscoped().Delete(&election).Error; err != nil {
			return fmt.Errorf("failed to delete election: %w", err)
		}

		return nil
	})
}

func (s *ElectionService) ToggleElectionOpen(electionUUID uuid.UUID, isOpen bool, userUUID uuid.UUID, isAdmin bool) (*models.Election, error) {
	var election models.Election

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the row so two concurrent toggles cannot interleave, and so the
		// returned object reflects the state that was actually stored.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		// Defence in depth: the OpenAPI middleware already requires admin, but
		// the service keeps the creator check for direct callers.
		if !isAdmin && election.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		if err := tx.Model(&election).Update("is_open", isOpen).Error; err != nil {
			return fmt.Errorf("failed to update election status: %w", err)
		}
		election.IsOpen = isOpen
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &election, nil
}

func (s *ElectionService) GetElectionResults(electionUUID uuid.UUID) (*models.ElectionResults, error) {
	var election models.Election
	if err := s.db.Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrElectionNotFound
		}
		return nil, fmt.Errorf("failed to get election: %w", err)
	}

	type voteResult struct {
		CandidacyUUID uuid.UUID `gorm:"column:candidacy_uuid"`
		CandidateName string    `gorm:"column:candidate_name"`
		VoteCount     int       `gorm:"column:vote_count"`
	}

	var rows []voteResult

	// The deleted_at filters are explicit because this is a raw query: without
	// them a withdrawn candidacy (soft-deleted) would still receive a result
	// line with zero votes.
	err := s.db.Raw(`
		SELECT
			c.uuid AS candidacy_uuid,
			u.name AS candidate_name,
			COALESCE(vc.vote_count, 0) AS vote_count
		FROM candidacies c
		JOIN users u ON c.user_uuid = u.uuid AND u.deleted_at IS NULL
		LEFT JOIN vote_counts vc ON c.uuid = vc.candidacy_uuid
		WHERE c.election_uuid = ? AND c.deleted_at IS NULL
		ORDER BY vote_count DESC, candidate_name ASC
	`, electionUUID).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get election results: %w", err)
	}

	totalVotes := 0
	for _, row := range rows {
		totalVotes += row.VoteCount
	}

	results := make([]models.ElectionResultRow, len(rows))
	for i, row := range rows {
		percentage := 0.0
		if totalVotes > 0 {
			percentage = float64(row.VoteCount) / float64(totalVotes) * 100
		}
		results[i] = models.ElectionResultRow{
			CandidacyUUID: row.CandidacyUUID,
			CandidateName: row.CandidateName,
			VoteCount:     row.VoteCount,
			Percentage:    percentage,
		}
	}

	return &models.ElectionResults{
		ElectionUUID:  electionUUID,
		ElectionTitle: election.Title,
		TotalVotes:    totalVotes,
		Results:       results,
	}, nil
}
