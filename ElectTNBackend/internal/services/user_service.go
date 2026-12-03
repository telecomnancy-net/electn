package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserImportReport summarises a CSV or bulk import. It is shared by user
// pre-registration and user-group imports.
type UserImportReport struct {
	TotalRows      int          `json:"total_rows"`
	CreatedUsers   int          `json:"created_users"`
	ExistingUsers  int          `json:"existing_users"`
	AddedMembers   int          `json:"added_members"`
	AlreadyMembers int          `json:"already_members"`
	Skipped        []ImportSkip `json:"skipped"`
}

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(email, name string, isAdmin bool) (*models.User, error) {
	normalized, ok := normalizeAndValidateEmail(email)
	if !ok {
		return nil, ErrInvalidEmail
	}
	if strings.TrimSpace(name) == "" {
		name = DefaultName(normalized)
	}

	user := &models.User{
		Email:   normalized,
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
	if err := s.db.Where("LOWER(email) = ?", NormalizeEmail(email)).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// PreRegisterUser creates an account from an email address without requiring a
// first OAuth login. If the account already exists it is returned unchanged,
// including its admin role: pre-registration must never silently promote or
// demote someone.
func (s *UserService) PreRegisterUser(email, name string, isAdmin bool) (*models.User, bool, error) {
	normalized, ok := normalizeAndValidateEmail(email)
	if !ok {
		return nil, false, ErrInvalidEmail
	}

	var user models.User
	err := s.db.Where("LOWER(email) = ?", normalized).First(&user).Error
	if err == nil {
		if user.Name == "" && strings.TrimSpace(name) != "" {
			if err := s.db.Model(&user).Update("name", strings.TrimSpace(name)).Error; err != nil {
				return nil, false, fmt.Errorf("failed to update user name: %w", err)
			}
			user.Name = strings.TrimSpace(name)
		}
		return &user, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, fmt.Errorf("failed to get user: %w", err)
	}

	if strings.TrimSpace(name) == "" {
		name = DefaultName(normalized)
	}
	user = models.User{
		Email:   normalized,
		Name:    strings.TrimSpace(name),
		IsAdmin: isAdmin,
	}
	if err := s.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			// A concurrent import created the same account first.
			if reloadErr := s.db.Where("LOWER(email) = ?", normalized).First(&user).Error; reloadErr == nil {
				return &user, false, nil
			}
		}
		return nil, false, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, true, nil
}

// ImportUsersCSV parses a CSV and pre-creates every valid account.
func (s *UserService) ImportUsersCSV(csvText string) (*UserImportReport, error) {
	parsed, err := ParseMemberCSV([]byte(csvText))
	if err != nil {
		return nil, err
	}

	report := &UserImportReport{
		TotalRows: parsed.TotalRows,
		Skipped:   parsed.Skipped,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		for _, row := range parsed.Rows {
			_, created, err := findOrCreateUser(tx, row.Email, row.Name)
			if err != nil {
				return err
			}
			if created {
				report.CreatedUsers++
			} else {
				report.ExistingUsers++
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return report, nil
}

// ListUsers returns a page of accounts matching an optional email/name search.
func (s *UserService) ListUsers(query string, limit, offset int) ([]*models.User, int64, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		query = strings.TrimSpace(query)
		if query == "" {
			return db
		}
		like := "%" + strings.ToLower(query) + "%"
		return db.Where("LOWER(email) LIKE ? OR LOWER(name) LIKE ?", like, like)
	}

	var total int64
	if err := s.db.Model(&models.User{}).Scopes(scope).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	var users []*models.User
	if err := s.db.Model(&models.User{}).Scopes(scope).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	return users, total, nil
}

// CreateOrUpdateUser is called on every OAuth login. It matches an existing
// account by email (case-insensitively), which is how a pre-registered account
// keeps its UUID, group memberships and admin role when it is claimed.
func (s *UserService) CreateOrUpdateUser(email, name string) (*models.User, error) {
	normalized := NormalizeEmail(email)
	now := time.Now()

	var user models.User
	err := s.db.Where("LOWER(email) = ?", normalized).First(&user).Error
	if err == nil {
		updates := map[string]interface{}{"last_login_at": now}
		if strings.TrimSpace(name) != "" {
			updates["name"] = strings.TrimSpace(name)
		}
		if err := s.db.Model(&user).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
		user.LastLoginAt = &now
		if strings.TrimSpace(name) != "" {
			user.Name = strings.TrimSpace(name)
		}
		return &user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if strings.TrimSpace(name) == "" {
		name = DefaultName(normalized)
	}
	user = models.User{
		Email:       normalized,
		Name:        strings.TrimSpace(name),
		LastLoginAt: &now,
	}
	if err := s.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			// Two concurrent callbacks for the same account: reuse the winner.
			if reloadErr := s.db.Where("LOWER(email) = ?", normalized).First(&user).Error; reloadErr == nil {
				return &user, nil
			}
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

func (s *UserService) MakeUserAdmin(userUUID uuid.UUID) error {
	return s.db.Model(&models.User{}).Where("uuid = ?", userUUID).Update("is_admin", true).Error
}

// findOrCreateUser is shared by group imports and account pre-registration.
// The email is expected to be validated and normalised by the caller.
func findOrCreateUser(tx *gorm.DB, email, name string) (*models.User, bool, error) {
	normalized := NormalizeEmail(email)
	name = strings.TrimSpace(name)

	var user models.User
	err := tx.Where("LOWER(email) = ?", normalized).First(&user).Error
	if err == nil {
		if user.Name == "" && name != "" {
			if err := tx.Model(&user).Update("name", name).Error; err != nil {
				return nil, false, fmt.Errorf("failed to update user name: %w", err)
			}
			user.Name = name
		}
		return &user, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, fmt.Errorf("failed to get user: %w", err)
	}

	if name == "" {
		name = DefaultName(normalized)
	}
	user = models.User{Email: normalized, Name: name}
	if err := tx.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			if reloadErr := tx.Where("LOWER(email) = ?", normalized).First(&user).Error; reloadErr == nil {
				return &user, false, nil
			}
		}
		return nil, false, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, true, nil
}
