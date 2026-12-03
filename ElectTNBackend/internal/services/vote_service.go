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

type VoteService struct {
	db *gorm.DB
}

func NewVoteService(db *gorm.DB) *VoteService {
	return &VoteService{db: db}
}

func (s *VoteService) HasVoted(electionUUID, userUUID uuid.UUID) (bool, error) {
	return s.voteTrackingExists(electionUUID, userUUID)
}

// voteTrackingExists reports whether the user already voted in the election.
// A database failure is propagated instead of being reported as "has not voted".
func (s *VoteService) voteTrackingExists(electionUUID, userUUID uuid.UUID) (bool, error) {
	var tracking models.UserVoteTracking
	err := s.db.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).
		First(&tracking).Error
	if err == nil {
		return true, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return false, fmt.Errorf("failed to check vote tracking: %w", err)
}

func (s *VoteService) Vote(electionUUID, userUUID, candidacyUUID uuid.UUID) error {
	return s.castVote(electionUUID, userUUID, &candidacyUUID)
}

// VoteBlank records a blank vote: the voter takes part in the election without
// choosing a candidate. It is a full vote and counts in the turnout.
func (s *VoteService) VoteBlank(electionUUID, userUUID uuid.UUID) error {
	return s.castVote(electionUUID, userUUID, nil)
}

func (s *VoteService) castVote(electionUUID, userUUID uuid.UUID, candidacyUUID *uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the election row while the vote is recorded: closing the election
		// waits for in-flight votes, and no vote can be accepted once it is closed.
		var election models.Election
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		if !election.IsOpen {
			return ErrElectionClosed
		}

		eligible, err := isEligible(tx, electionUUID, userUUID, models.AudienceKindVote)
		if err != nil {
			return err
		}
		if !eligible {
			return ErrNotEligibleToVote
		}

		if candidacyUUID != nil {
			// Ensure the candidacy belongs to this election.
			var candidacy models.Candidacy
			if err := tx.Where("uuid = ? AND election_uuid = ?", *candidacyUUID, electionUUID).
				First(&candidacy).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrCandidacyNotFound
				}
				return fmt.Errorf("failed to get candidacy: %w", err)
			}
		}

		// The unique index idx_election_user guarantees one vote per user; a
		// concurrent duplicate fails here instead of being silently accepted.
		tracking := &models.UserVoteTracking{
			ElectionUUID: electionUUID,
			UserUUID:     userUUID,
			IsBlank:      candidacyUUID == nil,
		}
		if err := tx.Create(tracking).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrAlreadyVoted
			}
			return fmt.Errorf("failed to create vote tracking: %w", err)
		}

		if candidacyUUID == nil {
			return incrementBlankVoteCount(tx, electionUUID)
		}

		// Atomic increment: the database computes vote_count + 1, so concurrent
		// votes cannot overwrite each other (no read-modify-write lost update).
		result := tx.Model(&models.VoteCount{}).
			Where("election_uuid = ? AND candidacy_uuid = ?", electionUUID, *candidacyUUID).
			UpdateColumn("vote_count", gorm.Expr("vote_count + 1"))
		if result.Error != nil {
			return fmt.Errorf("failed to update vote count: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			// Candidacies created before vote counts were initialised have no row yet.
			if err := tx.Create(&models.VoteCount{
				ElectionUUID:  electionUUID,
				CandidacyUUID: *candidacyUUID,
				VoteCount:     1,
			}).Error; err != nil {
				if errors.Is(err, gorm.ErrDuplicatedKey) {
					// Another transaction created the row first: increment it.
					return tx.Model(&models.VoteCount{}).
						Where("election_uuid = ? AND candidacy_uuid = ?", electionUUID, *candidacyUUID).
						UpdateColumn("vote_count", gorm.Expr("vote_count + 1")).Error
				}
				return fmt.Errorf("failed to create vote count: %w", err)
			}
		}

		return nil
	})
}

// incrementBlankVoteCount creates or increments the per-election blank counter
// in a single upsert. A create-then-retry would abort the transaction on the
// duplicate-key error, which is fatal for concurrent first votes.
func incrementBlankVoteCount(tx *gorm.DB, electionUUID uuid.UUID) error {
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "election_uuid"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"vote_count": gorm.Expr("blank_vote_counts.vote_count + 1"),
			"updated_at": time.Now(),
		}),
	}).Create(&models.BlankVoteCount{
		ElectionUUID: electionUUID,
		VoteCount:    1,
	}).Error
	if err != nil {
		return fmt.Errorf("failed to increment blank vote count: %w", err)
	}
	return nil
}

// GetBlankVoteCount returns the number of blank votes, or zero when nobody has
// voted blank yet.
func (s *VoteService) GetBlankVoteCount(electionUUID uuid.UUID) (int, error) {
	var blank models.BlankVoteCount
	if err := s.db.Where("election_uuid = ?", electionUUID).First(&blank).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to get blank vote count: %w", err)
	}
	return blank.VoteCount, nil
}

// GetVoteStatus returns the voter's tracking row, or nil when they have not
// voted yet.
func (s *VoteService) GetVoteStatus(electionUUID, userUUID uuid.UUID) (*models.UserVoteTracking, error) {
	var tracking models.UserVoteTracking
	err := s.db.Where("election_uuid = ? AND user_uuid = ?", electionUUID, userUUID).
		First(&tracking).Error
	if err == nil {
		return &tracking, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return nil, fmt.Errorf("failed to get vote status: %w", err)
}

func (s *VoteService) GetVoteCount(electionUUID, candidacyUUID uuid.UUID) (int, error) {
	var voteCount models.VoteCount
	if err := s.db.Where("election_uuid = ? AND candidacy_uuid = ?", electionUUID, candidacyUUID).First(&voteCount).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to get vote count: %w", err)
	}
	return voteCount.VoteCount, nil
}
