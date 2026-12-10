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

func (s *ServerHandler) GetElectionGroups(c echo.Context) error {
	groups, err := s.electionGroupService.ListGroups()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to list election groups"))
	}

	apiGroups := make([]api.ElectionGroup, len(groups))
	for i, group := range groups {
		apiGroups[i] = electionGroupToAPI(group)
	}

	return api.GetElectionGroups200JSONResponse{
		Groups: &apiGroups,
	}.VisitGetElectionGroupsResponse(c.Response())
}

func (s *ServerHandler) PostElectionGroups(c echo.Context) error {
	var req api.CreateElectionGroupRequest
	if err := c.Bind(&req); err != nil {
		return api.PostElectionGroups400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostElectionGroupsResponse(c.Response())
	}

	if req.Title == "" {
		return api.PostElectionGroups400JSONResponse(apiError("invalid_request", "Title is required")).
			VisitPostElectionGroupsResponse(c.Response())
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

	group, err := s.electionGroupService.CreateGroup(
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
			return api.PostElectionGroups400JSONResponse(apiError("invalid_group", "One of the selected groups does not exist")).
				VisitPostElectionGroupsResponse(c.Response())
		}
		if errors.Is(err, services.ErrInvalidSchedule) {
			return api.PostElectionGroups400JSONResponse(apiError("invalid_schedule", "The closing date must be after the opening date")).
				VisitPostElectionGroupsResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to create election group"))
	}

	return api.PostElectionGroups201JSONResponse(electionGroupToAPI(group)).
		VisitPostElectionGroupsResponse(c.Response())
}

func (s *ServerHandler) GetElectionGroup(c echo.Context, groupUuid types.UUID) error {
	group, err := s.electionGroupService.GetGroup(uuid.UUID(groupUuid))
	if err != nil {
		if errors.Is(err, services.ErrElectionGroupNotFound) {
			return api.GetElectionGroup404JSONResponse(apiError("not_found", "Election group not found")).
				VisitGetElectionGroupResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get election group"))
	}

	return api.GetElectionGroup200JSONResponse(electionGroupToAPI(group)).
		VisitGetElectionGroupResponse(c.Response())
}

func (s *ServerHandler) DeleteElectionGroup(c echo.Context, groupUuid types.UUID) error {
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	err = s.electionGroupService.DeleteGroup(uuid.UUID(groupUuid), currentUserUUID, isAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionGroupNotFound):
			return api.DeleteElectionGroup404JSONResponse(apiError("not_found", "Election group not found")).
				VisitDeleteElectionGroupResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.DeleteElectionGroup403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitDeleteElectionGroupResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to delete election group"))
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) PostElectionGroupOpen(c echo.Context, groupUuid types.UUID) error {
	var req api.PostElectionGroupOpenJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apiError("invalid_request", "Failed to parse request body"))
	}

	var isOpen bool
	if req.IsOpen != nil {
		isOpen = *req.IsOpen
	}

	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	group, err := s.electionGroupService.ToggleGroupOpen(uuid.UUID(groupUuid), isOpen, currentUserUUID, isAdmin)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionGroupNotFound):
			return api.PostElectionGroupOpen404JSONResponse(apiError("not_found", "Election group not found")).
				VisitPostElectionGroupOpenResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.PostElectionGroupOpen403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitPostElectionGroupOpenResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to update election group status"))
	}

	return api.PostElectionGroupOpen200JSONResponse(electionGroupToAPI(group)).
		VisitPostElectionGroupOpenResponse(c.Response())
}
