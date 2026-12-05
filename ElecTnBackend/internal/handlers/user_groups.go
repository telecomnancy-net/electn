package handlers

import (
	"errors"
	"log"
	"net/http"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

// User group endpoints

func (s *ServerHandler) GetUserGroups(c echo.Context) error {
	groups, err := s.userGroupService.ListGroups()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to list user groups"))
	}

	apiGroups := make([]api.UserGroup, len(groups))
	for i, group := range groups {
		apiGroups[i] = userGroupToAPI(group)
	}

	return api.GetUserGroups200JSONResponse{Groups: &apiGroups}.
		VisitGetUserGroupsResponse(c.Response())
}

func (s *ServerHandler) PostUserGroups(c echo.Context) error {
	var req api.PostUserGroupsJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostUserGroups400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostUserGroupsResponse(c.Response())
	}

	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	description := ""
	if req.Description != nil {
		description = *req.Description
	}

	group, err := s.userGroupService.CreateGroup(req.Name, description, currentUserUUID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserGroupNameExists):
			return api.PostUserGroups409JSONResponse(apiError("name_exists", "A group with this name already exists")).
				VisitPostUserGroupsResponse(c.Response())
		}
		var validation *services.ValidationError
		if errors.As(err, &validation) {
			return api.PostUserGroups400JSONResponse(apiError("invalid_request", validation.Message)).
				VisitPostUserGroupsResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to create user group"))
	}

	return api.PostUserGroups201JSONResponse(userGroupToAPI(group)).
		VisitPostUserGroupsResponse(c.Response())
}

func (s *ServerHandler) GetUserGroup(c echo.Context, groupUuid types.UUID) error {
	group, err := s.userGroupService.GetGroup(uuid.UUID(groupUuid))
	if err != nil {
		if errors.Is(err, services.ErrUserGroupNotFound) {
			return api.GetUserGroup404JSONResponse(apiError("not_found", "User group not found")).
				VisitGetUserGroupResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get user group"))
	}

	return api.GetUserGroup200JSONResponse(userGroupToAPI(group)).
		VisitGetUserGroupResponse(c.Response())
}

func (s *ServerHandler) PutUserGroup(c echo.Context, groupUuid types.UUID) error {
	var req api.PutUserGroupJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PutUserGroup400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPutUserGroupResponse(c.Response())
	}

	group, err := s.userGroupService.UpdateGroup(uuid.UUID(groupUuid), req.Name, req.Description)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserGroupNotFound):
			return api.PutUserGroup404JSONResponse(apiError("not_found", "User group not found")).
				VisitPutUserGroupResponse(c.Response())
		case errors.Is(err, services.ErrUserGroupNameExists):
			return api.PutUserGroup409JSONResponse(apiError("name_exists", "A group with this name already exists")).
				VisitPutUserGroupResponse(c.Response())
		}
		var validation *services.ValidationError
		if errors.As(err, &validation) {
			return api.PutUserGroup400JSONResponse(apiError("invalid_request", validation.Message)).
				VisitPutUserGroupResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to update user group"))
	}

	return api.PutUserGroup200JSONResponse(userGroupToAPI(group)).
		VisitPutUserGroupResponse(c.Response())
}

func (s *ServerHandler) DeleteUserGroup(c echo.Context, groupUuid types.UUID) error {
	err := s.userGroupService.DeleteGroup(uuid.UUID(groupUuid))
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserGroupNotFound):
			return api.DeleteUserGroup404JSONResponse(apiError("not_found", "User group not found")).
				VisitDeleteUserGroupResponse(c.Response())
		case errors.Is(err, services.ErrUserGroupInUse):
			return api.DeleteUserGroup409JSONResponse(apiError("group_in_use", "This group is used by an election and cannot be deleted")).
				VisitDeleteUserGroupResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to delete user group"))
	}

	return api.DeleteUserGroup204Response{}.VisitDeleteUserGroupResponse(c.Response())
}

func (s *ServerHandler) GetUserGroupMembers(c echo.Context, groupUuid types.UUID, params api.GetUserGroupMembersParams) error {
	limit := 100
	if params.Limit != nil {
		limit = *params.Limit
	}
	offset := 0
	if params.Offset != nil {
		offset = *params.Offset
	}
	query := ""
	if params.Query != nil {
		query = *params.Query
	}

	members, total, err := s.userGroupService.ListMembers(uuid.UUID(groupUuid), query, limit, offset)
	if err != nil {
		if errors.Is(err, services.ErrUserGroupNotFound) {
			return api.GetUserGroupMembers404JSONResponse(apiError("not_found", "User group not found")).
				VisitGetUserGroupMembersResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to list group members"))
	}

	apiMembers := make([]api.UserGroupMember, len(members))
	for i, member := range members {
		apiMembers[i] = userGroupMemberToAPI(member)
	}

	return api.GetUserGroupMembers200JSONResponse{Members: &apiMembers, Total: &total}.
		VisitGetUserGroupMembersResponse(c.Response())
}

func (s *ServerHandler) PostUserGroupMembers(c echo.Context, groupUuid types.UUID) error {
	var req api.PostUserGroupMembersJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostUserGroupMembers400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostUserGroupMembersResponse(c.Response())
	}

	inputs := make([]services.MemberInput, len(req.Members))
	for i, member := range req.Members {
		input := services.MemberInput{Email: string(member.Email)}
		if member.Name != nil {
			input.Name = *member.Name
		}
		if member.Line != nil {
			input.Line = *member.Line
		}
		inputs[i] = input
	}

	report, err := s.userGroupService.AddMembers(uuid.UUID(groupUuid), inputs)
	if err != nil {
		if errors.Is(err, services.ErrUserGroupNotFound) {
			return api.PostUserGroupMembers404JSONResponse(apiError("not_found", "User group not found")).
				VisitPostUserGroupMembersResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to add group members"))
	}

	return api.PostUserGroupMembers200JSONResponse(importReportToAPI(report)).
		VisitPostUserGroupMembersResponse(c.Response())
}

func (s *ServerHandler) DeleteUserGroupMember(c echo.Context, groupUuid types.UUID, userUuid types.UUID) error {
	err := s.userGroupService.RemoveMember(uuid.UUID(groupUuid), uuid.UUID(userUuid))
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			return api.DeleteUserGroupMember404JSONResponse(apiError("not_found", "Member not found in this group")).
				VisitDeleteUserGroupMemberResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to remove group member"))
	}

	return api.DeleteUserGroupMember204Response{}.VisitDeleteUserGroupMemberResponse(c.Response())
}

func (s *ServerHandler) PostUserGroupsImport(c echo.Context) error {
	var req api.PostUserGroupsImportJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostUserGroupsImport400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostUserGroupsImportResponse(c.Response())
	}

	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var groupUUID *uuid.UUID
	if req.GroupUuid != nil {
		value := uuid.UUID(*req.GroupUuid)
		groupUUID = &value
	}

	name := ""
	if req.Name != nil {
		name = *req.Name
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}

	group, report, err := s.userGroupService.ImportGroup(
		groupUUID,
		name,
		description,
		req.Csv,
		currentUserUUID,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserGroupNotFound):
			return api.PostUserGroupsImport404JSONResponse(apiError("not_found", "User group not found")).
				VisitPostUserGroupsImportResponse(c.Response())
		case errors.Is(err, services.ErrUserGroupNameExists):
			return api.PostUserGroupsImport409JSONResponse(apiError("name_exists", "A group with this name already exists")).
				VisitPostUserGroupsImportResponse(c.Response())
		}
		var validation *services.ValidationError
		if errors.As(err, &validation) {
			return api.PostUserGroupsImport400JSONResponse(apiError("invalid_csv", validation.Message)).
				VisitPostUserGroupsImportResponse(c.Response())
		}
		log.Printf("failed to import user group: %v", err)
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to import user group"))
	}

	response := api.PostUserGroupsImport200JSONResponse{
		Report: importReportPtr(report),
	}
	if group != nil {
		apiGroup := userGroupToAPI(group)
		response.Group = &apiGroup
	}

	return response.VisitPostUserGroupsImportResponse(c.Response())
}

// Account endpoints

func (s *ServerHandler) GetUsers(c echo.Context, params api.GetUsersParams) error {
	limit := 50
	if params.Limit != nil {
		limit = *params.Limit
	}
	offset := 0
	if params.Offset != nil {
		offset = *params.Offset
	}
	query := ""
	if params.Query != nil {
		query = *params.Query
	}

	users, total, err := s.userService.ListUsers(query, limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to list users"))
	}

	apiUsers := make([]api.User, len(users))
	for i, user := range users {
		apiUsers[i] = userToAPI(user)
	}

	return api.GetUsers200JSONResponse{Users: &apiUsers, Total: &total}.
		VisitGetUsersResponse(c.Response())
}

func (s *ServerHandler) PostUsers(c echo.Context) error {
	var req api.PostUsersJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostUsers400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostUsersResponse(c.Response())
	}

	isAdmin := req.IsAdmin != nil && *req.IsAdmin
	name := ""
	if req.Name != nil {
		name = *req.Name
	}

	user, created, err := s.userService.PreRegisterUser(string(req.Email), name, isAdmin)
	if err != nil {
		if errors.Is(err, services.ErrInvalidEmail) {
			return api.PostUsers400JSONResponse(apiError("invalid_email", "Invalid email address")).
				VisitPostUsersResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to create user"))
	}

	apiUser := userToAPI(user)
	return api.PostUsers200JSONResponse{User: &apiUser, Created: &created}.
		VisitPostUsersResponse(c.Response())
}

func (s *ServerHandler) PostUsersImport(c echo.Context) error {
	var req api.PostUsersImportJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostUsersImport400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostUsersImportResponse(c.Response())
	}

	report, err := s.userService.ImportUsersCSV(req.Csv)
	if err != nil {
		var validation *services.ValidationError
		if errors.As(err, &validation) {
			return api.PostUsersImport400JSONResponse(apiError("invalid_csv", validation.Message)).
				VisitPostUsersImportResponse(c.Response())
		}
		log.Printf("failed to import users: %v", err)
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to import users"))
	}

	return api.PostUsersImport200JSONResponse(importReportToAPI(report)).
		VisitPostUsersImportResponse(c.Response())
}

func (s *ServerHandler) GetElectionEligibility(c echo.Context, electionUuid types.UUID) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	eligibility, err := s.electionService.GetEligibility(uuid.UUID(electionUuid), currentUserUUID)
	if err != nil {
		if errors.Is(err, services.ErrElectionNotFound) {
			return api.GetElectionEligibility404JSONResponse(apiError("not_found", "Election not found")).
				VisitGetElectionEligibilityResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to check eligibility"))
	}

	isOpen := eligibility.IsOpen
	voterRestricted := eligibility.VoterRestricted
	candidateRestricted := eligibility.CandidateRestricted
	isVoter := eligibility.IsVoter
	isCandidate := eligibility.IsCandidate
	canVote := eligibility.CanVote
	canCandidacy := eligibility.CanCandidacy

	return api.GetElectionEligibility200JSONResponse{
		IsOpen:              &isOpen,
		VoterRestricted:     &voterRestricted,
		CandidateRestricted: &candidateRestricted,
		IsVoter:             &isVoter,
		IsCandidate:         &isCandidate,
		CanVote:             &canVote,
		CanCandidacy:        &canCandidacy,
	}.VisitGetElectionEligibilityResponse(c.Response())
}

func importReportPtr(report *services.UserImportReport) *api.UserImportReport {
	if report == nil {
		return nil
	}
	converted := importReportToAPI(report)
	return &converted
}
