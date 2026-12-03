package auth

import (
	"crypto/sha256"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

// defaultSessionMaxAge is used when the caller does not provide an explicit
// duration. Applications should pass a shorter value: sessions are stateless,
// so a stolen cookie cannot be revoked before it expires.
const defaultSessionMaxAge = 86400 * 7 // 7 days

const (
	SessionName = "election-session"
	UserIDKey   = "user_id"
	AdminKey    = "is_admin"
	EmailKey    = "email"
	NameKey     = "name"
)

// SessionStore manages user sessions
type SessionStore struct {
	store sessions.Store
}

// NewSessionStore creates a new session store. maxAge is optional and
// expressed in seconds; when omitted, a conservative 7-day default is used.
func NewSessionStore(sessionSecret string, appMode string, maxAge ...int) *SessionStore {
	sessionMaxAge := defaultSessionMaxAge
	if len(maxAge) > 0 && maxAge[0] > 0 {
		sessionMaxAge = maxAge[0]
	}
	// gorilla/sessions signs cookies with the first key and encrypts them when
	// a second key is provided. Both keys are derived from SESSION_SECRET with
	// domain separation, so the session payload (email, name) is not readable
	// by the client even though it is stored in the cookie.
	authKey := sha256.Sum256([]byte("session-auth:" + sessionSecret))
	encryptionKey := sha256.Sum256([]byte("session-encryption:" + sessionSecret))
	store := sessions.NewCookieStore(authKey[:], encryptionKey[:])

	// Configure session options
	secure := appMode == "production" // Only secure in production
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   sessionMaxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}

	return &SessionStore{store: store}
}

// GetSession retrieves the current session.
//
// A cookie that cannot be decoded (secret rotated, cookie issued before session
// encryption was enabled, or tampering) is treated as an anonymous session
// instead of an error: gorilla/sessions still returns a fresh session object,
// which is overwritten on the next save. Returning the error instead would
// make every login attempt fail with "Failed to get session" until the user
// manually cleared their cookies.
func (s *SessionStore) GetSession(c echo.Context) (*sessions.Session, error) {
	session, err := s.store.Get(c.Request(), SessionName)
	if err != nil {
		if session == nil {
			return nil, err
		}
		return session, nil
	}
	return session, nil
}

// SaveSession saves the session to the response
func (s *SessionStore) SaveSession(c echo.Context, session *sessions.Session) error {
	req := c.Request()
	resp := c.Response()
	return session.Save(req, resp)
}

// SetUser sets user information in the session
func (s *SessionStore) SetUser(c echo.Context, userID string, email, name string, isAdmin bool) error {
	session, err := s.GetSession(c)
	if err != nil {
		return err
	}

	session.Values[UserIDKey] = userID
	session.Values[EmailKey] = email
	session.Values[NameKey] = name
	session.Values[AdminKey] = isAdmin

	return s.SaveSession(c, session)
}

// GetUser retrieves user information from the session
func (s *SessionStore) GetUser(c echo.Context) (userID string, email, name string, isAdmin bool, loggedIn bool) {
	session, err := s.GetSession(c)
	if err != nil {
		return
	}

	userIDInterface, exists := session.Values[UserIDKey]
	if !exists {
		return
	}

	userID, ok := userIDInterface.(string)
	if !ok {
		return
	}

	email, _ = session.Values[EmailKey].(string)
	name, _ = session.Values[NameKey].(string)
	isAdmin, _ = session.Values[AdminKey].(bool)
	loggedIn = true
	return
}

// ClearSession clears the user session (logout)
func (s *SessionStore) ClearSession(c echo.Context) error {
	session, err := s.GetSession(c)
	if err != nil {
		return err
	}

	// Clear all session values
	for key := range session.Values {
		delete(session.Values, key)
	}

	// Set max age to -1 to delete the cookie
	session.Options.MaxAge = -1

	return s.SaveSession(c, session)
}
