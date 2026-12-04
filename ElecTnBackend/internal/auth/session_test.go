package auth

import (
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

func TestSessionRoundTripsAndIsEncrypted(t *testing.T) {
	const secret = "test-secret"
	store := NewSessionStore(secret, "development")
	userID := uuid.New()

	e := echo.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)
	if err := store.SetUser(c, userID.String(), "user@example.com", "User", true); err != nil {
		t.Fatalf("set user in session: %v", err)
	}

	cookie := rec.Header().Get("Set-Cookie")
	if cookie == "" {
		t.Fatal("session cookie was not written")
	}
	if strings.Contains(cookie, "user@example.com") {
		t.Fatal("session cookie leaks the user email")
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", cookie)
	readCtx := e.NewContext(req, httptest.NewRecorder())

	gotID, email, name, isAdmin, loggedIn := store.GetUser(readCtx)
	if !loggedIn || gotID != userID.String() || email != "user@example.com" || name != "User" || !isAdmin {
		t.Fatalf("unexpected session contents: id=%q email=%q name=%q admin=%v loggedIn=%v",
			gotID, email, name, isAdmin, loggedIn)
	}

	// A store holding only the signing key must not be able to decode the
	// payload: this is what the encryption key adds. Use a fresh request,
	// because gorilla/sessions caches decoded sessions per request.
	authKey := sha256.Sum256([]byte("session-auth:" + secret))
	signedOnly := sessions.NewCookieStore(authKey[:])
	signedReq := httptest.NewRequest(http.MethodGet, "/", nil)
	signedReq.Header.Set("Cookie", cookie)
	if _, err := signedOnly.Get(signedReq, SessionName); err == nil {
		t.Fatal("session payload was readable without the encryption key")
	}
}

// TestLegacyCookieDoesNotBlockLogin covers cookies signed before session
// encryption was enabled (or with a rotated SESSION_SECRET): decoding fails,
// but the user must still be able to start a new login.
func TestLegacyCookieDoesNotBlockLogin(t *testing.T) {
	legacyStore := sessions.NewCookieStore([]byte("test-secret"))

	e := echo.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)

	session, err := legacyStore.New(c.Request(), SessionName)
	if err != nil {
		t.Fatalf("create legacy session: %v", err)
	}
	session.Values[UserIDKey] = uuid.NewString()
	session.Values[EmailKey] = "legacy@example.com"
	if err := session.Save(c.Request(), rec); err != nil {
		t.Fatalf("save legacy session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", rec.Header().Get("Set-Cookie"))
	readCtx := e.NewContext(req, httptest.NewRecorder())

	store := NewSessionStore("test-secret", "development")
	if _, err := store.GetSession(readCtx); err != nil {
		t.Fatalf("undecodable cookie must not fail the request, got: %v", err)
	}
	if _, _, _, _, loggedIn := store.GetUser(readCtx); loggedIn {
		t.Fatal("legacy cookie must be treated as logged out")
	}
}

func TestSessionRejectsTamperedCookie(t *testing.T) {
	store := NewSessionStore("test-secret", "development")
	userID := uuid.New()

	e := echo.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)
	if err := store.SetUser(c, userID.String(), "user@example.com", "User", false); err != nil {
		t.Fatalf("set user in session: %v", err)
	}

	cookie := rec.Header().Get("Set-Cookie")
	tampered := strings.Replace(cookie, "election-session=", "election-session=x", 1)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", tampered)
	readCtx := e.NewContext(req, httptest.NewRecorder())

	if _, _, _, _, loggedIn := store.GetUser(readCtx); loggedIn {
		t.Fatal("tampered session cookie was accepted")
	}
}
