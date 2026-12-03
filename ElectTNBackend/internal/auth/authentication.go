package auth

import (
	"context"
	"fmt"

	"elect-tn-backend/internal/models"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	middleware "github.com/oapi-codegen/echo-middleware"
)

// UserContextKey is where the authenticated user is stored on the echo context,
// so handlers can read the role that was just loaded from the database.
const UserContextKey = "authenticated_user"

// UserStore is the lookup needed to validate a session against the database.
// *services.UserService satisfies this interface.
type UserStore interface {
	GetUserByUUID(uuid.UUID) (*models.User, error)
}

// SessionAuthenticator provides session-based authentication for oapi-codegen
type SessionAuthenticator struct {
	sessionStore *SessionStore
	users        UserStore
}

// NewSessionAuthenticator creates a new session authenticator
func NewSessionAuthenticator(sessionStore *SessionStore, users UserStore) *SessionAuthenticator {
	return &SessionAuthenticator{
		sessionStore: sessionStore,
		users:        users,
	}
}

// NewAuthenticator creates the oapi-codegen authentication function
func NewAuthenticator(sessionStore *SessionStore, users UserStore) openapi3filter.AuthenticationFunc {
	authenticator := NewSessionAuthenticator(sessionStore, users)
	return authenticator.Authenticate
}

// Authenticate validates sessions and checks security requirements.
// This function is called during the oapi-codegen validation phase,
// AFTER oapi-codegen wrappers set context values but BEFORE handlers are called.
func (a *SessionAuthenticator) Authenticate(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
	// Only handle our security schemes
	if input.SecuritySchemeName != "SessionAuth" && input.SecuritySchemeName != "AdminAuth" {
		return fmt.Errorf("unsupported security scheme: %s", input.SecuritySchemeName)
	}

	// Get Echo context to access sessions
	eCtx := middleware.GetEchoContext(ctx)
	if eCtx == nil {
		return fmt.Errorf("echo context not found")
	}

	return a.authenticate(eCtx, input.Scopes)
}

// authenticate validates the session and reloads the user from the database so
// deleted accounts and role changes take effect immediately, instead of living
// until the session cookie expires.
func (a *SessionAuthenticator) authenticate(c echo.Context, scopes []string) error {
	userIDStr, _, _, _, loggedIn := a.sessionStore.GetUser(c)
	if !loggedIn {
		return fmt.Errorf("user not authenticated")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid session user id: %w", err)
	}

	user, err := a.users.GetUserByUUID(userID)
	if err != nil {
		return fmt.Errorf("user not authenticated: %w", err)
	}

	if len(scopes) > 0 && scopes[0] == "admin" && !user.IsAdmin {
		return fmt.Errorf("admin access required")
	}

	c.Set(UserContextKey, user)
	return nil
}
