package handlers

import (
	"net/http"

	"elect-tn-backend/internal/api"

	"github.com/labstack/echo/v4"
)

// GetBallot returns the open club elections the current user can vote in.
func (s *ServerHandler) GetBallot(c echo.Context) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	ballot, err := s.electionService.GetBallot(currentUserUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get ballot"))
	}

	return api.GetBallot200JSONResponse(ballotToAPI(ballot)).
		VisitGetBallotResponse(c.Response())
}
