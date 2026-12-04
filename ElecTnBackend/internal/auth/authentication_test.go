package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type fakeUserStore struct {
	user *models.User
	err  error
}

func (f fakeUserStore) GetUserByUUID(uuid.UUID) (*models.User, error) {
	return f.user, f.err
}

// sessionContext returns an echo context carrying a signed session for userID.
func sessionContext(t *testing.T, store *SessionStore, userID uuid.UUID, sessionIsAdmin bool) echo.Context {
	t.Helper()

	e := echo.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)
	if err := store.SetUser(c, userID.String(), "user@example.com", "User", sessionIsAdmin); err != nil {
		t.Fatalf("set user in session: %v", err)
	}

	cookie := rec.Header().Get("Set-Cookie")
	if cookie == "" {
		t.Fatal("session cookie was not written")
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", cookie)
	return e.NewContext(req, httptest.NewRecorder())
}

func TestAuthenticateReloadsRoleFromDatabase(t *testing.T) {
	store := NewSessionStore("test-secret", "development")
	userID := uuid.New()

	// The session still says admin, but the database says the user was demoted.
	c := sessionContext(t, store, userID, true)
	authenticator := NewSessionAuthenticator(store, fakeUserStore{
		user: &models.User{UUID: userID, Email: "user@example.com", IsAdmin: false},
	})

	if err := authenticator.authenticate(c, []string{"admin"}); err == nil {
		t.Fatal("expected admin access to be denied for a demoted user")
	}
}

func TestAuthenticateAllowsCurrentAdmin(t *testing.T) {
	store := NewSessionStore("test-secret", "development")
	userID := uuid.New()

	c := sessionContext(t, store, userID, false)
	authenticator := NewSessionAuthenticator(store, fakeUserStore{
		user: &models.User{UUID: userID, Email: "user@example.com", IsAdmin: true},
	})

	if err := authenticator.authenticate(c, []string{"admin"}); err != nil {
		t.Fatalf("expected admin access, got %v", err)
	}

	value := c.Get(UserContextKey)
	user, ok := value.(*models.User)
	if !ok || user.UUID != userID {
		t.Fatalf("expected authenticated user in context, got %#v", value)
	}
}

func TestAuthenticateRejectsDeletedUser(t *testing.T) {
	store := NewSessionStore("test-secret", "development")
	userID := uuid.New()

	c := sessionContext(t, store, userID, false)
	authenticator := NewSessionAuthenticator(store, fakeUserStore{
		err: errors.New("user not found"),
	})

	if err := authenticator.authenticate(c, nil); err == nil {
		t.Fatal("expected a deleted user to be rejected")
	}
}

func TestAuthenticateAllowsRegularUser(t *testing.T) {
	store := NewSessionStore("test-secret", "development")
	userID := uuid.New()

	c := sessionContext(t, store, userID, false)
	authenticator := NewSessionAuthenticator(store, fakeUserStore{
		user: &models.User{UUID: userID, Email: "user@example.com", IsAdmin: false},
	})

	if err := authenticator.authenticate(c, nil); err != nil {
		t.Fatalf("expected regular user to be authenticated, got %v", err)
	}
}
