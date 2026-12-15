package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ElectionService struct {
	db *gorm.DB
}

func NewElectionService(db *gorm.DB) *ElectionService {
	return &ElectionService{db: db}
}

func (s *ElectionService) CreateElection(title, description string, createdByUUID uuid.UUID, isLiveResults bool, manualCandidacies bool, schedule ElectionSchedule, voterGroupUUIDs, candidateGroupUUIDs []uuid.UUID) (*models.Election, error) {
	// Manual candidates never use the window: clear it before validating so a
	// stale value submitted by a hidden form field cannot reject the request.
	if manualCandidacies {
		schedule = schedule.withoutCandidacyWindow()
	}
	if err := schedule.validate(); err != nil {
		return nil, err
	}

	var election models.Election

	err := s.db.Transaction(func(tx *gorm.DB) error {
		election = models.Election{
			UUID:              uuid.New(),
			Title:             title,
			Description:       description,
			IsOpen:            false,
			OpensAt:           schedule.OpensAt,
			ClosesAt:          schedule.ClosesAt,
			CandidacyOpensAt:  schedule.CandidacyOpensAt,
			IsLiveResults:     isLiveResults,
			ManualCandidacies: manualCandidacies,
			CreatedByUUID:     createdByUUID,
		}
		if err := tx.Create(&election).Error; err != nil {
			return fmt.Errorf("failed to create election: %w", err)
		}

		if err := replaceAudiences(tx, election.UUID, models.AudienceKindVote, voterGroupUUIDs); err != nil {
			return err
		}
		// Manual candidacies are created by the organiser, so a candidacy
		// audience would be meaningless and is deliberately not stored.
		if !manualCandidacies {
			if err := replaceAudiences(tx, election.UUID, models.AudienceKindCandidacy, candidateGroupUUIDs); err != nil {
				return err
			}
		}

		if err := tx.Preload("Audiences").Where("uuid = ?", election.UUID).First(&election).Error; err != nil {
			return fmt.Errorf("failed to refresh election: %w", err)
		}
		// Derive the count on every write path too, so the response never
		// reports zero candidacies just because this entry point forgot it.
		return fillCandidacyCounts(tx, []*models.Election{&election})
	})
	if err != nil {
		return nil, err
	}

	return &election, nil
}

func (s *ElectionService) GetElection(electionUUID uuid.UUID) (*models.Election, error) {
	var election models.Election
	if err := s.db.Preload("Audiences").Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrElectionNotFound
		}
		return nil, fmt.Errorf("failed to get election: %w", err)
	}
	if err := fillCandidacyCounts(s.db, []*models.Election{&election}); err != nil {
		return nil, err
	}
	return &election, nil
}

func (s *ElectionService) ListElections() ([]*models.Election, error) {
	var elections []*models.Election
	if err := s.db.Preload("Audiences").Find(&elections).Error; err != nil {
		return nil, fmt.Errorf("failed to list elections: %w", err)
	}
	if err := fillCandidacyCounts(s.db, elections); err != nil {
		return nil, err
	}
	return elections, nil
}

// UpdateElectionParams keeps the optional update fields explicit. A nil
// audience slice means "leave unchanged"; an empty non-nil slice means "open to
// everyone".
type UpdateElectionParams struct {
	Title               *string
	Description         *string
	IsLiveResults       *bool
	VoterGroupUUIDs     *[]uuid.UUID
	CandidateGroupUUIDs *[]uuid.UUID
	ApplyToGroup        bool
	// ChangeOpensAt and ChangeClosesAt replace the corresponding schedule
	// field; a nil value then clears it. Untouched fields keep their value.
	ChangeOpensAt  bool
	OpensAt        *time.Time
	ChangeClosesAt bool
	ClosesAt       *time.Time
	// ChangeCandidacyOpensAt replaces the candidacy start date; a nil value
	// then clears it. Untouched fields keep their value.
	ChangeCandidacyOpensAt bool
	CandidacyOpensAt       *time.Time
}

func (s *ElectionService) UpdateElection(electionUUID uuid.UUID, params UpdateElectionParams, userUUID uuid.UUID, isAdmin bool) (*models.Election, error) {
	var election models.Election

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		if !isAdmin && election.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		updates := make(map[string]interface{})
		if params.Title != nil {
			updates["title"] = *params.Title
		}
		if params.Description != nil {
			updates["description"] = *params.Description
		}
		if params.IsLiveResults != nil {
			updates["is_live_results"] = *params.IsLiveResults
		}

		finalOpensAt := election.OpensAt
		finalClosesAt := election.ClosesAt
		finalCandidacyOpensAt := election.CandidacyOpensAt
		if params.ChangeOpensAt {
			updates["opens_at"] = params.OpensAt
			finalOpensAt = params.OpensAt
		}
		if params.ChangeClosesAt {
			updates["closes_at"] = params.ClosesAt
			finalClosesAt = params.ClosesAt
		}
		if params.ChangeCandidacyOpensAt {
			// Manual candidates never use the window; clearing the value also
			// covers an election switched to manual candidacies earlier.
			value := params.CandidacyOpensAt
			if election.ManualCandidacies {
				value = nil
			}
			updates["candidacy_opens_at"] = value
			finalCandidacyOpensAt = value
		}
		if params.ChangeOpensAt || params.ChangeClosesAt || params.ChangeCandidacyOpensAt {
			if err := (ElectionSchedule{
				OpensAt:          finalOpensAt,
				ClosesAt:         finalClosesAt,
				CandidacyOpensAt: finalCandidacyOpensAt,
			}).validate(); err != nil {
				return err
			}
		}

		if len(updates) > 0 {
			if err := tx.Model(&election).Updates(updates).Error; err != nil {
				return fmt.Errorf("failed to update election: %w", err)
			}
		}

		if params.VoterGroupUUIDs != nil || params.CandidateGroupUUIDs != nil {
			targets := []uuid.UUID{election.UUID}
			if params.ApplyToGroup && election.GroupUUID != nil {
				var groupElections []models.Election
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("group_uuid = ?", *election.GroupUUID).
					Find(&groupElections).Error; err != nil {
					return fmt.Errorf("failed to load group elections: %w", err)
				}
				targets = make([]uuid.UUID, 0, len(groupElections))
				for _, item := range groupElections {
					targets = append(targets, item.UUID)
				}
			}

			for _, targetUUID := range targets {
				if params.VoterGroupUUIDs != nil {
					if err := replaceAudiences(tx, targetUUID, models.AudienceKindVote, *params.VoterGroupUUIDs); err != nil {
						return err
					}
				}
				if params.CandidateGroupUUIDs != nil {
					if err := replaceAudiences(tx, targetUUID, models.AudienceKindCandidacy, *params.CandidateGroupUUIDs); err != nil {
						return err
					}
				}
			}
		}

		// Reload once, inside the transaction, so the returned row matches what
		// was stored without a second racing query.
		if err := tx.Preload("Audiences").Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			return fmt.Errorf("failed to refresh election: %w", err)
		}
		// The mutation response must expose the same derived count as the GET:
		// a client caching the PUT body would otherwise see zero candidacies.
		return fillCandidacyCounts(tx, []*models.Election{&election})
	})
	if err != nil {
		return nil, err
	}

	return &election, nil
}

func (s *ElectionService) DeleteElection(electionUUID uuid.UUID, userUUID uuid.UUID, isAdmin bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the election so no vote can be recorded while it is deleted.
		var election models.Election
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		if !isAdmin && election.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		if err := deleteElectionData(tx, electionUUID); err != nil {
			return err
		}

		if err := tx.Unscoped().Delete(&election).Error; err != nil {
			return fmt.Errorf("failed to delete election: %w", err)
		}

		return nil
	})
}

func (s *ElectionService) ToggleElectionOpen(electionUUID uuid.UUID, isOpen bool, userUUID uuid.UUID, isAdmin bool) (*models.Election, error) {
	var election models.Election

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Lock the row so two concurrent toggles cannot interleave, and so the
		// returned object reflects the state that was actually stored.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrElectionNotFound
			}
			return fmt.Errorf("failed to get election: %w", err)
		}

		// Defence in depth: the OpenAPI middleware already requires admin, but
		// the service keeps the creator check for direct callers.
		if !isAdmin && election.CreatedByUUID != userUUID {
			return ErrForbidden
		}

		// Opening the election permanently ends the candidacy phase, even if
		// it is closed again later. A manual toggle also consumes the matching
		// schedule marker: a past opening can no longer reopen a closed vote,
		// and a manual close cancels the pending automatic close. Opening an
		// election whose closing date already elapsed takes manual control:
		// the stale deadline is dropped instead of closing it a tick later.
		updates := map[string]interface{}{"is_open": isOpen, "opens_at": nil}
		if isOpen {
			updates["has_been_opened"] = true
			if election.ClosesAt != nil && !election.ClosesAt.After(time.Now()) {
				updates["closes_at"] = nil
			}
		} else {
			updates["closes_at"] = nil
		}
		if err := tx.Model(&election).Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to update election status: %w", err)
		}
		if err := tx.Preload("Audiences").Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
			return fmt.Errorf("failed to refresh election: %w", err)
		}
		// Opening the vote ends the candidacy phase but keeps the candidacies:
		// the response must still carry their count.
		return fillCandidacyCounts(tx, []*models.Election{&election})
	})
	if err != nil {
		return nil, err
	}

	return &election, nil
}

// electionResultsAvailable reports whether results may be disclosed. Live
// results are public as soon as the organiser enables them; otherwise the final
// results stay hidden until the election has been closed after being opened.
func electionResultsAvailable(election *models.Election) bool {
	return election.IsLiveResults || (!election.IsOpen && election.HasBeenOpened)
}

func (s *ElectionService) GetElectionResults(electionUUID uuid.UUID) (*models.ElectionResults, error) {
	var election models.Election
	if err := s.db.Where("uuid = ?", electionUUID).First(&election).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrElectionNotFound
		}
		return nil, fmt.Errorf("failed to get election: %w", err)
	}
	if !electionResultsAvailable(&election) {
		return nil, ErrResultsNotAvailable
	}

	type voteResult struct {
		CandidacyUUID uuid.UUID  `gorm:"column:candidacy_uuid"`
		CandidateName string     `gorm:"column:candidate_name"`
		VoteCount     int        `gorm:"column:vote_count"`
		HasLogo       bool       `gorm:"column:has_logo"`
		LogoUpdatedAt *time.Time `gorm:"column:logo_updated_at"`
	}

	var rows []voteResult
	var ballots int64

	// The candidate tally and the turnout count must come from the same
	// snapshot: a vote committed between the two queries would otherwise be
	// reported as a blank vote and shift every percentage. Repeatable read
	// gives that snapshot, and the transaction is read-only so it never
	// blocks the voters.
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// The deleted_at filters are explicit because this is a raw query: without
		// them a withdrawn candidacy (soft-deleted) would still receive a result
		// line with zero votes. The LEFT JOIN keeps manually created candidates,
		// which have no user row, and COALESCE uses their stored name instead.
		if err := tx.Raw(`
			SELECT
				c.uuid AS candidacy_uuid,
				COALESCE(u.name, c.name) AS candidate_name,
				COALESCE(vc.vote_count, 0) AS vote_count,
				(cl.candidacy_uuid IS NOT NULL) AS has_logo,
				cl.updated_at AS logo_updated_at
			FROM candidacies c
			LEFT JOIN users u ON c.user_uuid = u.uuid AND u.deleted_at IS NULL
			LEFT JOIN vote_counts vc ON c.uuid = vc.candidacy_uuid
			LEFT JOIN candidacy_logos cl ON c.uuid = cl.candidacy_uuid
			WHERE c.election_uuid = ? AND c.deleted_at IS NULL
			ORDER BY vote_count DESC, candidate_name ASC
		`, electionUUID).Scan(&rows).Error; err != nil {
			return fmt.Errorf("failed to get election results: %w", err)
		}

		if err := tx.Model(&models.UserVoteTracking{}).
			Where("election_uuid = ?", electionUUID).
			Count(&ballots).Error; err != nil {
			return fmt.Errorf("failed to count ballots: %w", err)
		}

		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}

	totalVotes := 0
	for _, row := range rows {
		totalVotes += row.VoteCount
	}

	// Every ballot has exactly one tracking row, so the turnout minus the
	// candidate votes gives the blank votes. Nothing blank-specific is stored:
	// the database cannot tell which voter, if any, voted blank.
	blankVotes := int(ballots) - totalVotes
	if blankVotes < 0 {
		// vote_counts and the trackings disagree. Keep the results usable, but
		// leave a trace instead of hiding the anomaly behind a silent clamp.
		log.Printf("election %s: %d candidate votes for %d ballots, clamping blank votes to 0", electionUUID, totalVotes, ballots)
		blankVotes = 0
	}
	// Blank votes are real ballots: they count in the turnout and therefore in
	// the percentage denominator.
	allVotes := totalVotes + blankVotes

	results := make([]models.ElectionResultRow, len(rows))
	for i, row := range rows {
		percentage := 0.0
		if allVotes > 0 {
			percentage = float64(row.VoteCount) / float64(allVotes) * 100
		}
		results[i] = models.ElectionResultRow{
			CandidacyUUID: row.CandidacyUUID,
			CandidateName: row.CandidateName,
			VoteCount:     row.VoteCount,
			Percentage:    percentage,
			HasLogo:       row.HasLogo,
			LogoUpdatedAt: row.LogoUpdatedAt,
		}
	}

	blankPercentage := 0.0
	if allVotes > 0 {
		blankPercentage = float64(blankVotes) / float64(allVotes) * 100
	}

	return &models.ElectionResults{
		ElectionUUID:    electionUUID,
		ElectionTitle:   election.Title,
		TotalVotes:      allVotes,
		BlankVotes:      blankVotes,
		BlankPercentage: blankPercentage,
		Results:         results,
	}, nil
}
