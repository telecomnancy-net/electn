package services

import (
	"errors"
	"fmt"
)

// ValidationError is a user-facing validation failure. Handlers map it to 400
// and may safely expose its message; every other error is an internal failure
// and must stay server-side.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func NewValidationError(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// Domain errors returned by the service layer. Handlers map them to HTTP
// responses with errors.Is, so error handling never depends on message wording.
var (
	ErrElectionNotFound      = errors.New("election not found")
	ErrElectionClosed        = errors.New("election is closed")
	ErrResultsNotAvailable   = errors.New("results are not available yet")
	ErrElectionGroupNotFound = errors.New("election group not found")
	ErrCandidacyNotFound     = errors.New("candidacy not found")
	ErrCandidacyExists       = errors.New("user already has a candidacy for this election")
	ErrCandidacyClosed       = errors.New("candidacy phase is over")
	ErrCandidacyNotOpenYet   = errors.New("candidacy phase has not started yet")
	ErrWithdrawClosed        = errors.New("candidacy phase is over")
	ErrCandidacyNotOwned     = errors.New("unauthorized: can only withdraw own candidacy")
	ErrAlreadyVoted          = errors.New("user has already voted in this election")
	ErrForbidden             = errors.New("admin or creator access required")
	ErrUserNotFound          = errors.New("user not found")
	ErrNotAuthenticated      = errors.New("user not authenticated")

	ErrUserGroupNotFound    = errors.New("user group not found")
	ErrUserGroupInUse       = errors.New("user group is used by an election")
	ErrUserGroupNameExists  = errors.New("a user group with this name already exists")
	ErrInvalidEmail         = errors.New("invalid email address")
	ErrNoValidRows          = errors.New("no valid row in the imported file")
	ErrNotEligibleToVote    = errors.New("user is not eligible to vote in this election")
	ErrNotEligibleCandidacy = errors.New("user is not eligible to submit a candidacy for this election")
	ErrInvalidSchedule      = errors.New("the candidacy start and the closing date must be before the opening date")

	ErrManualCandidaciesEnabled  = errors.New("candidacies are created manually for this election")
	ErrManualCandidaciesDisabled = errors.New("manual candidacies are not enabled for this election")
	ErrCandidacyNameExists       = errors.New("a candidacy with this name already exists")
	ErrInvalidCandidacyName      = errors.New("invalid candidacy name")
	ErrCandidacyNotManual        = errors.New("candidacy was not created manually")
	ErrCandidacyLogoNotFound     = errors.New("candidacy logo not found")
	ErrCandidacyLogoTooLarge     = errors.New("candidacy logo is too large")
	ErrCandidacyLogoInvalid      = errors.New("candidacy logo format is not supported")

	ErrElectionNotAnnounceable  = errors.New("election is neither open for votes nor for candidacies")
	ErrNoAnnouncementRecipients = errors.New("no user is eligible for the selected elections")
	ErrCampaignNotFound         = errors.New("email campaign not found")
	ErrCampaignInProgress       = errors.New("an email campaign is already queued or sending")
	ErrNothingToRetry           = errors.New("this campaign has no failed recipient to retry")
)
