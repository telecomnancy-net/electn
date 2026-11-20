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
	// Authorization handled by middleware

	var req api.CreateElectionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Failed to parse request body"),
		})
	}

	if req.Title == "" {
		return api.PostElections400JSONResponse(api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Title is required"),
		}).VisitPostElectionsResponse(c.Response())
	}

	// Get current user information from session (authentication already validated by middleware)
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

	election, err := s.electionService.CreateElection(
		req.Title,
		description,
		currentUserUUID,
		isLiveResults,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to create election"),
		})
	}

	// Convert to API response
	return api.PostElections201JSONResponse(electionToAPI(election)).
		VisitPostElectionsResponse(c.Response())
}

func (s *ServerHandler) PutElection(c echo.Context, electionUuid types.UUID) error {
	// Authorization handled by middleware

	// Parse request body
	var req api.UpdateElectionRequest
	if err := c.Bind(&req); err != nil {
		return api.PutElection400JSONResponse(api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Failed to parse request body"),
		}).VisitPutElectionResponse(c.Response())
	}

	// Get current user information from session
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	election, err := s.electionService.UpdateElection(
		uuid.UUID(electionUuid),
		req.Title,
		req.Description,
		req.IsLiveResults,
		currentUserUUID,
		isAdmin,
	)
	if err != nil {
		if errors.Is(err, services.ErrElectionNotFound) {
			return api.PutElection404JSONResponse(api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			}).VisitPutElectionResponse(c.Response())
		}
		if errors.Is(err, services.ErrForbidden) {
			return api.PutElection403JSONResponse(api.Error{
				Error:   stringPtr("forbidden"),
				Message: stringPtr("Admin or creator access required"),
			}).VisitPutElectionResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to update election"),
		})
	}

	// Convert to API response
	return api.PutElection200JSONResponse(electionToAPI(election)).
		VisitPutElectionResponse(c.Response())
}

func (s *ServerHandler) DeleteElection(c echo.Context, electionUuid types.UUID) error {
	// Authorization handled by middleware

	// Get current user information from session
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	err = s.electionService.DeleteElection(uuid.UUID(electionUuid), currentUserUUID, isAdmin)
	if err != nil {
		if errors.Is(err, services.ErrElectionNotFound) {
			return c.JSON(http.StatusNotFound, api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			})
		}
		if errors.Is(err, services.ErrForbidden) {
			return c.JSON(http.StatusForbidden, api.Error{
				Error:   stringPtr("forbidden"),
				Message: stringPtr("Admin or creator access required"),
			})
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to delete election"),
		})
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) PostElectionOpen(c echo.Context, electionUuid types.UUID) error {
	// Authorization handled by middleware

	var req api.PostElectionOpenJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Failed to parse request body"),
		})
	}
	if req.IsOpen == nil {
		return c.JSON(http.StatusBadRequest, api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("is_open is required"),
		})
	}

	// Get current user information from session (authentication already validated by middleware)
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	if s.electionService == nil {
		return c.JSON(http.StatusServiceUnavailable, api.Error{
			Error:   stringPtr("service_unavailable"),
			Message: stringPtr("Election service is not available"),
		})
	}

	election, err := s.electionService.ToggleElectionOpen(uuid.UUID(electionUuid), *req.IsOpen, currentUserUUID, isAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PostElectionOpen404JSONResponse(api.Error{
				Error:   stringPtr("not_found"),
				Message: stringPtr("Election not found"),
			}).VisitPostElectionOpenResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.PostElectionOpen403JSONResponse(api.Error{
				Error:   stringPtr("forbidden"),
				Message: stringPtr("Admin access required"),
			}).VisitPostElectionOpenResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to update election status"),
		})
	}

	return api.PostElectionOpen200JSONResponse(electionToAPI(election)).
		VisitPostElectionOpenResponse(c.Response())
}

func (s *ServerHandler) GetElectionResults(c echo.Context, electionUuid types.UUID) error {
	// Authorization handled by middleware

	results, err := s.electionService.GetElectionResults(uuid.UUID(electionUuid))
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

	return c.JSON(http.StatusOK, results)
}
