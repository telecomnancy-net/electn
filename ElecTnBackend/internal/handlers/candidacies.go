package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

// PostElectionManualCandidacy adds an entity candidate on behalf of the
// organiser. The OpenAPI middleware only requires a session: the service also
// accepts the election creator, not just admins.
func (s *ServerHandler) PostElectionManualCandidacy(c echo.Context, electionUuid types.UUID) error {
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var req api.PostElectionManualCandidacyJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostElectionManualCandidacy400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPostElectionManualCandidacyResponse(c.Response())
	}

	message := ""
	if req.Message != nil {
		message = strings.TrimSpace(*req.Message)
	}
	if len([]rune(message)) > 500 {
		return api.PostElectionManualCandidacy400JSONResponse(
			apiError("invalid_request", "Le message ne doit pas dépasser 500 caractères"),
		).VisitPostElectionManualCandidacyResponse(c.Response())
	}

	var logo *services.CandidacyLogoInput
	if req.Logo != nil {
		logo = &services.CandidacyLogoInput{Data: req.Logo.Data}
		if req.Logo.ContentType != nil {
			logo.ContentType = *req.Logo.ContentType
		}
	}

	candidacy, err := s.candidacyService.AddManualCandidacy(
		uuid.UUID(electionUuid),
		currentUserUUID,
		isAdmin,
		req.Name,
		message,
		logo,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound):
			return api.PostElectionManualCandidacy404JSONResponse(apiError("not_found", "Election not found")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.PostElectionManualCandidacy403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrManualCandidaciesDisabled):
			return api.PostElectionManualCandidacy400JSONResponse(apiError("manual_candidacies_disabled", "Cette élection n'utilise pas de candidats désignés par l'organisateur")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyClosed):
			return api.PostElectionManualCandidacy409JSONResponse(apiError("election_open", "Les candidats ne peuvent plus être modifiés une fois le scrutin ouvert")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyNameExists):
			return api.PostElectionManualCandidacy409JSONResponse(apiError("candidacy_name_exists", "Un candidat porte déjà ce nom")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrInvalidCandidacyName):
			return api.PostElectionManualCandidacy400JSONResponse(apiError("invalid_name", "Le nom du candidat est obligatoire et limité à 255 caractères")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyLogoTooLarge):
			return api.PostElectionManualCandidacy400JSONResponse(apiError("logo_too_large", "Le logo ne doit pas dépasser 256 Ko")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyLogoInvalid):
			return api.PostElectionManualCandidacy400JSONResponse(apiError("invalid_logo", "Le logo doit être une image PNG, JPEG ou WebP de 2048 px maximum")).
				VisitPostElectionManualCandidacyResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to create candidacy"))
	}

	created, err := s.candidacyService.GetCandidacyWithUser(candidacy.UUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to load candidacy"))
	}

	return api.PostElectionManualCandidacy201JSONResponse(candidacyWithUserToAPI(created)).
		VisitPostElectionManualCandidacyResponse(c.Response())
}

// PatchOwnElectionCandidacy updates the current user's profession de foi while
// the election is still in its candidacy phase.
func (s *ServerHandler) PatchOwnElectionCandidacy(c echo.Context, electionUuid types.UUID) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var req api.PatchOwnElectionCandidacyJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PatchOwnElectionCandidacy400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPatchOwnElectionCandidacyResponse(c.Response())
	}

	message := strings.TrimSpace(req.Message)
	if len([]rune(message)) > 500 {
		return api.PatchOwnElectionCandidacy400JSONResponse(
			apiError("invalid_request", "Le message ne doit pas dépasser 500 caractères"),
		).VisitPatchOwnElectionCandidacyResponse(c.Response())
	}

	candidacy, err := s.candidacyService.UpdateUserCandidacyMessage(
		uuid.UUID(electionUuid),
		currentUserUUID,
		message,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound), errors.Is(err, services.ErrCandidacyNotFound):
			return api.PatchOwnElectionCandidacy404JSONResponse(apiError("not_found", "Election or candidacy not found")).
				VisitPatchOwnElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyClosed):
			return api.PatchOwnElectionCandidacy409JSONResponse(apiError("election_open", "Les candidatures ne peuvent plus être modifiées une fois le scrutin ouvert")).
				VisitPatchOwnElectionCandidacyResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to update candidacy"))
	}

	updated, err := s.candidacyService.GetCandidacyWithUser(candidacy.UUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to load candidacy"))
	}

	return api.PatchOwnElectionCandidacy200JSONResponse(candidacyWithUserToAPI(updated)).
		VisitPatchOwnElectionCandidacyResponse(c.Response())
}

// DeleteOwnElectionCandidacy withdraws the current user's candidacy.
func (s *ServerHandler) DeleteOwnElectionCandidacy(c echo.Context, electionUuid types.UUID) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	err = s.candidacyService.WithdrawUserCandidacy(uuid.UUID(electionUuid), currentUserUUID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound), errors.Is(err, services.ErrCandidacyNotFound):
			return api.DeleteOwnElectionCandidacy404JSONResponse(apiError("not_found", "Election or candidacy not found")).
				VisitDeleteOwnElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrWithdrawClosed):
			return api.DeleteOwnElectionCandidacy409JSONResponse(apiError("election_open", "Les candidatures ne peuvent plus être modifiées une fois le scrutin ouvert")).
				VisitDeleteOwnElectionCandidacyResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to withdraw candidacy"))
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) DeleteElectionCandidacy(c echo.Context, electionUuid types.UUID, candidacyUuid types.UUID) error {
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	err = s.candidacyService.RemoveManualCandidacy(
		uuid.UUID(electionUuid),
		uuid.UUID(candidacyUuid),
		currentUserUUID,
		isAdmin,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound), errors.Is(err, services.ErrCandidacyNotFound):
			return api.DeleteElectionCandidacy404JSONResponse(apiError("not_found", "Election or candidacy not found")).
				VisitDeleteElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.DeleteElectionCandidacy403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitDeleteElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrManualCandidaciesDisabled):
			return api.DeleteElectionCandidacy400JSONResponse(apiError("manual_candidacies_disabled", "Cette élection n'utilise pas de candidats désignés par l'organisateur")).
				VisitDeleteElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyNotManual):
			return api.DeleteElectionCandidacy400JSONResponse(apiError("not_manual", "Seuls les candidats désignés par l'organisateur peuvent être supprimés ici")).
				VisitDeleteElectionCandidacyResponse(c.Response())
		case errors.Is(err, services.ErrWithdrawClosed):
			return api.DeleteElectionCandidacy409JSONResponse(apiError("election_open", "Les candidats ne peuvent plus être modifiés une fois le scrutin ouvert")).
				VisitDeleteElectionCandidacyResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to delete candidacy"))
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) PutCandidacyLogo(c echo.Context, electionUuid types.UUID, candidacyUuid types.UUID) error {
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var req api.PutCandidacyLogoJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PutCandidacyLogo400JSONResponse(apiError("invalid_request", "Failed to parse request body")).
			VisitPutCandidacyLogoResponse(c.Response())
	}

	input := services.CandidacyLogoInput{Data: req.Data}
	if req.ContentType != nil {
		input.ContentType = *req.ContentType
	}

	err = s.candidacyService.SetCandidacyLogo(
		uuid.UUID(electionUuid),
		uuid.UUID(candidacyUuid),
		currentUserUUID,
		isAdmin,
		input,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound), errors.Is(err, services.ErrCandidacyNotFound):
			return api.PutCandidacyLogo404JSONResponse(apiError("not_found", "Election or candidacy not found")).
				VisitPutCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.PutCandidacyLogo403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitPutCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrManualCandidaciesDisabled):
			return api.PutCandidacyLogo400JSONResponse(apiError("manual_candidacies_disabled", "Cette élection n'utilise pas de candidats désignés par l'organisateur")).
				VisitPutCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyNotManual):
			return api.PutCandidacyLogo400JSONResponse(apiError("not_manual", "Seuls les candidats désignés par l'organisateur peuvent avoir un logo")).
				VisitPutCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyLogoTooLarge):
			return api.PutCandidacyLogo400JSONResponse(apiError("logo_too_large", "Le logo ne doit pas dépasser 256 Ko")).
				VisitPutCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyLogoInvalid):
			return api.PutCandidacyLogo400JSONResponse(apiError("invalid_logo", "Le logo doit être une image PNG, JPEG ou WebP de 2048 px maximum")).
				VisitPutCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrWithdrawClosed):
			return api.PutCandidacyLogo409JSONResponse(apiError("election_open", "Les candidats ne peuvent plus être modifiés une fois le scrutin ouvert")).
				VisitPutCandidacyLogoResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to store candidacy logo"))
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) DeleteCandidacyLogo(c echo.Context, electionUuid types.UUID, candidacyUuid types.UUID) error {
	currentUserUUID, isAdmin, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	err = s.candidacyService.DeleteCandidacyLogo(
		uuid.UUID(electionUuid),
		uuid.UUID(candidacyUuid),
		currentUserUUID,
		isAdmin,
	)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrElectionNotFound), errors.Is(err, services.ErrCandidacyNotFound), errors.Is(err, services.ErrCandidacyLogoNotFound):
			return api.DeleteCandidacyLogo404JSONResponse(apiError("not_found", "Election, candidacy or logo not found")).
				VisitDeleteCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrForbidden):
			return api.DeleteCandidacyLogo403JSONResponse(apiError("forbidden", "Admin or creator access required")).
				VisitDeleteCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrManualCandidaciesDisabled):
			return api.DeleteCandidacyLogo400JSONResponse(apiError("manual_candidacies_disabled", "Cette élection n'utilise pas de candidats désignés par l'organisateur")).
				VisitDeleteCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrCandidacyNotManual):
			return api.DeleteCandidacyLogo400JSONResponse(apiError("not_manual", "Seuls les candidats désignés par l'organisateur peuvent avoir un logo")).
				VisitDeleteCandidacyLogoResponse(c.Response())
		case errors.Is(err, services.ErrWithdrawClosed):
			return api.DeleteCandidacyLogo409JSONResponse(apiError("election_open", "Les candidats ne peuvent plus être modifiés une fois le scrutin ouvert")).
				VisitDeleteCandidacyLogoResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to delete candidacy logo"))
	}

	return c.NoContent(http.StatusNoContent)
}

func (s *ServerHandler) GetCandidacyLogo(c echo.Context, candidacyUuid types.UUID, params api.GetCandidacyLogoParams) error {
	logo, err := s.candidacyService.GetCandidacyLogo(uuid.UUID(candidacyUuid))
	if err != nil {
		if errors.Is(err, services.ErrCandidacyNotFound) || errors.Is(err, services.ErrCandidacyLogoNotFound) {
			return api.GetCandidacyLogo404JSONResponse(apiError("not_found", "Candidacy or logo not found")).
				VisitGetCandidacyLogoResponse(c.Response())
		}
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Failed to get candidacy logo"))
	}

	c.Response().Header().Set("Content-Type", logo.ContentType)
	c.Response().Header().Set("Content-Length", strconv.Itoa(len(logo.Data)))
	c.Response().Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Response().WriteHeader(http.StatusOK)
	_, err = c.Response().Write(logo.Data)
	return err
}
