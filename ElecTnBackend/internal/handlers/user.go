package handlers

import (
	"errors"
	"net/http"
	"strings"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

// Election endpoints
func (s *ServerHandler) GetElections(c echo.Context) error {
	elections, err := s.electionService.ListElections()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to list elections"))
	}

	apiElections := make([]api.Election, len(elections))
	for i, election := range elections {
		apiElections[i] = electionToAPI(election)
	}

	return api.GetElections200JSONResponse{
		Elections: &apiElections,
	}.VisitGetElectionsResponse(c.Response())
}

func (s *ServerHandler) GetElection(c echo.Context, electionUuid types.UUID) error {
	election, err := s.electionService.GetElection(uuid.UUID(electionUuid))
	if err != nil {
		if errors.Is(err, services.ErrElectionNotFound) {
			return api.GetElection404JSONResponse(apiError("not_found", "Election not found")).
				VisitGetElectionResponse(c.Response())
		}
		// Do not disguise a database failure as a 404: the client would keep
		// retrying against a resource that does exist, and the incident would
		// stay invisible to operators.
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get election"))
	}

	return api.GetElection200JSONResponse(electionToAPI(election)).
		VisitGetElectionResponse(c.Response())
}

func (s *ServerHandler) GetElectionCandidacies(c echo.Context, electionUuid types.UUID) error {
	candidacies, err := s.candidacyService.GetCandidaciesWithUserByElection(uuid.UUID(electionUuid))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get candidacies"))
	}

	apiCandidacies := make([]api.Candidacy, len(candidacies))
	for i, candidacy := range candidacies {
		apiCandidacies[i] = candidacyWithUserToAPI(candidacy)
	}

	return api.GetElectionCandidacies200JSONResponse{
		Candidacies: &apiCandidacies,
	}.VisitGetElectionCandidaciesResponse(c.Response())
}

// User but only yourself
func (s *ServerHandler) PostElectionCandidacy(c echo.Context, electionUuid types.UUID) error {
	// Get current user information from session (authentication already validated by middleware)
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var req api.PostElectionCandidacyJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostElectionCandidacy400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostElectionCandidacyResponse(c.Response())
	}

	message := ""
	if req.Message != nil {
		message = strings.TrimSpace(*req.Message)
	}
	if len([]rune(message)) > 500 {
		return api.PostElectionCandidacy400JSONResponse(
			apiError("invalid_request", "Le message ne doit pas dépasser 500 caractères"),
		).VisitPostElectionCandidacyResponse(c.Response())
	}

	candidacy, err := s.candidacyService.SubmitCandidacy(uuid.UUID(electionUuid), currentUserUUID, message)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PostElectionCandidacy404JSONResponse(apiError("not_found", "Election not found")).
				VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyClosed):
			return api.PostElectionCandidacy400JSONResponse(apiError("election_open", "Candidacies cannot be submitted once the election is open")).
				VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyNotOpenYet):
			return api.PostElectionCandidacy400JSONResponse(apiError("candidacy_not_open", "Les candidatures ne sont pas encore ouvertes")).
				VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyExists):
			return api.PostElectionCandidacy400JSONResponse(apiError("candidacy_exists", "You already submitted a candidacy for this election")).
				VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrNotEligibleCandidacy):
			return api.PostElectionCandidacy403JSONResponse(apiError("not_eligible", "Les candidatures sont réservées aux membres des groupes autorisés")).
				VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrManualCandidaciesEnabled):
			return api.PostElectionCandidacy400JSONResponse(apiError("manual_candidacies", "Les candidats de cette élection sont désignés par l'organisateur")).
				VisitPostElectionCandidacyResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to submit candidacy"))
	}

	created, err := s.candidacyService.GetCandidacyWithUser(candidacy.UUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to load candidacy"))
	}

	return api.PostElectionCandidacy201JSONResponse(candidacyWithUserToAPI(created)).
		VisitPostElectionCandidacyResponse(c.Response())
}

func (s *ServerHandler) GetElectionVote(c echo.Context, electionUuid types.UUID) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	// A missing election must be a 404, not "has not voted".
	if _, err := s.electionService.GetElection(uuid.UUID(electionUuid)); err != nil {
		if errors.Is(err, services.ErrElectionNotFound) {
			return api.GetElectionVote404JSONResponse(apiError("not_found", "Election not found")).
				VisitGetElectionVoteResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get election"))
	}

	hasVoted := false
	isBlank := false
	tracking, err := s.voteService.GetVoteStatus(uuid.UUID(electionUuid), currentUserUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to check if user has voted"))
	}
	if tracking != nil {
		hasVoted = true
		isBlank = tracking.IsBlank
	}

	return api.GetElectionVote200JSONResponse{
		HasVoted: &hasVoted,
		IsBlank:  &isBlank,
	}.VisitGetElectionVoteResponse(c.Response())
}

func (s *ServerHandler) PostElectionVote(c echo.Context, electionUuid types.UUID) error {
	var req api.PostElectionVoteJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostElectionVote400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostElectionVoteResponse(c.Response())
	}

	blankVote := req.BlankVote != nil && *req.BlankVote
	if blankVote && req.CandidacyUuid != nil {
		return api.PostElectionVote400JSONResponse(apiError("invalid_request", "candidacy_uuid and blank_vote are mutually exclusive")).
			VisitPostElectionVoteResponse(c.Response())
	}
	if !blankVote && req.CandidacyUuid == nil {
		return api.PostElectionVote400JSONResponse(apiError("invalid_request", "candidacy_uuid or blank_vote is required")).
			VisitPostElectionVoteResponse(c.Response())
	}

	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	if blankVote {
		err = s.voteService.VoteBlank(uuid.UUID(electionUuid), currentUserUUID)
	} else {
		err = s.voteService.Vote(uuid.UUID(electionUuid), currentUserUUID, uuid.UUID(*req.CandidacyUuid))
	}
	if err != nil {
		switch {
		case errors.Is(err, services.ErrAlreadyVoted):
			return api.PostElectionVote409JSONResponse(apiError("conflict", "User has already voted in this election")).
				VisitPostElectionVoteResponse(c.Response())
		case errors.Is(err, services.ErrElectionClosed):
			return api.PostElectionVote409JSONResponse(apiError("election_closed", "Election is not open")).
				VisitPostElectionVoteResponse(c.Response())
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PostElectionVote404JSONResponse(apiError("not_found", "Election not found")).
				VisitPostElectionVoteResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyNotFound):
			return api.PostElectionVote404JSONResponse(apiError("not_found", "Candidacy not found")).
				VisitPostElectionVoteResponse(c.Response())
		case errors.Is(err, services.ErrNotEligibleToVote):
			return api.PostElectionVote403JSONResponse(apiError("not_eligible", "Le vote est réservé aux membres du corps électoral")).
				VisitPostElectionVoteResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to submit vote"))
	}

	return c.NoContent(http.StatusCreated)
}

func (s *ServerHandler) GetElectionLive(c echo.Context, electionUuid types.UUID) error {
	results, err := s.electionService.GetElectionResults(uuid.UUID(electionUuid))
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.GetElectionLive404JSONResponse(apiError("not_found", "Election not found")).
				VisitGetElectionLiveResponse(c.Response())
		case errors.Is(err, services.ErrResultsNotAvailable):
			return api.GetElectionLive403JSONResponse(
				apiError("forbidden", "Results are not available until the election is closed or live results are enabled"),
			).VisitGetElectionLiveResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get election results"))
	}

	return api.GetElectionLive200JSONResponse(electionResultsToAPI(results)).
		VisitGetElectionLiveResponse(c.Response())
}
