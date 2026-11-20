package handlers

import (
	"fmt"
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

// Helper function to convert bool to pointer bool
func boolPtr(b bool) *bool {
	return &b
}

// Helper function to convert int to pointer int32
func int32Ptr(i int32) *int32 {
	return &i
}

// Helper function to convert float32 to pointer float32
func float32Ptr(f float32) *float32 {
	return &f
}

// Helper function to convert UUID to types.UUID
func typesUUID(uuid uuid.UUID) types.UUID {
	return types.UUID(uuid)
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

// GetUserFromSession retrieves the current user from the session.
// Authentication is already validated by the middleware, so an error here means
// the session is corrupt and the request must be rejected instead of panicking.
func (s *ServerHandler) GetUserFromSession(c echo.Context) (userID uuid.UUID, isAdmin bool, err error) {
	// The authenticator stores the user freshly loaded from the database, so
	// role changes apply immediately instead of using the session snapshot.
	if value := c.Get(auth.UserContextKey); value != nil {
		if user, ok := value.(*models.User); ok {
			return user.UUID, user.IsAdmin, nil
		}
	}

	userIDStr, _, _, isAdmin, loggedIn := s.sessionStore.GetUser(c)
	if !loggedIn {
		return uuid.Nil, false, services.ErrNotAuthenticated
	}

	userID, err = uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("invalid user id in session: %w", err)
	}

	return userID, isAdmin, nil
}

// unauthorized is returned when the session exists but cannot be trusted.
func unauthorized(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, api.Error{
		Error:   stringPtr("unauthorized"),
		Message: stringPtr("Invalid or expired session"),
	})
}
