package handlers

import (
	"net/http"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/auth"
	"elect-tn-backend/internal/models"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

// Helper function to convert string to pointer string
func stringPtr(s string) *string {
	return &s
}

// apiError builds the generated Error payload so every handler returns the same
// shape without repeating pointer boilerplate.
func apiError(code, message string) api.Error {
	return api.Error{
		Error:   stringPtr(code),
		Message: stringPtr(message),
	}
}

// electionToAPI converts an election model to its API representation.
func electionToAPI(election *models.Election) api.Election {
	uuidVal := types.UUID(election.UUID)
	title := election.Title
	description := stringPtr(election.Description)
	isOpen := election.IsOpen
	isLiveResults := election.IsLiveResults
	createdByUUID := types.UUID(election.CreatedByUUID)
	createdAt := election.CreatedAt
	updatedAt := election.UpdatedAt

	response := api.Election{
		Uuid:          &uuidVal,
		Title:         &title,
		Description:   description,
		IsOpen:        &isOpen,
		IsLiveResults: &isLiveResults,
		CreatedByUuid: &createdByUUID,
		CreatedAt:     &createdAt,
		UpdatedAt:     &updatedAt,
	}

	if election.GroupUUID != nil {
		groupUUID := types.UUID(*election.GroupUUID)
		response.GroupUuid = &groupUUID
	}
	if election.Role != "" {
		role := election.Role
		response.Role = &role
	}

	return response
}

// electionGroupToAPI converts an election group model to its API representation.
func electionGroupToAPI(group *models.ElectionGroup) api.ElectionGroup {
	uuidVal := types.UUID(group.UUID)
	title := group.Title
	description := stringPtr(group.Description)
	createdByUUID := types.UUID(group.CreatedByUUID)
	createdAt := group.CreatedAt
	updatedAt := group.UpdatedAt

	elections := make([]api.Election, len(group.Elections))
	for i := range group.Elections {
		elections[i] = electionToAPI(&group.Elections[i])
	}

	return api.ElectionGroup{
		Uuid:          &uuidVal,
		Title:         &title,
		Description:   description,
		CreatedByUuid: &createdByUUID,
		CreatedAt:     &createdAt,
		UpdatedAt:     &updatedAt,
		Elections:     &elections,
	}
}

// electionResultsToAPI converts the service result rows to the generated API
// type. Keeping the conversion here isolates the wire shape from the model.
func electionResultsToAPI(results *models.ElectionResults) api.ElectionResults {
	electionUUID := types.UUID(results.ElectionUUID)
	title := results.ElectionTitle
	totalVotes := int32(results.TotalVotes)

	rows := make([]api.ElectionResult, len(results.Results))
	for i, row := range results.Results {
		candidacyUUID := types.UUID(row.CandidacyUUID)
		candidateName := row.CandidateName
		voteCount := int32(row.VoteCount)
		percentage := float32(row.Percentage)
		rows[i] = api.ElectionResult{
			CandidacyUuid: &candidacyUUID,
			CandidateName: &candidateName,
			VoteCount:     &voteCount,
			Percentage:    &percentage,
		}
	}

	return api.ElectionResults{
		ElectionUuid:  &electionUUID,
		ElectionTitle: &title,
		TotalVotes:    &totalVotes,
		Results:       &rows,
	}
}

// GetUserFromSession retrieves the current user from the session.
// Authentication is already validated by the middleware, so an error here means
// the session is corrupt and the request must be rejected instead of panicking.
func (s *ServerHandler) GetUserFromSession(c echo.Context) (userID uuid.UUID, isAdmin bool, err error) {
	// The authenticator stores the user freshly loaded from the database, so
	// role changes apply immediately instead of using the session snapshot.
	// Fail closed: an authenticated route without this value is a bug, and the
	// old fallback trusted an admin flag that could be stale.
	value := c.Get(auth.UserContextKey)
	user, ok := value.(*models.User)
	if !ok || user == nil {
		return uuid.Nil, false, services.ErrNotAuthenticated
	}

	return user.UUID, user.IsAdmin, nil
}

// unauthorized is returned when the session exists but cannot be trusted.
func unauthorized(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, api.Error{
		Error:   stringPtr("unauthorized"),
		Message: stringPtr("Invalid or expired session"),
	})
}
