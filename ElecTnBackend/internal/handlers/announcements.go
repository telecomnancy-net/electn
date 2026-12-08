package handlers

import (
	"errors"
	"net/http"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/models"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/runtime/types"
)

func announcementCampaignToAPI(campaign *models.EmailCampaign) api.AnnouncementCampaign {
	campaignUUID := types.UUID(campaign.UUID)
	createdByUUID := types.UUID(campaign.CreatedByUUID)
	subject := campaign.Subject
	intro := campaign.Intro
	status := campaign.Status
	totalRecipients := campaign.TotalRecipients
	sentCount := campaign.SentCount
	failedCount := campaign.FailedCount
	lastError := campaign.LastError
	createdAt := campaign.CreatedAt

	return api.AnnouncementCampaign{
		Uuid:            &campaignUUID,
		Subject:         &subject,
		Intro:           &intro,
		CreatedByUuid:   &createdByUUID,
		Status:          &status,
		TotalRecipients: &totalRecipients,
		SentCount:       &sentCount,
		FailedCount:     &failedCount,
		LastError:       &lastError,
		CreatedAt:       &createdAt,
		StartedAt:       campaign.StartedAt,
		FinishedAt:      campaign.FinishedAt,
	}
}

func announcementRequestFromAPI(req *api.AnnouncementRequest) services.AnnouncementRequest {
	if req == nil {
		return services.AnnouncementRequest{}
	}
	elections := make([]uuid.UUID, len(req.ElectionUuids))
	for i, electionUUID := range req.ElectionUuids {
		elections[i] = uuid.UUID(electionUUID)
	}
	intro := ""
	if req.Intro != nil {
		intro = *req.Intro
	}
	return services.AnnouncementRequest{
		Subject:       req.Subject,
		Intro:         intro,
		ElectionUUIDs: elections,
	}
}

func announcementError(c echo.Context, err error, visit func(int, api.Error) error) error {
	var validationErr *services.ValidationError
	switch {
	case errors.As(err, &validationErr):
		return visit(http.StatusBadRequest, apiError("invalid_request", validationErr.Message))
	case errors.Is(err, services.ErrElectionNotFound):
		return visit(http.StatusBadRequest, apiError("invalid_election", "Une élection sélectionnée est introuvable"))
	case errors.Is(err, services.ErrElectionNotAnnounceable):
		return visit(http.StatusBadRequest, apiError("election_not_announceable", "Une élection sélectionnée n'est ni ouverte aux votes ni aux candidatures"))
	case errors.Is(err, services.ErrNoAnnouncementRecipients):
		return visit(http.StatusBadRequest, apiError("no_recipients", "Aucun utilisateur n'est éligible aux élections sélectionnées"))
	case errors.Is(err, services.ErrCampaignInProgress):
		return visit(http.StatusConflict, apiError("campaign_in_progress", "Une campagne d'email est déjà en cours"))
	case errors.Is(err, services.ErrCampaignNotFound):
		return visit(http.StatusNotFound, apiError("not_found", "Campagne introuvable"))
	case errors.Is(err, services.ErrNothingToRetry):
		return visit(http.StatusConflict, apiError("nothing_to_retry", "Cette campagne n'a aucun destinataire en échec"))
	default:
		return visit(http.StatusInternalServerError, apiError("internal_error", "Erreur interne lors du traitement de la campagne"))
	}
}

func (s *ServerHandler) GetAnnouncements(c echo.Context, params api.GetAnnouncementsParams) error {
	limit, offset := 20, 0
	if params.Limit != nil {
		limit = *params.Limit
	}
	if params.Offset != nil {
		offset = *params.Offset
	}

	campaigns, total, err := s.announcementService.ListCampaigns(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, apiError("internal_error", "Impossible de lister les campagnes"))
	}

	items := make([]api.AnnouncementCampaign, len(campaigns))
	for i, campaign := range campaigns {
		items[i] = announcementCampaignToAPI(campaign)
	}
	return api.GetAnnouncements200JSONResponse{
		Campaigns: &items,
		Total:     &total,
	}.VisitGetAnnouncementsResponse(c.Response())
}

func (s *ServerHandler) PostAnnouncements(c echo.Context) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var req api.PostAnnouncementsJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostAnnouncements400JSONResponse(apiError("invalid_request", "Impossible de lire la requête")).
			VisitPostAnnouncementsResponse(c.Response())
	}

	campaign, err := s.announcementService.CreateAnnouncement(announcementRequestFromAPI(&req), currentUserUUID)
	if err != nil {
		return announcementError(c, err, func(status int, payload api.Error) error {
			switch status {
			case http.StatusBadRequest:
				return api.PostAnnouncements400JSONResponse(payload).VisitPostAnnouncementsResponse(c.Response())
			case http.StatusConflict:
				return api.PostAnnouncements409JSONResponse(payload).VisitPostAnnouncementsResponse(c.Response())
			default:
				return c.JSON(status, payload)
			}
		})
	}

	return api.PostAnnouncements202JSONResponse(announcementCampaignToAPI(campaign)).
		VisitPostAnnouncementsResponse(c.Response())
}

func (s *ServerHandler) PostAnnouncementsPreview(c echo.Context) error {
	currentUserUUID, _, err := s.GetUserFromSession(c)
	if err != nil {
		return unauthorized(c)
	}

	var req api.PostAnnouncementsPreviewJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return api.PostAnnouncementsPreview400JSONResponse(apiError("invalid_request", "Impossible de lire la requête")).
			VisitPostAnnouncementsPreviewResponse(c.Response())
	}

	preview, err := s.announcementService.PreviewAnnouncement(announcementRequestFromAPI(&req), currentUserUUID)
	if err != nil {
		return announcementError(c, err, func(status int, payload api.Error) error {
			if status == http.StatusBadRequest {
				return api.PostAnnouncementsPreview400JSONResponse(payload).
					VisitPostAnnouncementsPreviewResponse(c.Response())
			}
			return c.JSON(status, payload)
		})
	}

	return api.PostAnnouncementsPreview200JSONResponse{
		RecipientCount:   &preview.RecipientCount,
		SkippedUserCount: &preview.SkippedUserCount,
		Subject:          &preview.Subject,
		Html:             &preview.HTML,
		Text:             &preview.Text,
	}.VisitPostAnnouncementsPreviewResponse(c.Response())
}

func (s *ServerHandler) GetAnnouncement(c echo.Context, campaignUuid types.UUID) error {
	detail, err := s.announcementService.GetCampaign(uuid.UUID(campaignUuid))
	if err != nil {
		return announcementError(c, err, func(status int, payload api.Error) error {
			if status == http.StatusNotFound {
				return api.GetAnnouncement404JSONResponse(payload).VisitGetAnnouncementResponse(c.Response())
			}
			return c.JSON(status, payload)
		})
	}

	failures := make([]api.AnnouncementFailure, len(detail.Failures))
	for i, failure := range detail.Failures {
		email := failure.Email
		message := failure.Error
		failures[i] = api.AnnouncementFailure{Email: &email, Error: &message}
	}
	campaign := announcementCampaignToAPI(detail.Campaign)
	return api.GetAnnouncement200JSONResponse{
		Campaign: &campaign,
		Failures: &failures,
	}.VisitGetAnnouncementResponse(c.Response())
}

func (s *ServerHandler) PostAnnouncementRetry(c echo.Context, campaignUuid types.UUID) error {
	campaign, err := s.announcementService.RetryCampaign(uuid.UUID(campaignUuid))
	if err != nil {
		return announcementError(c, err, func(status int, payload api.Error) error {
			switch status {
			case http.StatusNotFound:
				return api.PostAnnouncementRetry404JSONResponse(payload).VisitPostAnnouncementRetryResponse(c.Response())
			case http.StatusConflict:
				return api.PostAnnouncementRetry409JSONResponse(payload).VisitPostAnnouncementRetryResponse(c.Response())
			default:
				return c.JSON(status, payload)
			}
		})
	}

	return api.PostAnnouncementRetry202JSONResponse(announcementCampaignToAPI(campaign)).
		VisitPostAnnouncementRetryResponse(c.Response())
}
