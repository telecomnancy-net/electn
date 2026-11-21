package services

import (
	"errors"
	"fmt"
	"time"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CandidacyService struct {
	db *gorm.DB
}

func NewCandidacyService(db *gorm.DB) *CandidacyService {
	return &CandidacyService{db: db}
}

func (s *CandidacyService) SubmitCandidacy(electionUUID, userUUID uuid.UUID, message string) (*models.Candidacy, error) {
	var candidacy *models.Candidacy

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the election so its status cannot change and concurrent
		// submissions from the same user cannot both pass the duplicate check.
		var election models.Election
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		if election.IsOpen {
			return ErrCandidacyClosed
		}

		// Check if user already has a candidacy for this election
		var existingCandidacy models.Candidacy
		err := tx.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).
			First(&existingCandidacy).Error
		if err == nil {
			return ErrCandidacyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check existing candidacy: %w", err)
		}

		candidacy = &models.Candidacy{
			ElectionUUID: electionUUID,
			UserUUID:     userUUID,
			Message:      message,
		}
		if err := tx.Create(candidacy).Error; err != nil {
			// The partial unique index is the last line of defence against two
			// concurrent submissions that both passed the existence check.
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrCandidacyExists
			}
			return fmt.Errorf("failed to create candidacy: %w", err)
		}

		// The vote counter row must exist before the candidacy is visible,
		// otherwise votes could not be recorded.
		voteCount := &models.VoteCount{
			ElectionUUID:  electionUUID,
			CandidacyUUID: candidacy.UUID,
			VoteCount:     0,
		}
		if err := tx.Create(voteCount).Error; err != nil {
			return fmt.Errorf("failed to initialize vote count: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return candidacy, nil
}

func (s *CandidacyService) GetCandidaciesByElection(electionUUID uuid.UUID) ([]*models.Candidacy, error) {
	var candidacies []*models.Candidacy
	if err := s.db.Where("election_uuid = ?", electionUUID).Find(&candidacies).Error; err != nil {
		return nil, fmt.Errorf("failed to get candidacies: %w", err)
	}
	return candidacies, nil
}

// CandidacyWithUser includes user information for API responses
type CandidacyWithUser struct {
	UUID         uuid.UUID `json:"uuid"`
	UserUUID     uuid.UUID `json:"user_uuid"`
	ElectionUUID uuid.UUID `json:"election_uuid"`
	UserName     string    `json:"user_name"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (s *CandidacyService) GetCandidaciesWithUserByElection(electionUUID uuid.UUID) ([]*CandidacyWithUser, error) {
	var results []*CandidacyWithUser

	// Use GORM's model scope so it automatically adds candidacies.deleted_at
	// IS NULL; a raw query silently reintroduced withdrawn candidacies.
	err := s.db.Model(&models.Candidacy{}).
		Select(`candidacies.uuid,
			candidacies.user_uuid,
			candidacies.election_uuid,
			users.name AS user_name,
			candidacies.message,
			candidacies.created_at,
			candidacies.updated_at`).
		Joins("JOIN users ON users.uuid = candidacies.user_uuid AND users.deleted_at IS NULL").
		Where("candidacies.election_uuid = ?", electionUUID).
		Order("users.name ASC").
		Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get candidacies with user info: %w", err)
	}
	return results, nil
}

func (s *CandidacyService) GetCandidacyByUUID(candidacyUUID uuid.UUID) (*models.Candidacy, error) {
	var candidacy models.Candidacy
	if err := s.db.Where("uuid = ?", candidacyUUID).First(&candidacy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCandidacyNotFound
		}
		return nil, fmt.Errorf("failed to get candidacy: %w", err)
	}
	return &candidacy, nil
}

func (s *CandidacyService) WithdrawCandidacy(candidacyUUID, userUUID uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var candidacy models.Candidacy
		if err := tx.Where("uuid = ?", candidacyUUID).First(&candidacy).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCandidacyNotFound
			}
			return fmt.Errorf("failed to get candidacy: %w", err)
		}

		if candidacy.UserUUID != userUUID {
			return ErrCandidacyNotOwned
		}

		// Lock the election so it cannot be opened between the check and the
		// deletion of the candidacy.
		var election models.Election
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", candidacy.ElectionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}
		if election.IsOpen {
			return ErrWithdrawClosed
		}

		if err := tx.Where("candidacy_uuid = ?", candidacyUUID).
			Delete(&models.VoteCount{}).Error; err != nil {
			return fmt.Errorf("failed to delete vote counts: %w", err)
		}

		// Withdrawal is a real deletion: keeping a soft-deleted row would make
		// the candidacy reappear in any query that forgets the deleted_at filter.
		if err := tx.Unscoped().Delete(&candidacy).Error; err != nil {
			return fmt.Errorf("failed to delete candidacy: %w", err)
		}

		return nil
	})
}

func (s *CandidacyService) GetUserCandidacyInElection(electionUUID, userUUID uuid.UUID) (*models.Candidacy, error) {
	var candidacy models.Candidacy
	if err := s.db.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).First(&candidacy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCandidacyNotFound
		}
		return nil, fmt.Errorf("failed to get candidacy: %w", err)
	}
	return &candidacy, nil
}
