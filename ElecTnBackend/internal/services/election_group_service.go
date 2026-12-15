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

type ElectionGroupService struct {
	db *gorm.DB
}

func NewElectionGroupService(db *gorm.DB) *ElectionGroupService {
	return &ElectionGroupService{db: db}
}

// CreateGroup creates a club group together with one election per role.
func (s *ElectionGroupService) CreateGroup(title, description string, createdByUUID uuid.UUID, isLiveResults bool, manualCandidacies bool, schedule ElectionSchedule, voterGroupUUIDs, candidateGroupUUIDs []uuid.UUID) (*models.ElectionGroup, error) {
	// Same rule as CreateElection: the candidacy window is meaningless when
	// the organiser creates the candidates, so drop it before validating.
	if manualCandidacies {
		schedule = schedule.withoutCandidacyWindow()
	}
	if err := schedule.validate(); err != nil {
		return nil, err
	}

	group := &models.ElectionGroup{
		UUID:          uuid.New(),
		Title:         title,
		Description:   description,
		CreatedByUUID: createdByUUID,
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(group).Error; err != nil {
			return err
		}

		for _, role := range models.GroupRoles {
			groupUUID := group.UUID
			election := models.Election{
				UUID:              uuid.New(),
				Title:             fmt.Sprintf("%s — %s", title, role.Label),
				Description:       description,
				IsOpen:            false,
				OpensAt:           schedule.OpensAt,
				ClosesAt:          schedule.ClosesAt,
				CandidacyOpensAt:  schedule.CandidacyOpensAt,
				IsLiveResults:     isLiveResults,
				ManualCandidacies: manualCandidacies,
				CreatedByUUID:     createdByUUID,
				GroupUUID:         &groupUUID,
				Role:              role.Key,
			}
			if err := tx.Create(&election).Error; err != nil {
				return err
			}
			if err := replaceAudiences(tx, election.UUID, models.AudienceKindVote, voterGroupUUIDs); err != nil {
				return err
			}
			if !manualCandidacies {
				if err := replaceAudiences(tx, election.UUID, models.AudienceKindCandidacy, candidateGroupUUIDs); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create election group: %w", err)
	}

	return s.GetGroup(group.UUID)
}

func (s *ElectionGroupService) ListGroups() ([]*models.ElectionGroup, error) {
	var groups []*models.ElectionGroup
	if err := s.db.
		Preload("Elections").
		Preload("Elections.Audiences").
		Order("created_at DESC").
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("failed to list election groups: %w", err)
	}
	if err := fillGroupCandidacyCounts(s.db, groups); err != nil {
		return nil, err
	}
	return groups, nil
}

func (s *ElectionGroupService) GetGroup(groupUUID uuid.UUID) (*models.ElectionGroup, error) {
	var group models.ElectionGroup
	if err := s.db.
		Preload("Elections").
		Preload("Elections.Audiences").
		Where("uuid = ?", groupUUID).
		First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrElectionGroupNotFound
		}
		return nil, fmt.Errorf("failed to get election group: %w", err)
	}
	if err := fillGroupCandidacyCounts(s.db, []*models.ElectionGroup{&group}); err != nil {
		return nil, err
	}
	return &group, nil
}

func (s *ElectionGroupService) ToggleGroupOpen(groupUUID uuid.UUID, isOpen bool, userUUID uuid.UUID, isAdmin bool) (*models.ElectionGroup, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var group models.ElectionGroup
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionGroupNotFound
			}
			return fmt.Errorf("failed to get election group: %w", err)
		}

		// Defence in depth: the OpenAPI middleware requires admin, but direct
		// service callers must honour the same rule as election toggles.
		if !isAdmin && group.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		// Opening the club elections permanently ends their candidacy phase.
		// A manual toggle also consumes the matching schedule marker. A closing
		// date that already elapsed is dropped: the admin just took manual
		// control, so the elections must not close on the next tick.
		updates := map[string]interface{}{"is_open": isOpen, "opens_at": nil}
		if isOpen {
			updates["has_been_opened"] = true
			if err := tx.Model(&models.Election{}).
				Where("group_uuid = ? AND closes_at IS NOT NULL AND closes_at <= ?", groupUUID, time.Now()).
				UpdateColumn("closes_at", nil).Error; err != nil {
				return fmt.Errorf("failed to clear elapsed election group deadlines: %w", err)
			}
		} else {
			updates["closes_at"] = nil
		}
		if err := tx.Model(&models.Election{}).
			Where("group_uuid = ?", groupUUID).
			Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to update election group status: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetGroup(groupUUID)
}

func (s *ElectionGroupService) DeleteGroup(groupUUID uuid.UUID, userUUID uuid.UUID, isAdmin bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var group models.ElectionGroup
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionGroupNotFound
			}
			return fmt.Errorf("failed to get election group: %w", err)
		}

		if !isAdmin && group.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		var elections []models.Election
		if err := tx.Where("group_uuid = ?", groupUUID).Find(&elections).Error; err != nil {
			return fmt.Errorf("failed to list group elections: %w", err)
		}

		for i := range elections {
			// Lock each election so no vote can be recorded while it is deleted.
			var election models.Election
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("uuid = ?", elections[i].UUID).First(&election).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				}
				return fmt.Errorf("failed to lock election: %w", err)
			}

			if err := deleteElectionData(tx, election.UUID); err != nil {
				return err
			}
			if err := tx.Unscoped().Delete(&election).Error; err != nil {
				return fmt.Errorf("failed to delete election: %w", err)
			}
		}

		// A group deletion is a purge: keep no soft-deleted row behind.
		if err := tx.Unscoped().Delete(&group).Error; err != nil {
			return fmt.Errorf("failed to delete election group: %w", err)
		}

		return nil
	})
}
