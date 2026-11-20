package services

import (
	"errors"
	"fmt"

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

func generateUserHash(userUUID, electionUUID uuid.UUID) string {
	// Hash function no longer needed - using direct UUID tracking
	return ""
}

func (s *VoteService) CanVote(electionUUID, userUUID uuid.UUID) error {
	var election models.Election
	if err := s.db.Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrElectionNotFound
		}
		return fmt.Errorf("failed to get election: %w", err)
	}

	if !election.IsOpen {
		return ErrElectionClosed
	}

	hasVoted, err := s.voteTrackingExists(electionUUID, userUUID)
	if err != nil {
		return err
	}
	if hasVoted {
		return ErrAlreadyVoted
	}

	return nil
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

		// Ensure the candidacy belongs to this election.
		var candidacy models.Candidacy
		if err := tx.Where("uuid = ? AND election_uuid = ?", candidacyUUID, electionUUID).
			First(&candidacy).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCandidacyNotFound
			}
			return fmt.Errorf("failed to get candidacy: %w", err)
		}

		// The unique index idx_election_user guarantees one vote per user; a
		// concurrent duplicate fails here instead of being silently accepted.
		tracking := &models.UserVoteTracking{
			ElectionUUID: electionUUID,
			UserUUID:     userUUID,
		}
		if err := tx.Create(tracking).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrAlreadyVoted
			}
			return fmt.Errorf("failed to create vote tracking: %w", err)
		}

		// Atomic increment: the database computes vote_count + 1, so concurrent
		// votes cannot overwrite each other (no read-modify-write lost update).
		result := tx.Model(&models.VoteCount{}).
			Where("election_uuid = ? AND candidacy_uuid = ?", electionUUID, candidacyUUID).
			UpdateColumn("vote_count", gorm.Expr("vote_count + 1"))
		if result.Error != nil {
			return fmt.Errorf("failed to update vote count: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			// Candidacies created before vote counts were initialised have no row yet.
			if err := tx.Create(&models.VoteCount{
				ElectionUUID:  electionUUID,
				CandidacyUUID: candidacyUUID,
				VoteCount:     1,
			}).Error; err != nil {
				if errors.Is(err, gorm.ErrDuplicatedKey) {
					// Another transaction created the row first: increment it.
					return tx.Model(&models.VoteCount{}).
						Where("election_uuid = ? AND candidacy_uuid = ?", electionUUID, candidacyUUID).
						UpdateColumn("vote_count", gorm.Expr("vote_count + 1")).Error
				}
				return fmt.Errorf("failed to create vote count: %w", err)
			}
		}

		return nil
	})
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

func (s *VoteService) GetAllVoteCounts(electionUUID uuid.UUID) ([]*models.VoteCount, error) {
	var voteCounts []*models.VoteCount
	if err := s.db.Where("election_uuid = ?", electionUUID).Find(&voteCounts).Error; err != nil {
		return nil, fmt.Errorf("failed to get vote counts: %w", err)
	}
	return voteCounts, nil
}
