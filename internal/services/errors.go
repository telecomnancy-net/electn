package services

import "errors"

// Domain errors returned by the service layer. Handlers map them to HTTP
// responses with errors.Is, so error handling never depends on message wording.
var (
	ErrElectionNotFound      = errors.New("election not found")
	ErrElectionClosed        = errors.New("election is closed")
	ErrElectionGroupNotFound = errors.New("election group not found")
	ErrCandidacyNotFound     = errors.New("candidacy not found")
	ErrCandidacyExists       = errors.New("user already has a candidacy for this election")
	ErrCandidacyClosed       = errors.New("cannot submit candidacy to an open election")
	ErrWithdrawClosed        = errors.New("cannot withdraw candidacy from an open election")
	ErrCandidacyNotOwned     = errors.New("unauthorized: can only withdraw own candidacy")
	ErrAlreadyVoted          = errors.New("user has already voted in this election")
	ErrForbidden             = errors.New("admin or creator access required")
	ErrUserNotFound          = errors.New("user not found")
	ErrNotAuthenticated      = errors.New("user not authenticated")
)
