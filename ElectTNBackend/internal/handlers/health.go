package handlers

import (
	"net/http"
	"time"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/database"

	"github.com/labstack/echo/v4"
)

// Health check endpoint. It also pings the database so orchestrators stop
// routing traffic to an instance that lost its database connection.
func (s *ServerHandler) GetHealth(c echo.Context) error {
	now := time.Now()

	if s.db != nil {
		if err := database.Ping(s.db); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]interface{}{
				"status":    "unhealthy",
				"timestamp": now,
			})
		}
	}

	status := "healthy"
	return api.GetHealth200JSONResponse{
		Status:    &status,
		Timestamp: &now,
	}.VisitGetHealthResponse(c.Response())
}
