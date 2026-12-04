package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"elect-tn-backend/internal/auth"
	"elect-tn-backend/internal/models"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func TestGetUserFromSessionFailsClosedWithoutMiddlewareUser(t *testing.T) {
	handler := &ServerHandler{}
	e := echo.New()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())

	_, _, err := handler.GetUserFromSession(c)
	if !errors.Is(err, services.ErrNotAuthenticated) {
		t.Fatalf("expected ErrNotAuthenticated, got %v", err)
	}
}

func TestGetUserFromSessionUsesReloadedUser(t *testing.T) {
	handler := &ServerHandler{}
	e := echo.New()
	c := e.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())

	user := &models.User{UUID: uuid.New(), IsAdmin: true}
	c.Set(auth.UserContextKey, user)

	userID, isAdmin, err := handler.GetUserFromSession(c)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if userID != user.UUID || !isAdmin {
		t.Fatalf("unexpected identity: %s admin=%v", userID, isAdmin)
	}
}

func TestElectionResultsToAPIMapsRows(t *testing.T) {
	electionUUID := uuid.New()
	candidacyUUID := uuid.New()

	got := electionResultsToAPI(&models.ElectionResults{
		ElectionUUID:  electionUUID,
		ElectionTitle: "Best club",
		TotalVotes:    7,
		Results: []models.ElectionResultRow{{
			CandidacyUUID: candidacyUUID,
			CandidateName: "Ada",
			VoteCount:     7,
			Percentage:    100,
		}},
	})

	if got.ElectionUuid == nil || uuid.UUID(*got.ElectionUuid) != electionUUID {
		t.Fatalf("unexpected election uuid: %+v", got.ElectionUuid)
	}
	if got.TotalVotes == nil || *got.TotalVotes != 7 {
		t.Fatalf("unexpected total votes: %+v", got.TotalVotes)
	}
	if got.Results == nil || len(*got.Results) != 1 {
		t.Fatalf("unexpected rows: %+v", got.Results)
	}
	row := (*got.Results)[0]
	if row.CandidacyUuid == nil || uuid.UUID(*row.CandidacyUuid) != candidacyUUID {
		t.Fatalf("unexpected candidacy uuid: %+v", row.CandidacyUuid)
	}
	if row.CandidateName == nil || *row.CandidateName != "Ada" {
		t.Fatalf("unexpected candidate name: %+v", row.CandidateName)
	}
	if row.VoteCount == nil || *row.VoteCount != 7 {
		t.Fatalf("unexpected vote count: %+v", row.VoteCount)
	}
}
