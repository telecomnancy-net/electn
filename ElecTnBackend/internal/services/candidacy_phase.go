package services

import (
	"time"

	"elect-tn-backend/internal/models"
)

// CandidacyPhase describes whether users may submit a candidacy right now.
type CandidacyPhase string

const (
	// CandidacyPhaseManual means the organiser creates the candidates, so the
	// candidacy window never applies.
	CandidacyPhaseManual CandidacyPhase = "manual"
	// CandidacyPhaseScheduled means the window opens later.
	CandidacyPhaseScheduled CandidacyPhase = "scheduled"
	// CandidacyPhaseOpen means a user may submit a candidacy now.
	CandidacyPhaseOpen CandidacyPhase = "open"
	// CandidacyPhaseClosed means the election was opened: candidacies are over
	// for good, even if the vote is closed again.
	CandidacyPhaseClosed CandidacyPhase = "closed"
)

// ElectionCandidacyPhase derives the phase from the stored state. Candidacies
// have no closing date of their own: the first opening of the vote ends them,
// and candidacy_opens_at only delays the start.
func ElectionCandidacyPhase(election *models.Election, now time.Time) CandidacyPhase {
	if election.ManualCandidacies {
		return CandidacyPhaseManual
	}
	if election.IsOpen || election.HasBeenOpened {
		return CandidacyPhaseClosed
	}
	if election.CandidacyOpensAt != nil && now.Before(*election.CandidacyOpensAt) {
		return CandidacyPhaseScheduled
	}
	return CandidacyPhaseOpen
}
