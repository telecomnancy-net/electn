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

// MemberInput is a member submitted through the JSON API (manual add or a
// small bulk add). Line is only used to report CSV-style errors.
type MemberInput struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
	Line  int    `json:"line,omitempty"`
}

// UserGroupWithCounts adds the aggregate columns needed by the admin UI.
type UserGroupWithCounts struct {
	models.UserGroup
	MemberCount   int64 `json:"member_count" gorm:"column:member_count"`
	ElectionCount int64 `json:"election_count" gorm:"column:election_count"`
}

// UserGroupMemberView is a member row enriched with account information.
type UserGroupMemberView struct {
	UserUUID    uuid.UUID  `json:"user_uuid"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	AddedAt     time.Time  `json:"added_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

type UserGroupService struct {
	db *gorm.DB
}

func NewUserGroupService(db *gorm.DB) *UserGroupService {
	return &UserGroupService{db: db}
}

func (s *UserGroupService) CreateGroup(name, description string, createdBy uuid.UUID) (*UserGroupWithCounts, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, NewValidationError("group name is required")
	}

	var count int64
	if err := s.db.Model(&models.UserGroup{}).
		Where("LOWER(name) = ?", strings.ToLower(name)).
		Count(&count).Error; err != nil {
		return nil, fmt.Errorf("failed to check group name: %w", err)
	}
	if count > 0 {
		return nil, ErrUserGroupNameExists
	}

	group := &models.UserGroup{
		Name:          name,
		Description:   strings.TrimSpace(description),
		CreatedByUUID: createdBy,
	}
	if err := s.db.Create(group).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrUserGroupNameExists
		}
		return nil, fmt.Errorf("failed to create user group: %w", err)
	}

	return s.GetGroup(group.UUID)
}

// ImportGroup creates a group from a CSV, or adds the CSV members to an
// existing group when groupUUID is provided. If no row is valid and the group
// does not exist yet, no group is created and the report explains why.
func (s *UserGroupService) ImportGroup(groupUUID *uuid.UUID, name, description, csvText string, createdBy uuid.UUID) (*UserGroupWithCounts, *UserImportReport, error) {
	parsed, err := ParseMemberCSV([]byte(csvText))
	if err != nil {
		return nil, nil, err
	}

	report := &UserImportReport{
		TotalRows: parsed.TotalRows,
		Skipped:   parsed.Skipped,
	}

	// No valid row and no existing group: return the report without creating an
	// empty group the admin would have to clean up.
	if groupUUID == nil && len(parsed.Rows) == 0 {
		return nil, report, nil
	}

	var group *models.UserGroup
	if groupUUID != nil {
		var existing models.UserGroup
		if err := s.db.Where("uuid = ?", *groupUUID).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil, ErrUserGroupNotFound
			}
			return nil, nil, fmt.Errorf("failed to get user group: %w", err)
		}
		group = &existing
	} else {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, nil, NewValidationError("group name is required")
		}
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if group == nil {
			var count int64
			if err := tx.Model(&models.UserGroup{}).
				Where("LOWER(name) = ?", strings.ToLower(name)).
				Count(&count).Error; err != nil {
				return fmt.Errorf("failed to check group name: %w", err)
			}
			if count > 0 {
				return ErrUserGroupNameExists
			}

			group = &models.UserGroup{
				Name:          name,
				Description:   strings.TrimSpace(description),
				CreatedByUUID: createdBy,
			}
			if err := tx.Create(group).Error; err != nil {
				if errors.Is(err, gorm.ErrDuplicatedKey) {
					return ErrUserGroupNameExists
				}
				return fmt.Errorf("failed to create user group: %w", err)
			}
		}

		return addMembersTx(tx, group.UUID, parsed.Rows, report)
	})
	if err != nil {
		return nil, nil, err
	}

	loaded, err := s.GetGroup(group.UUID)
	if err != nil {
		return nil, nil, err
	}
	return loaded, report, nil
}

func (s *UserGroupService) ListGroups() ([]*UserGroupWithCounts, error) {
	var groups []*UserGroupWithCounts
	if err := s.groupQuery().
		Order("user_groups.name ASC").
		Scan(&groups).Error; err != nil {
		return nil, fmt.Errorf("failed to list user groups: %w", err)
	}
	return groups, nil
}

func (s *UserGroupService) GetGroup(groupUUID uuid.UUID) (*UserGroupWithCounts, error) {
	var group UserGroupWithCounts
	if err := s.groupQuery().
		Where("user_groups.uuid = ?", groupUUID).
		Scan(&group).Error; err != nil {
		return nil, fmt.Errorf("failed to get user group: %w", err)
	}
	if group.UUID == uuid.Nil {
		return nil, ErrUserGroupNotFound
	}
	return &group, nil
}

func (s *UserGroupService) UpdateGroup(groupUUID uuid.UUID, name, description *string) (*UserGroupWithCounts, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var group models.UserGroup
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserGroupNotFound
			}
			return fmt.Errorf("failed to get user group: %w", err)
		}

		updates := make(map[string]interface{})
		if name != nil {
			trimmed := strings.TrimSpace(*name)
			if trimmed == "" {
				return NewValidationError("group name is required")
			}
			if !strings.EqualFold(trimmed, group.Name) {
				var count int64
				if err := tx.Model(&models.UserGroup{}).
					Where("LOWER(name) = ? AND uuid <> ?", strings.ToLower(trimmed), groupUUID).
					Count(&count).Error; err != nil {
					return fmt.Errorf("failed to check group name: %w", err)
				}
				if count > 0 {
					return ErrUserGroupNameExists
				}
			}
			updates["name"] = trimmed
		}
		if description != nil {
			updates["description"] = strings.TrimSpace(*description)
		}

		if len(updates) > 0 {
			if err := tx.Model(&group).Updates(updates).Error; err != nil {
				return fmt.Errorf("failed to update user group: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.GetGroup(groupUUID)
}

func (s *UserGroupService) DeleteGroup(groupUUID uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var group models.UserGroup
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserGroupNotFound
			}
			return fmt.Errorf("failed to get user group: %w", err)
		}

		var usage int64
		if err := tx.Model(&models.ElectionAudience{}).
			Where("user_group_uuid = ?", groupUUID).
			Count(&usage).Error; err != nil {
			return fmt.Errorf("failed to check group usage: %w", err)
		}
		if usage > 0 {
			return ErrUserGroupInUse
		}

		// Memberships are operational data, not an archive: remove them so a
		// deleted group leaves no orphan rows behind.
		if err := tx.Where("user_group_uuid = ?", groupUUID).
			Delete(&models.UserGroupMember{}).Error; err != nil {
			return fmt.Errorf("failed to delete group members: %w", err)
		}

		if err := tx.Delete(&group).Error; err != nil {
			return fmt.Errorf("failed to delete user group: %w", err)
		}
		return nil
	})
}

func (s *UserGroupService) ListMembers(groupUUID uuid.UUID, query string, limit, offset int) ([]*UserGroupMemberView, int64, error) {
	if _, err := s.GetGroup(groupUUID); err != nil {
		return nil, 0, err
	}

	base := s.db.Table("user_group_members").
		Joins("JOIN users ON users.uuid = user_group_members.user_uuid AND users.deleted_at IS NULL").
		Where("user_group_members.user_group_uuid = ?", groupUUID)

	query = strings.TrimSpace(query)
	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		base = base.Where("LOWER(users.email) LIKE ? OR LOWER(users.name) LIKE ?", like, like)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count group members: %w", err)
	}

	var members []*UserGroupMemberView
	if err := base.
		Select(`users.uuid AS user_uuid,
			users.email AS email,
			users.name AS name,
			user_group_members.created_at AS added_at,
			users.last_login_at AS last_login_at`).
		Order("users.name ASC, users.email ASC").
		Limit(limit).
		Offset(offset).
		Scan(&members).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list group members: %w", err)
	}

	return members, total, nil
}

// AddMembers adds JSON-submitted members to an existing group, creating missing
// accounts on the way. Invalid emails are reported instead of aborting the
// whole batch.
func (s *UserGroupService) AddMembers(groupUUID uuid.UUID, inputs []MemberInput) (*UserImportReport, error) {
	report := &UserImportReport{TotalRows: len(inputs)}

	rows := make([]MemberRow, 0, len(inputs))
	seen := make(map[string]struct{})
	for _, input := range inputs {
		email, ok := normalizeAndValidateEmail(input.Email)
		if !ok {
			report.Skipped = append(report.Skipped, ImportSkip{
				Line:   input.Line,
				Email:  strings.TrimSpace(input.Email),
				Reason: "invalid_email",
			})
			continue
		}
		if _, exists := seen[email]; exists {
			report.Skipped = append(report.Skipped, ImportSkip{
				Line:   input.Line,
				Email:  email,
				Reason: "duplicate_email",
			})
			continue
		}
		seen[email] = struct{}{}
		rows = append(rows, MemberRow{Email: email, Name: strings.TrimSpace(input.Name), Line: input.Line})
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var group models.UserGroup
		if err := tx.Where("uuid = ?", groupUUID).First(&group).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserGroupNotFound
			}
			return fmt.Errorf("failed to get user group: %w", err)
		}
		return addMembersTx(tx, groupUUID, rows, report)
	})
	if err != nil {
		return nil, err
	}

	return report, nil
}

func (s *UserGroupService) RemoveMember(groupUUID, userUUID uuid.UUID) error {
	result := s.db.Where("user_group_uuid = ? AND user_uuid = ?", groupUUID, userUUID).
		Delete(&models.UserGroupMember{})
	if result.Error != nil {
		return fmt.Errorf("failed to remove group member: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (s *UserGroupService) groupQuery() *gorm.DB {
	return s.db.Model(&models.UserGroup{}).
		Select(`user_groups.*,
			(SELECT COUNT(*) FROM user_group_members m
				WHERE m.user_group_uuid = user_groups.uuid) AS member_count,
			(SELECT COUNT(DISTINCT a.election_uuid) FROM election_audiences a
				WHERE a.user_group_uuid = user_groups.uuid) AS election_count`)
}

func addMembersTx(tx *gorm.DB, groupUUID uuid.UUID, rows []MemberRow, report *UserImportReport) error {
	for _, row := range rows {
		user, created, err := findOrCreateUser(tx, row.Email, row.Name)
		if err != nil {
			return err
		}
		if created {
			report.CreatedUsers++
		} else {
			report.ExistingUsers++
		}

		member := &models.UserGroupMember{
			UserGroupUUID: groupUUID,
			UserUUID:      user.UUID,
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(member)
		if result.Error != nil {
			return fmt.Errorf("failed to add group member: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			report.AlreadyMembers++
		} else {
			report.AddedMembers++
		}
	}
	return nil
}
