package handlers

import (
	"errors"
	"net/http"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

func (s *ServerHandler) PostElections(c echo.Context) error {
	var req api.CreateElectionRequest
	if err := c.Bind(&req); err != nil {
		return api.PostElections400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostElectionsResponse(c.Response())
	}

	if req.Title == "" {
		return api.PostElections400JSONResponse(apiError("invalid_request", "Title is required")).
			VisitPostElectionsResponse(c.Response())
	}

	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var description string
	if req.Description != nil {
		description = *req.Description
	}

	var isLiveResults bool
	if req.IsLiveResults != nil {
		isLiveResults = *req.IsLiveResults
	}

	manualCandidacies := req.ManualCandidacies != nil && *req.ManualCandidacies

	election, err := s.electionService.CreateElection(
		req.Title,
		description,
		currentUserUUID,
		isLiveResults,
		manualCandidacies,
		services.ElectionSchedule{OpensAt: req.OpensAt, ClosesAt: req.ClosesAt, CandidacyOpensAt: req.CandidacyOpensAt},
		uuidSlice(req.VoterGroupUuids),
		uuidSlice(req.CandidateGroupUuids),
	)
	if err != nil {
		if errors.Is(err, services.ErrUserGroupNotFound) {
			return api.PostElections400JSONResponse(apiError("invalid_group", "One of the selected groups does not exist")).
				VisitPostElectionsResponse(c.Response())
		}
		if errors.Is(err, services.ErrInvalidSchedule) {
			return api.PostElections400JSONResponse(apiError("invalid_schedule", "Les dates programmées sont incohérentes : la fermeture et le début des candidatures doivent précéder l’ouverture.")).
				VisitPostElectionsResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to create election"))
	}

	return api.PostElections201JSONResponse(electionToAPI(election)).
		VisitPostElectionsResponse(c.Response())
}

func (s *ServerHandler) PutElection(c echo.Context, electionUuid types.UUID) error {
	var req api.UpdateElectionRequest
	if err := c.Bind(&req); err != nil {
		return api.PutElection400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPutElectionResponse(c.Response())
	}

	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	params := services.UpdateElectionParams{
		Title:         req.Title,
		Description:   req.Description,
		IsLiveResults: req.IsLiveResults,
		ApplyToGroup:  req.ApplyToGroup != nil && *req.ApplyToGroup,
	}
	if req.VoterGroupUuids != nil {
		groups := uuidSlice(req.VoterGroupUuids)
		params.VoterGroupUUIDs = &groups
	}
	if req.CandidateGroupUuids != nil {
		groups := uuidSlice(req.CandidateGroupUuids)
		params.CandidateGroupUUIDs = &groups
	}
	if req.OpensAt.IsSpecified() {
		opensAt, err := nullableTimeValue(req.OpensAt)
		if err != nil {
			return api.PutElection400JSONResponse(apiError("invalid_request", "Invalid opening date")).
				VisitPutElectionResponse(c.Response())
		}
		params.ChangeOpensAt = true
		params.OpensAt = opensAt
	}
	if req.ClosesAt.IsSpecified() {
		closesAt, err := nullableTimeValue(req.ClosesAt)
		if err != nil {
			return api.PutElection400JSONResponse(apiError("invalid_request", "Invalid closing date")).
				VisitPutElectionResponse(c.Response())
		}
		params.ChangeClosesAt = true
		params.ClosesAt = closesAt
	}
	if req.CandidacyOpensAt.IsSpecified() {
		candidacyOpensAt, err := nullableTimeValue(req.CandidacyOpensAt)
		if err != nil {
			return api.PutElection400JSONResponse(apiError("invalid_request", "Invalid candidacy start date")).
				VisitPutElectionResponse(c.Response())
		}
		params.ChangeCandidacyOpensAt = true
		params.CandidacyOpensAt = candidacyOpensAt
	}

	election, err := s.electionService.UpdateElection(
		uuid.UUID(electionUuid),
		params,
		currentUserUUID,
		isAdmin,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PutElection404JSONResponse(apiError("not_found", "Election not found")).
				VisitPutElectionResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.PutElection403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitPutElectionResponse(c.Response())
		case errors.Is(err, services.ErrUserGroupNotFound):
			return api.PutElection400JSONResponse(apiError("invalid_group", "One of the selected groups does not exist")).
				VisitPutElectionResponse(c.Response())
		case errors.Is(err, services.ErrInvalidSchedule):
			return api.PutElection400JSONResponse(apiError("invalid_schedule", "Les dates programmées sont incohérentes : la fermeture et le début des candidatures doivent précéder l’ouverture.")).
				VisitPutElectionResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to update election"))
	}

	return api.PutElection200JSONResponse(electionToAPI(election)).
		VisitPutElectionResponse(c.Response())
}

func (s *ServerHandler) DeleteElection(c echo.Context, electionUuid types.UUID) error {
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	err = s.electionService.DeleteElection(uuid.UUID(electionUuid), currentUserUUID, isAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.DeleteElection404JSONResponse(apiError("not_found", "Election not found")).
				VisitDeleteElectionResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.DeleteElection403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitDeleteElectionResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to delete election"))
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) PostElectionOpen(c echo.Context, electionUuid types.UUID) error {
	var req api.PostElectionOpenJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apiError("invalid_request", "Failed to parse request body"))
	}
	if req.IsOpen == nil {
		return c.JSON(http.StatusBadRequest, apiError("invalid_request", "is_open is required"))
	}

	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	election, err := s.electionService.ToggleElectionOpen(uuid.UUID(electionUuid), *req.IsOpen, currentUserUUID, isAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PostElectionOpen404JSONResponse(apiError("not_found", "Election not found")).
				VisitPostElectionOpenResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.PostElectionOpen403JSONResponse(apiError("forbidden", "Admin access required")).
				VisitPostElectionOpenResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to update election status"))
	}

	return api.PostElectionOpen200JSONResponse(electionToAPI(election)).
		VisitPostElectionOpenResponse(c.Response())
}

func (s *ServerHandler) GetElectionResults(c echo.Context, electionUuid types.UUID) error {
	results, err := s.electionService.GetElectionResults(uuid.UUID(electionUuid))
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.GetElectionResults404JSONResponse(apiError("not_found", "Election not found")).
				VisitGetElectionResultsResponse(c.Response())
		case errors.Is(err, services.ErrResultsNotAvailable):
			return api.GetElectionResults403JSONResponse(
				apiError("forbidden", "Results are not available until the election is closed or live results are enabled"),
			).VisitGetElectionResultsResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get election results"))
	}

	return api.GetElectionResults200JSONResponse(electionResultsToAPI(results)).
		VisitGetElectionResultsResponse(c.Response())
}
