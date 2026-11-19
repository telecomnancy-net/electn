package services

import (
	"errors"
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ElectionGroupService struct {
	db *gorm.DB
}

func NewElectionGroupService(db *gorm.DB) *ElectionGroupService {
	return &ElectionGroupService{db: db}
}

// CreateGroup creates a club group together with one election per role.
func (s *ElectionGroupService) CreateGroup(title, description string, createdByUUID uuid.UUID, isLiveResults bool) (*models.ElectionGroup, error) {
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
				UUID:          uuid.New(),
				Title:         fmt.Sprintf("%s — %s", title, role.Label),
				Description:   description,
				IsOpen:        false,
				IsLiveResults: isLiveResults,
				CreatedByUUID: createdByUUID,
				GroupUUID:     &groupUUID,
				Role:          role.Key,
			}
			if err := tx.Create(&election).Error; err != nil {
				return err
			}
			group.Elections = append(group.Elections, election)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create election group: %w", err)
	}

	return group, nil
}

func (s *ElectionGroupService) ListGroups() ([]*models.ElectionGroup, error) {
	var groups []*models.ElectionGroup
	if err := s.db.
		Preload("Elections").
		Order("created_at DESC").
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("failed to list election groups: %w", err)
	}
	return groups, nil
}

func (s *ElectionGroupService) GetGroup(groupUUID uuid.UUID) (*models.ElectionGroup, error) {
	var group models.ElectionGroup
	if err := s.db.
		Preload("Elections").
		Where("uuid = ?", groupUUID).
		First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("election group not found")
		}
		return nil, fmt.Errorf("failed to get election group: %w", err)
	}
	return &group, nil
}

func (s *ElectionGroupService) ToggleGroupOpen(groupUUID uuid.UUID, isOpen bool) (*models.ElectionGroup, error) {
	var group models.ElectionGroup
	if err := s.db.Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("election group not found")
		}
		return nil, fmt.Errorf("failed to get election group: %w", err)
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Election{}).
			Where("group_uuid = ?", groupUUID).
			Update("is_open", isOpen).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update election group status: %w", err)
	}

	return s.GetGroup(groupUUID)
}

func (s *ElectionGroupService) DeleteGroup(groupUUID uuid.UUID) error {
	var group models.ElectionGroup
	if err := s.db.Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("election group not found")
		}
		return fmt.Errorf("failed to get election group: %w", err)
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_uuid = ?", groupUUID).Delete(&models.Election{}).Error; err != nil {
			return err
		}
		return tx.Delete(&group).Error
	})
	if err != nil {
		return fmt.Errorf("failed to delete election group: %w", err)
	}

	return nil
}
