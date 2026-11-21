package services

import (
	"errors"
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(email, name string, isAdmin bool) (*models.User, error) {
	user := &models.User{
		Email:   email,
		Name:    name,
		IsAdmin: isAdmin,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *UserService) GetUserByUUID(userUUID uuid.UUID) (*models.User, error) {
	var user models.User
	if err := s.db.Where("uuid = ?", userUUID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (s *UserService) CreateOrUpdateUser(email, name string) (*models.User, error) {
	// A single upsert removes the race where two concurrent OAuth callbacks
	// both miss the SELECT and try to insert the same email.
	user := &models.User{
		Email: email,
		Name:  name,
	}
	err := s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "updated_at"}),
	}).Create(user).Error
	if err != nil {
		return nil, fmt.Errorf("failed to upsert user: %w", err)
	}

	// Reload so callers get the persisted role and timestamps, not the values
	// from the attempted insert (an existing admin must stay admin).
	if err := s.db.Where("email = ?", email).First(user).Error; err != nil {
		return nil, fmt.Errorf("failed to reload user: %w", err)
	}

	return user, nil
}

func (s *UserService) MakeUserAdmin(userUUID uuid.UUID) error {
	return s.db.Model(&models.User{}).Where("uuid = ?", userUUID).Update("is_admin", true).Error
}
