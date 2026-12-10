package services

import (
	"context"
	"fmt"
	"time"

	"elect-tn-backend/internal/models"

	"gorm.io/gorm"
)

// ElectionSchedule holds the optional automatic opening and closing times of
// an election, plus the optional start of its candidacy period. A nil pointer
// means "not scheduled".
type ElectionSchedule struct {
	OpensAt          *time.Time
	ClosesAt         *time.Time
	CandidacyOpensAt *time.Time
}

// withoutCandidacyWindow drops the candidacy start for elections whose
// candidates are created by the organiser. The window would have no effect, so
// it must neither be stored nor validated.
func (s ElectionSchedule) withoutCandidacyWindow() ElectionSchedule {
	s.CandidacyOpensAt = nil
	return s
}

// validate rejects a window that can never be reached. Dates in the past are
// accepted: the scheduler applies the vote dates on its next tick, which also
// covers a server that was temporarily down.
func (s ElectionSchedule) validate() error {
	if s.OpensAt != nil && s.ClosesAt != nil && !s.ClosesAt.After(*s.OpensAt) {
		return ErrInvalidSchedule
	}
	// Candidacies end when the vote opens, so the start of the candidacy
	// period must come strictly before it (and before the latest possible
	// vote opening, the scheduled closing date).
	if s.CandidacyOpensAt != nil {
		if s.OpensAt != nil && !s.OpensAt.After(*s.CandidacyOpensAt) {
			return ErrInvalidSchedule
		}
		if s.ClosesAt != nil && !s.ClosesAt.After(*s.CandidacyOpensAt) {
			return ErrInvalidSchedule
		}
	}
	return nil
}

// ScheduleTransition reports how many elections the scheduler changed.
type ScheduleTransition struct {
	Opened int64
	Closed int64
}

// ApplyScheduledTransitions opens and closes elections whose scheduled time has
// been reached. Both transitions are one-shot: the marker is cleared once it
// fires, so a manual toggle or a past deadline can never reopen an election
// unexpectedly.
//
// Opening and closing are separate statements, so an election whose whole
// window elapsed while the server was down is first marked as opened (which
// ends the candidacy phase) and then immediately closed.
func (s *ElectionService) ApplyScheduledTransitions(ctx context.Context, now time.Time) (ScheduleTransition, error) {
	var transitions ScheduleTransition

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		opened := tx.Model(&models.Election{}).
			Where("is_open = ? AND opens_at IS NOT NULL AND opens_at <= ?", false, now).
			Updates(map[string]interface{}{
				"is_open":         true,
				"has_been_opened": true,
				"opens_at":        nil,
			})
		if opened.Error != nil {
			return fmt.Errorf("failed to open scheduled elections: %w", opened.Error)
		}
		transitions.Opened = opened.RowsAffected

		closed := tx.Model(&models.Election{}).
			Where("is_open = ? AND closes_at IS NOT NULL AND closes_at <= ?", true, now).
			Updates(map[string]interface{}{
				"is_open":   false,
				"closes_at": nil,
			})
		if closed.Error != nil {
			return fmt.Errorf("failed to close scheduled elections: %w", closed.Error)
		}
		transitions.Closed = closed.RowsAffected

		// Consume every elapsed marker, whatever the state of its election is: a
		// deadline past its date must never be applied twice, including when the
		// matching transition already happened manually.
		if err := tx.Model(&models.Election{}).
			Where("opens_at IS NOT NULL AND opens_at <= ?", now).
			UpdateColumn("opens_at", nil).Error; err != nil {
			return fmt.Errorf("failed to clear consumed opening schedules: %w", err)
		}

		if err := tx.Model(&models.Election{}).
			Where("closes_at IS NOT NULL AND closes_at <= ?", now).
			UpdateColumn("closes_at", nil).Error; err != nil {
			return fmt.Errorf("failed to clear consumed closing schedules: %w", err)
		}

		return nil
	})
	if err != nil {
		return ScheduleTransition{}, err
	}

	return transitions, nil
}
