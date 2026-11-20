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
	if s.electionService == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"elections": []interface{}{},
		})
	}

	elections, err := s.electionService.ListElections()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to list elections"),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"elections": elections,
	})
}

func (s *ServerHandler) GetElection(c echo.Context, electionUuid types.UUID) error {
	if s.electionService == nil {
		return api.GetElection404JSONResponse(api.Error{
			Error:   stringPtr("not_found"),
			Message: stringPtr("Service not available"),
		}).VisitGetElectionResponse(c.Response())
	}

	election, err := s.electionService.GetElection(uuid.UUID(electionUuid))
	if err != nil {
		return api.GetElection404JSONResponse(api.Error{
			Error:   stringPtr("not_found"),
			Message: stringPtr("Election not found"),
		}).VisitGetElectionResponse(c.Response())
	}

	// Convert to API response
	return api.GetElection200JSONResponse(electionToAPI(election)).
		VisitGetElectionResponse(c.Response())
}

func (s *ServerHandler) GetElectionCandidacies(c echo.Context, electionUuid types.UUID) error {
	if s.candidacyService == nil {
		emptyCandidacies := []api.Candidacy{}
		return api.GetElectionCandidacies200JSONResponse{
			Candidacies: &emptyCandidacies,
		}.VisitGetElectionCandidaciesResponse(c.Response())
	}

	// Get candidacies with user information
	candidacies, err := s.candidacyService.GetCandidaciesWithUserByElection(uuid.UUID(electionUuid))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to get candidacies"),
		})
	}

	// Convert to API response
	apiCandidacies := make([]api.Candidacy, len(candidacies))
	for i, candidacy := range candidacies {
		uuidVal := types.UUID(candidacy.UUID)
		electionUuidVal := types.UUID(candidacy.ElectionUUID)
		userUuidVal := types.UUID(candidacy.UserUUID)
		userNamePtr := stringPtr(candidacy.UserName)
		messagePtr := stringPtr(candidacy.Message)

		apiCandidacies[i] = api.Candidacy{
			Uuid:         &uuidVal,
			ElectionUuid: &electionUuidVal,
			UserUuid:     &userUuidVal,
			UserName:     userNamePtr,
			Message:      messagePtr,
			CreatedAt:    &candidacy.CreatedAt,
		}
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
		return api.PostElectionCandidacy400JSONResponse(api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Failed to parse request body"),
		}).VisitPostElectionCandidacyResponse(c.Response())
	}

	message := ""
	if req.Message != nil {
		message = strings.TrimSpace(*req.Message)
	}
	if len([]rune(message)) > 500 {
		return c.JSON(http.StatusBadRequest, api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Le message ne doit pas dépasser 500 caractères"),
		})
	}

	// Submit candidacy
	candidacy, err := s.candidacyService.SubmitCandidacy(uuid.UUID(electionUuid), currentUserUUID, message)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PostElectionCandidacy404JSONResponse(api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			}).VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyClosed):
			return api.PostElectionCandidacy400JSONResponse(api.Error{
				Error:   stringPtr("election_open"),
				Message: stringPtr("Candidacies cannot be submitted once the election is open"),
			}).VisitPostElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyExists):
			return api.PostElectionCandidacy400JSONResponse(api.Error{
				Error:   stringPtr("candidacy_exists"),
				Message: stringPtr("You already submitted a candidacy for this election"),
			}).VisitPostElectionCandidacyResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to submit candidacy"),
		})
	}
	// Convert to API response
	uuidVal := types.UUID(candidacy.UUID)
	electionUuidVal := types.UUID(candidacy.ElectionUUID)
	userUuidVal := types.UUID(candidacy.UserUUID)
	namePtr := stringPtr("")
	messagePtr := stringPtr(candidacy.Message)

	// Use generated response type
	return api.PostElectionCandidacy201JSONResponse(api.Candidacy{
		Uuid:         &uuidVal,
		ElectionUuid: &electionUuidVal,
		UserUuid:     &userUuidVal,
		UserName:     namePtr,
		Message:      messagePtr,
		CreatedAt:    &candidacy.CreatedAt,
	}).VisitPostElectionCandidacyResponse(c.Response())
}

func (s *ServerHandler) GetElectionVote(c echo.Context, electionUuid types.UUID) error {
	if s.voteService == nil {
		return c.NoContent(http.StatusCreated)
	}

	// Get current user information from session (authentication already validated by middleware)
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	// Check if user has voted for this election
	hasVoted, err := s.voteService.HasVoted(electionUuid, currentUserUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to check if user has voted"),
		})
	}

	// Return response
	return api.GetElectionVote200JSONResponse(api.GetElectionVote200JSONResponse{
		HasVoted: &hasVoted,
	}).VisitGetElectionVoteResponse(c.Response())
}

func (s *ServerHandler) PostElectionVote(c echo.Context, electionUuid types.UUID) error {
	if s.voteService == nil {
		return c.NoContent(http.StatusCreated)
	}

	// Parse request body for candidacy UUID
	var req struct {
		CandidacyUUID string `json:"candidacy_uuid"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Failed to parse request body"),
		})
	}

	candidacyUUID, err := uuid.Parse(req.CandidacyUUID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Invalid candidacy UUID format"),
		})
	}

	// Get current user information from session (authentication already validated by middleware)
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	// Submit vote
	err = s.voteService.Vote(uuid.UUID(electionUuid), currentUserUUID, candidacyUUID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrAlreadyVoted):
			return c.JSON(http.StatusConflict, api.Error{
				Error:   stringPtr("conflict"),
				Message: stringPtr("User has already voted in this election"),
			})
		case errors.Is(err, services.ErrElectionClosed):
			return c.JSON(http.StatusConflict, api.Error{
				Error:   stringPtr("election_closed"),
				Message: stringPtr("Election is not open"),
			})
		case errors.Is(err, services.ErrElectionNotFound):
			return c.JSON(http.StatusNotFound, api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			})
		case errors.Is(err, services.ErrCandidacyNotFound):
			return c.JSON(http.StatusNotFound, api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Candidacy not found"),
			})
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to submit vote"),
		})
	}

	return c.NoContent(http.StatusCreated)
}

func (s *ServerHandler) GetElectionLive(c echo.Context, electionUuid types.UUID) error {

	// Check if the election is live
	election, err := s.electionService.GetElection(uuid.UUID(electionUuid))
	if err != nil {
		if errors.Is(err, services.ErrElectionNotFound) {
			return c.JSON(http.StatusNotFound, api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			})
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to get election results"),
		})
	}

	if !election.IsLiveResults {
		return c.JSON(http.StatusForbidden, api.Error{
			Error:   stringPtr("forbidden"),
			Message: stringPtr("Live results are not enabled for this election"),
		})
	}

	results, err := s.electionService.GetElectionResults(uuid.UUID(electionUuid))
	if err != nil {
		// Check for specific error cases
		if errors.Is(err, services.ErrElectionNotFound) {
			return c.JSON(http.StatusNotFound, api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			})
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to get election results"),
		})
	}

	return c.JSON(http.StatusOK, results)
}
