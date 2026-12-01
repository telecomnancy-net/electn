package services

import (
	"fmt"
	"time"

	"elect-tn-backend/internal/models"

	"gorm.io/gorm"
)

// ElectionSchedule holds the optional automatic opening and closing times of
// an election. A nil pointer means "not scheduled".
type ElectionSchedule struct {
	OpensAt  *time.Time
	ClosesAt *time.Time
}

// validate rejects a window that can never be reached. Dates in the past are
// accepted: the scheduler applies them on its next tick, which also covers a
// server that was temporarily down.
func (s ElectionSchedule) validate() error {
	if s.OpensAt != nil && s.ClosesAt != nil && !s.ClosesAt.After(*s.OpensAt) {
		return ErrInvalidSchedule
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
func (s *ElectionService) ApplyScheduledTransitions(now time.Time) (ScheduleTransition, error) {
	var transitions ScheduleTransition

	err := s.db.Transaction(func(tx *gorm.DB) error {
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

		// An election opened manually before its scheduled opening keeps a
		// stale marker; drop it so the admin does not see a misleading date.
		if err := tx.Model(&models.Election{}).
			Where("is_open = ? AND opens_at IS NOT NULL AND opens_at <= ?", true, now).
			UpdateColumn("opens_at", nil).Error; err != nil {
			return fmt.Errorf("failed to clear consumed opening schedules: %w", err)
		}

		// Same for a closing marker whose election was closed manually.
		if err := tx.Model(&models.Election{}).
			Where("is_open = ? AND closes_at IS NOT NULL AND closes_at <= ?", false, now).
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
