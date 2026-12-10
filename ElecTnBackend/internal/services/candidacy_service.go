package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxCandidacyNameLength = 255

type CandidacyService struct {
	db *gorm.DB
}

func NewCandidacyService(db *gorm.DB) *CandidacyService {
	return &CandidacyService{db: db}
}

// CandidacyLogoInput is an image uploaded by an organiser. ContentType is
// accepted for API compatibility but never trusted: the service detects the
// real format from the bytes.
type CandidacyLogoInput struct {
	Data        []byte
	ContentType string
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

		if election.ManualCandidacies {
			return ErrManualCandidaciesEnabled
		}

		if election.IsOpen || election.HasBeenOpened {
			return ErrCandidacyClosed
		}

		switch ElectionCandidacyPhase(&election, time.Now()) {
		case CandidacyPhaseScheduled:
			return ErrCandidacyNotOpenYet
		}

		eligible, err := isEligible(tx, electionUUID, userUUID, models.AudienceKindCandidacy)
		if err != nil {
			return err
		}
		if !eligible {
			return ErrNotEligibleCandidacy
		}

		// Check if user already has a candidacy for this election
		var existingCandidacy models.Candidacy
		err = tx.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).
			First(&existingCandidacy).Error
		if err == nil {
			return ErrCandidacyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check existing candidacy: %w", err)
		}

		candidacy = &models.Candidacy{
			ElectionUUID: electionUUID,
			UserUUID:     &userUUID,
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

// AddManualCandidacy creates an entity candidate on behalf of the organiser.
// Only an admin or the election creator may do so, and only while the election
// is closed.
func (s *CandidacyService) AddManualCandidacy(electionUUID, userUUID uuid.UUID, isAdmin bool, name, message string, logo *CandidacyLogoInput) (*models.Candidacy, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > maxCandidacyNameLength {
		return nil, ErrInvalidCandidacyName
	}

	var logoContentType string
	if logo != nil {
		contentType, err := ValidateCandidacyLogo(logo.Data)
		if err != nil {
			return nil, err
		}
		logoContentType = contentType
	}

	var candidacy *models.Candidacy

	err := s.db.Transaction(func(tx *gorm.DB) error {
		election, err := lockElectionForManagement(tx, electionUUID, userUUID, isAdmin)
		if err != nil {
			return err
		}
		if !election.ManualCandidacies {
			return ErrManualCandidaciesDisabled
		}
		if election.IsOpen || election.HasBeenOpened {
			return ErrCandidacyClosed
		}

		var count int64
		if err := tx.Model(&models.Candidacy{}).
			Where("election_uuid = ? AND LOWER(name) = LOWER(?)", electionUUID, name).
			Count(&count).Error; err != nil {
			return fmt.Errorf("failed to check candidacy name: %w", err)
		}
		if count > 0 {
			return ErrCandidacyNameExists
		}

		candidacy = &models.Candidacy{
			ElectionUUID: electionUUID,
			Name:         name,
			Message:      message,
		}
		if err := tx.Create(candidacy).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrCandidacyNameExists
			}
			return fmt.Errorf("failed to create manual candidacy: %w", err)
		}

		voteCount := &models.VoteCount{
			ElectionUUID:  electionUUID,
			CandidacyUUID: candidacy.UUID,
			VoteCount:     0,
		}
		if err := tx.Create(voteCount).Error; err != nil {
			return fmt.Errorf("failed to initialize vote count: %w", err)
		}

		if logo != nil {
			if err := tx.Create(&models.CandidacyLogo{
				CandidacyUUID: candidacy.UUID,
				Data:          logo.Data,
				ContentType:   logoContentType,
			}).Error; err != nil {
				return fmt.Errorf("failed to store candidacy logo: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return candidacy, nil
}

// RemoveManualCandidacy deletes an entity candidate and its votes. The
// election must still be closed: removing a candidate during the vote would
// invalidate ballots that are already cast.
func (s *CandidacyService) RemoveManualCandidacy(electionUUID, candidacyUUID, userUUID uuid.UUID, isAdmin bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		election, err := lockElectionForManagement(tx, electionUUID, userUUID, isAdmin)
		if err != nil {
			return err
		}
		if !election.ManualCandidacies {
			return ErrManualCandidaciesDisabled
		}
		if election.IsOpen || election.HasBeenOpened {
			return ErrWithdrawClosed
		}

		candidacy, err := loadManualCandidacy(tx, electionUUID, candidacyUUID)
		if err != nil {
			return err
		}

		if err := tx.Where("candidacy_uuid = ?", candidacy.UUID).
			Delete(&models.CandidacyLogo{}).Error; err != nil {
			return fmt.Errorf("failed to delete candidacy logo: %w", err)
		}
		if err := tx.Where("candidacy_uuid = ?", candidacy.UUID).
			Delete(&models.VoteCount{}).Error; err != nil {
			return fmt.Errorf("failed to delete vote counts: %w", err)
		}
		if err := tx.Unscoped().Delete(candidacy).Error; err != nil {
			return fmt.Errorf("failed to delete candidacy: %w", err)
		}
		return nil
	})
}

// SetCandidacyLogo replaces the logo of a manually created candidate.
func (s *CandidacyService) SetCandidacyLogo(electionUUID, candidacyUUID, userUUID uuid.UUID, isAdmin bool, input CandidacyLogoInput) error {
	contentType, err := ValidateCandidacyLogo(input.Data)
	if err != nil {
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		election, err := lockElectionForManagement(tx, electionUUID, userUUID, isAdmin)
		if err != nil {
			return err
		}
		if !election.ManualCandidacies {
			return ErrManualCandidaciesDisabled
		}
		if election.IsOpen || election.HasBeenOpened {
			return ErrWithdrawClosed
		}

		candidacy, err := loadManualCandidacy(tx, electionUUID, candidacyUUID)
		if err != nil {
			return err
		}

		if err := tx.Where("candidacy_uuid = ?", candidacy.UUID).
			Delete(&models.CandidacyLogo{}).Error; err != nil {
			return fmt.Errorf("failed to replace candidacy logo: %w", err)
		}
		if err := tx.Create(&models.CandidacyLogo{
			CandidacyUUID: candidacy.UUID,
			Data:          input.Data,
			ContentType:   contentType,
		}).Error; err != nil {
			return fmt.Errorf("failed to store candidacy logo: %w", err)
		}
		return nil
	})
}

// DeleteCandidacyLogo removes the logo of a manually created candidate.
func (s *CandidacyService) DeleteCandidacyLogo(electionUUID, candidacyUUID, userUUID uuid.UUID, isAdmin bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		election, err := lockElectionForManagement(tx, electionUUID, userUUID, isAdmin)
		if err != nil {
			return err
		}
		if !election.ManualCandidacies {
			return ErrManualCandidaciesDisabled
		}
		if election.IsOpen || election.HasBeenOpened {
			return ErrWithdrawClosed
		}

		candidacy, err := loadManualCandidacy(tx, electionUUID, candidacyUUID)
		if err != nil {
			return err
		}

		result := tx.Where("candidacy_uuid = ?", candidacy.UUID).Delete(&models.CandidacyLogo{})
		if result.Error != nil {
			return fmt.Errorf("failed to delete candidacy logo: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrCandidacyLogoNotFound
		}
		return nil
	})
}

// GetCandidacyLogo returns the stored image for a candidate. The endpoint is
// public: the logo is already shown on the public election page.
func (s *CandidacyService) GetCandidacyLogo(candidacyUUID uuid.UUID) (*models.CandidacyLogo, error) {
	var candidacy models.Candidacy
	if err := s.db.Where("uuid = ?", candidacyUUID).First(&candidacy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCandidacyNotFound
		}
		return nil, fmt.Errorf("failed to get candidacy: %w", err)
	}

	var logo models.CandidacyLogo
	if err := s.db.Where("candidacy_uuid = ?", candidacyUUID).First(&logo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCandidacyLogoNotFound
		}
		return nil, fmt.Errorf("failed to get candidacy logo: %w", err)
	}
	return &logo, nil
}

func lockElectionForManagement(tx *gorm.DB, electionUUID, userUUID uuid.UUID, isAdmin bool) (*models.Election, error) {
	var election models.Election
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrElectionNotFound
		}
		return nil, fmt.Errorf("failed to get election: %w", err)
	}
	if !isAdmin && election.CreatedByUUID != userUUID {
		return nil, ErrForbidden
	}
	return &election, nil
}

func loadManualCandidacy(tx *gorm.DB, electionUUID, candidacyUUID uuid.UUID) (*models.Candidacy, error) {
	var candidacy models.Candidacy
	if err := tx.Where("uuid = ? AND election_uuid = ?", candidacyUUID, electionUUID).
		First(&candidacy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCandidacyNotFound
		}
		return nil, fmt.Errorf("failed to get candidacy: %w", err)
	}
	if candidacy.UserUUID != nil {
		return nil, ErrCandidacyNotManual
	}
	return &candidacy, nil
}

func (s *CandidacyService) GetCandidaciesByElection(electionUUID uuid.UUID) ([]*models.Candidacy, error) {
	var candidacies []*models.Candidacy
	if err := s.db.Where("election_uuid = ?", electionUUID).Find(&candidacies).Error; err != nil {
		return nil, fmt.Errorf("failed to get candidacies: %w", err)
	}
	return candidacies, nil
}

// CandidacyWithUser includes user information for API responses. UserUUID is
// nil and UserName empty for an entity created manually by the organiser.
type CandidacyWithUser struct {
	UUID          uuid.UUID  `json:"uuid"`
	UserUUID      *uuid.UUID `json:"user_uuid"`
	ElectionUUID  uuid.UUID  `json:"election_uuid"`
	UserName      string     `json:"user_name"`
	Name          string     `json:"name"`
	Message       string     `json:"message"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	HasLogo       bool       `json:"has_logo"`
	LogoUpdatedAt *time.Time `json:"logo_updated_at"`
}

const candidacyWithUserSelect = `candidacies.uuid,
	candidacies.user_uuid,
	candidacies.election_uuid,
	COALESCE(users.name, '') AS user_name,
	candidacies.name,
	candidacies.message,
	candidacies.created_at,
	candidacies.updated_at,
	(candidacy_logos.candidacy_uuid IS NOT NULL) AS has_logo,
	candidacy_logos.updated_at AS logo_updated_at`

// candidacyWithUserQuery builds the joined candidacy view shared by the list,
// ballot and single-candidacy endpoints. GORM's model scope keeps the
// candidacies.deleted_at filter; the users LEFT JOIN keeps manually created
// candidates, which have no user row.
func candidacyWithUserQuery(db *gorm.DB) *gorm.DB {
	return db.Model(&models.Candidacy{}).
		Select(candidacyWithUserSelect).
		Joins("LEFT JOIN users ON users.uuid = candidacies.user_uuid AND users.deleted_at IS NULL").
		Joins("LEFT JOIN candidacy_logos ON candidacy_logos.candidacy_uuid = candidacies.uuid")
}

func (s *CandidacyService) GetCandidaciesWithUserByElection(electionUUID uuid.UUID) ([]*CandidacyWithUser, error) {
	var results []*CandidacyWithUser
	err := candidacyWithUserQuery(s.db).
		Where("candidacies.election_uuid = ?", electionUUID).
		Order("COALESCE(users.name, candidacies.name) ASC").
		Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get candidacies with user info: %w", err)
	}
	return results, nil
}

// GetCandidacyWithUser returns a single candidacy with the same joined view,
// so mutation responses carry the display name and logo metadata.
func (s *CandidacyService) GetCandidacyWithUser(candidacyUUID uuid.UUID) (*CandidacyWithUser, error) {
	var results []*CandidacyWithUser
	err := candidacyWithUserQuery(s.db).
		Where("candidacies.uuid = ?", candidacyUUID).
		Limit(1).
		Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get candidacy with user info: %w", err)
	}
	if len(results) == 0 {
		return nil, ErrCandidacyNotFound
	}
	return results[0], nil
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

		if candidacy.UserUUID == nil || *candidacy.UserUUID != userUUID {
			return ErrCandidacyNotOwned
		}

		return withdrawCandidacyTx(tx, &candidacy)
	})
}

// withdrawCandidacyTx locks the election and removes the candidacy together with
// its dependent rows. The caller must run it inside a transaction.
func withdrawCandidacyTx(tx *gorm.DB, candidacy *models.Candidacy) error {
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
	if election.IsOpen || election.HasBeenOpened {
		return ErrWithdrawClosed
	}

	if err := tx.Where("candidacy_uuid = ?", candidacy.UUID).
		Delete(&models.CandidacyLogo{}).Error; err != nil {
		return fmt.Errorf("failed to delete candidacy logo: %w", err)
	}

	if err := tx.Where("candidacy_uuid = ?", candidacy.UUID).
		Delete(&models.VoteCount{}).Error; err != nil {
		return fmt.Errorf("failed to delete vote counts: %w", err)
	}

	// Withdrawal is a real deletion: keeping a soft-deleted row would make
	// the candidacy reappear in any query that forgets the deleted_at filter.
	if err := tx.Unscoped().Delete(candidacy).Error; err != nil {
		return fmt.Errorf("failed to delete candidacy: %w", err)
	}

	return nil
}

// UpdateUserCandidacyMessage replaces the profession de foi of the current
// user's candidacy. Like withdrawal, it is only possible while the election is
// still in its candidacy phase.
func (s *CandidacyService) UpdateUserCandidacyMessage(electionUUID, userUUID uuid.UUID, message string) (*models.Candidacy, error) {
	message = strings.TrimSpace(message)

	var updated *models.Candidacy
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the election first so it cannot open between the phase check and
		// the update.
		var election models.Election
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}
		if election.IsOpen || election.HasBeenOpened {
			return ErrCandidacyClosed
		}

		var candidacy models.Candidacy
		if err := tx.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).
			First(&candidacy).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCandidacyNotFound
			}
			return fmt.Errorf("failed to get candidacy: %w", err)
		}

		if err := tx.Model(&candidacy).Update("message", message).Error; err != nil {
			return fmt.Errorf("failed to update candidacy: %w", err)
		}
		updated = &candidacy

		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// WithdrawUserCandidacy removes the current user's candidacy in an election.
// It is idempotent: a second request (double click, concurrent tab) finds no
// candidacy and still succeeds, because the desired end state is reached.
func (s *CandidacyService) WithdrawUserCandidacy(electionUUID, userUUID uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var candidacy models.Candidacy
		if err := tx.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).
			First(&candidacy).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return fmt.Errorf("failed to get candidacy: %w", err)
		}

		return withdrawCandidacyTx(tx, &candidacy)
	})
}
