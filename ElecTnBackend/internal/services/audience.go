package services

import (
	"errors"
	"fmt"
	"time"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func wrapElectionLookupError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrElectionNotFound
	}
	return fmt.Errorf("failed to get election: %w", err)
}

// normalizeAudienceGroups removes duplicates and nil UUIDs, then verifies that
// every referenced group exists.
func normalizeAudienceGroups(tx *gorm.DB, groupUUIDs []uuid.UUID) ([]uuid.UUID, error) {
	unique := make([]uuid.UUID, 0, len(groupUUIDs))
	seen := make(map[uuid.UUID]struct{}, len(groupUUIDs))
	for _, groupUUID := range groupUUIDs {
		if groupUUID == uuid.Nil {
			return nil, ErrUserGroupNotFound
		}
		if _, exists := seen[groupUUID]; exists {
			continue
		}
		seen[groupUUID] = struct{}{}
		unique = append(unique, groupUUID)
	}

	if len(unique) == 0 {
		return unique, nil
	}

	var count int64
	if err := tx.Model(&models.UserGroup{}).
		Where("uuid IN ?", unique).
		Count(&count).Error; err != nil {
		return nil, fmt.Errorf("failed to validate audience groups: %w", err)
	}
	if count != int64(len(unique)) {
		return nil, ErrUserGroupNotFound
	}

	return unique, nil
}

// replaceAudiences replaces every audience row of one kind for an election.
// An empty slice explicitly opens the election to everyone for that action.
func replaceAudiences(tx *gorm.DB, electionUUID uuid.UUID, kind string, groupUUIDs []uuid.UUID) error {
	unique, err := normalizeAudienceGroups(tx, groupUUIDs)
	if err != nil {
		return err
	}

	if err := tx.Where("election_uuid = ? AND kind = ?", electionUUID, kind).
		Delete(&models.ElectionAudience{}).Error; err != nil {
		return fmt.Errorf("failed to clear election audiences: %w", err)
	}

	for _, groupUUID := range unique {
		audience := &models.ElectionAudience{
			ElectionUUID:  electionUUID,
			UserGroupUUID: groupUUID,
			Kind:          kind,
		}
		if err := tx.Create(audience).Error; err != nil {
			return fmt.Errorf("failed to create election audience: %w", err)
		}
	}
	return nil
}

// isEligible reports whether a user may perform an action. No audience row of
// the given kind means the election is open to everyone.
func isEligible(tx *gorm.DB, electionUUID, userUUID uuid.UUID, kind string) (bool, error) {
	restricted, err := audienceRestricted(tx, electionUUID, kind)
	if err != nil {
		return false, err
	}
	if !restricted {
		return true, nil
	}

	var count int64
	err = tx.Model(&models.UserGroupMember{}).
		Joins("JOIN election_audiences ea ON ea.user_group_uuid = user_group_members.user_group_uuid").
		Joins("JOIN user_groups ug ON ug.uuid = user_group_members.user_group_uuid AND ug.deleted_at IS NULL").
		Where("ea.election_uuid = ? AND ea.kind = ? AND user_group_members.user_uuid = ?", electionUUID, kind, userUUID).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check election audience: %w", err)
	}
	return count > 0, nil
}

func audienceRestricted(tx *gorm.DB, electionUUID uuid.UUID, kind string) (bool, error) {
	var count int64
	if err := tx.Model(&models.ElectionAudience{}).
		Where("election_uuid = ? AND kind = ?", electionUUID, kind).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check election audience: %w", err)
	}
	return count > 0, nil
}

// ElectionEligibility is the response of the dedicated eligibility endpoint.
type ElectionEligibility struct {
	IsOpen              bool
	VoterRestricted     bool
	CandidateRestricted bool
	IsVoter             bool
	IsCandidate         bool
	CanVote             bool
	CanCandidacy        bool
}

func (s *ElectionService) GetEligibility(electionUUID, userUUID uuid.UUID) (*ElectionEligibility, error) {
	var election models.Election
	if err := s.db.Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		return nil, wrapElectionLookupError(err)
	}

	voterRestricted, err := audienceRestricted(s.db, electionUUID, models.AudienceKindVote)
	if err != nil {
		return nil, err
	}
	candidateRestricted, err := audienceRestricted(s.db, electionUUID, models.AudienceKindCandidacy)
	if err != nil {
		return nil, err
	}

	isVoter, err := isEligible(s.db, electionUUID, userUUID, models.AudienceKindVote)
	if err != nil {
		return nil, err
	}
	isCandidate, err := isEligible(s.db, electionUUID, userUUID, models.AudienceKindCandidacy)
	if err != nil {
		return nil, err
	}

	return &ElectionEligibility{
		IsOpen:              election.IsOpen,
		VoterRestricted:     voterRestricted,
		CandidateRestricted: candidateRestricted,
		IsVoter:             isVoter,
		IsCandidate:         isCandidate,
		CanVote:             election.IsOpen && isVoter,
		// Candidacies are only possible before the first opening. Once the
		// election has been opened and closed, it is finished for candidates.
		// A scheduled start also closes the window until its date, and users
		// never submit a candidacy when the organiser creates the candidates
		// manually, regardless of the candidacy audience.
		CanCandidacy: ElectionCandidacyPhase(&election, time.Now()) == CandidacyPhaseOpen && isCandidate,
	}, nil
}
