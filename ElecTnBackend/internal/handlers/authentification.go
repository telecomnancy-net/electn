package handlers

import (
	"context"
	"crypto/rand"
	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/auth"
	"elect-tn-backend/internal/models"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
	"golang.org/x/oauth2"
)

// GoogleUserInfo represents the user information from Google API
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

// generateSecureState generates a secure random state token for OAuth
func generateSecureState() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// Auth endpoints
func (s *ServerHandler) GetAuthGoogle(c echo.Context) error {
	// Check if OAuth is configured
	if s.config.OAuthConfig.ClientID == "" {
		return api.GetAuthGoogle500JSONResponse(api.Error{
			Error:   stringPtr("oauth_not_configured"),
			Message: stringPtr("Google OAuth is not configured"),
		}).VisitGetAuthGoogleResponse(c.Response())
	}

	// Generate secure state token
	state, err := generateSecureState()
	if err != nil {
		return api.GetAuthGoogle500JSONResponse(api.Error{
			Error:   stringPtr("state_generation_failed"),
			Message: stringPtr("Failed to generate secure state token"),
		}).VisitGetAuthGoogleResponse(c.Response())
	}

	// Store state and timestamp in session
	session, err := s.sessionStore.GetSession(c)
	if err != nil {
		return api.GetAuthGoogle500JSONResponse(api.Error{
			Error:   stringPtr("session_error"),
			Message: stringPtr("Failed to get session"),
		}).VisitGetAuthGoogleResponse(c.Response())
	}

	session.Values["oauth_state"] = state
	session.Values["oauth_timestamp"] = time.Now().Unix()
	if err := s.sessionStore.SaveSession(c, session); err != nil {
		return api.GetAuthGoogle500JSONResponse(api.Error{
			Error:   stringPtr("session_save_failed"),
			Message: stringPtr("Failed to save session"),
		}).VisitGetAuthGoogleResponse(c.Response())
	}

	// Generate OAuth URL with state
	authURL := s.config.OAuthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
	return c.Redirect(http.StatusFound, authURL)
}

func (s *ServerHandler) GetAuthCallback(c echo.Context, params api.GetAuthCallbackParams) error {
	// Check for OAuth errors from Google
	if params.Error != nil {
		errorMsg := "OAuth authentication failed"
		if params.ErrorDescription != nil {
			errorMsg = fmt.Sprintf("%s: %s", errorMsg, *params.ErrorDescription)
		}
		log.Printf("oauth callback error: %s - %s", *params.Error, errorMsg)
		return api.GetAuthCallback400JSONResponse(api.Error{
			Error:   params.Error,
			Message: &errorMsg,
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Validate required parameters
	if params.Code == "" || params.State == "" {
		return api.GetAuthCallback400JSONResponse(api.Error{
			Error:   stringPtr("invalid_request"),
			Message: stringPtr("Missing required OAuth parameters"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Retrieve session and validate state
	session, err := s.sessionStore.GetSession(c)
	if err != nil {
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("internal_error"),
			Message: stringPtr("Failed to get session"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	storedState, stateExists := session.Values["oauth_state"].(string)
	storedTimestamp, timestampExists := session.Values["oauth_timestamp"].(int64)

	// Clear OAuth data from session
	delete(session.Values, "oauth_state")
	delete(session.Values, "oauth_timestamp")
	_ = s.sessionStore.SaveSession(c, session) // Ignore save error for cleanup

	// Validate state
	if !stateExists || !timestampExists || storedState != params.State {
		return api.GetAuthCallback400JSONResponse(api.Error{
			Error:   stringPtr("invalid_state"),
			Message: stringPtr("Invalid or expired OAuth state"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Check state expiration (default 5 minutes, configurable).
	if time.Since(time.Unix(storedTimestamp, 0)) > s.config.OAuthStateExpiry {
		return api.GetAuthCallback400JSONResponse(api.Error{
			Error:   stringPtr("expired_state"),
			Message: stringPtr("OAuth state has expired"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Bound the outbound calls by the incoming request and a timeout: a slow
	// Google endpoint or a cancelled request must not keep a goroutine alive.
	ctx, cancel := context.WithTimeout(c.Request().Context(), 15*time.Second)
	defer cancel()

	// Exchange authorization code for tokens
	token, err := s.config.OAuthConfig.Exchange(ctx, params.Code)
	if err != nil {
		log.Printf("failed to exchange OAuth code: %v", err)
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("token_exchange_failed"),
			Message: stringPtr("Failed to exchange authorization code for tokens"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Get user info from Google API
	client := s.config.OAuthConfig.Client(ctx, token)
	userInfoResp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		log.Printf("failed to get OAuth user info: %v", err)
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("user_info_failed"),
			Message: stringPtr("Failed to retrieve user information from Google"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}
	defer userInfoResp.Body.Close()

	if userInfoResp.StatusCode != http.StatusOK {
		log.Printf("OAuth user info returned status %d", userInfoResp.StatusCode)
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("user_info_error"),
			Message: stringPtr("User info API returned an error"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Parse user info
	var googleUser GoogleUserInfo
	if err := json.NewDecoder(userInfoResp.Body).Decode(&googleUser); err != nil {
		log.Printf("failed to parse OAuth user info: %v", err)
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("parse_error"),
			Message: stringPtr("Failed to parse user information"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Validate email
	if googleUser.Email == "" || !googleUser.VerifiedEmail {
		return api.GetAuthCallback400JSONResponse(api.Error{
			Error:   stringPtr("invalid_email"),
			Message: stringPtr("Email is required and must be verified"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Create or update user in database
	user, err := s.userService.CreateOrUpdateUser(googleUser.Email, googleUser.Name)
	if err != nil {
		log.Printf("failed to create/update user: %v", err)
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("user_creation_failed"),
			Message: stringPtr("Failed to create or update user"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Set user session
	if err := s.sessionStore.SetUser(c, user.UUID.String(), user.Email, user.Name, user.IsAdmin); err != nil {
		log.Printf("failed to create session: %v", err)
		return api.GetAuthCallback500JSONResponse(api.Error{
			Error:   stringPtr("session_creation_failed"),
			Message: stringPtr("Failed to create user session"),
		}).VisitGetAuthCallbackResponse(c.Response())
	}

	// Send the browser to the frontend: the backend callback only establishes
	// the session and must not be the final page the user lands on.
	return c.Redirect(http.StatusFound, s.config.AppURL)
}

func (s *ServerHandler) PostAuthLogout(c echo.Context) error {
	if err := s.sessionStore.ClearSession(c); err != nil {
		log.Printf("failed to clear session: %v", err)
		return api.PostAuthLogout500JSONResponse(api.Error{
			Error:   stringPtr("session_clear_failed"),
			Message: stringPtr("Failed to clear session"),
		}).VisitPostAuthLogoutResponse(c.Response())
	}

	return api.PostAuthLogout200Response(api.PostAuthLogout200Response{}).
		VisitPostAuthLogoutResponse(c.Response())
}

func (s *ServerHandler) GetAuthMe(c echo.Context) error {
	// The authenticator already loaded the user from the database for this
	// request. Reuse it instead of issuing a second query and re-deriving dates.
	var user *models.User
	if value := c.Get(auth.UserContextKey); value != nil {
		if current, ok := value.(*models.User); ok {
			user = current
		}
	}

	if user == nil {
		// Defensive fallback for callers that did not go through the generated
		// middleware. It fails closed: no user means no identity.
		userIDStr, _, _, _, loggedIn := s.sessionStore.GetUser(c)
		if !loggedIn {
			return api.GetAuthMe401JSONResponse(api.Error{
				Error:   stringPtr("unauthorized"),
				Message: stringPtr("Authentication required"),
			}).VisitGetAuthMeResponse(c.Response())
		}
		userUUID, err := uuid.Parse(userIDStr)
		if err != nil {
			return api.GetAuthMe401JSONResponse(api.Error{
				Error:   stringPtr("unauthorized"),
				Message: stringPtr("Invalid or expired session"),
			}).VisitGetAuthMeResponse(c.Response())
		}
		loaded, err := s.userService.GetUserByUUID(userUUID)
		if err != nil {
			return api.GetAuthMe401JSONResponse(api.Error{
				Error:   stringPtr("unauthorized"),
				Message: stringPtr("Invalid or expired session"),
			}).VisitGetAuthMeResponse(c.Response())
		}
		user = loaded
	}

	uuidVal := types.UUID(user.UUID)
	emailVal := types.Email(user.Email)
	namePtr := user.Name
	isAdmin := user.IsAdmin
	createdAt := user.CreatedAt
	updatedAt := user.UpdatedAt

	return api.GetAuthMe200JSONResponse(api.User{
		Uuid:      &uuidVal,
		Email:     &emailVal,
		Name:      &namePtr,
		IsAdmin:   &isAdmin,
		CreatedAt: &createdAt,
		UpdatedAt: &updatedAt,
	}).VisitGetAuthMeResponse(c.Response())
}
