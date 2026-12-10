package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	stdmail "net/mail"
	"strings"
	"sync"
	"time"

	maillib "elect-tn-backend/internal/mail"
	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A rendered message is a few kilobytes; both creation and delivery must work
// in bounded batches so a large audience cannot exhaust the process memory.
const (
	recipientRenderBatchSize = 100
	recipientSendBatchSize   = 200
)

// AnnouncementService computes who should receive an announcement and runs the
// queued campaigns in the background.
type AnnouncementService struct {
	db       *gorm.DB
	mailer   maillib.Mailer
	appURL   string
	location *time.Location

	wake      chan struct{}
	startOnce sync.Once
}

func NewAnnouncementService(db *gorm.DB, mailer maillib.Mailer, appURL string, location *time.Location) *AnnouncementService {
	if location == nil {
		location = time.Local
	}
	return &AnnouncementService{
		db:       db,
		mailer:   mailer,
		appURL:   strings.TrimSuffix(appURL, "/"),
		location: location,
		wake:     make(chan struct{}, 1),
	}
}

// AnnouncementRequest is the validated input shared by preview and create.
type AnnouncementRequest struct {
	Subject       string
	Intro         string
	ElectionUUIDs []uuid.UUID
}

type AnnouncementPreview struct {
	RecipientCount   int
	SkippedUserCount int
	Subject          string
	HTML             string
	Text             string
}

type AnnouncementFailure struct {
	Email string
	Error string
}

type AnnouncementCampaignDetail struct {
	Campaign *models.EmailCampaign
	Failures []AnnouncementFailure
}

type announcementEligibility struct {
	election            *models.Election
	voteAudience        audience
	candidacyAudience   audience
	announceable        bool
	isCandidacyPossible bool
	isVotePossible      bool
	isVoteUpcoming      bool
}

type audience struct {
	everyone bool
	groups   map[uuid.UUID]struct{}
}

func (a audience) allows(userGroups map[uuid.UUID]struct{}) bool {
	if a.everyone {
		return true
	}
	for group := range a.groups {
		if _, ok := userGroups[group]; ok {
			return true
		}
	}
	return false
}

type announcementRecipient struct {
	user        models.User
	candidacies []announcementElection
	upcoming    []announcementElection
	votes       []announcementElection
}

type announcementRoster struct {
	recipients    []announcementRecipient
	skipped       int
	byUser        map[uuid.UUID]announcementRecipient
	eligibilities []announcementEligibility
}

func (s *AnnouncementService) ValidateRequest(req AnnouncementRequest) (AnnouncementRequest, error) {
	req.Subject = strings.TrimSpace(req.Subject)
	req.Intro = strings.TrimSpace(req.Intro)

	if req.Subject == "" {
		return req, NewValidationError("Le sujet est obligatoire.")
	}
	if strings.ContainsAny(req.Subject, "\r\n") {
		return req, NewValidationError("Le sujet ne peut pas contenir de retour à la ligne.")
	}
	if len([]rune(req.Subject)) > 200 {
		return req, NewValidationError("Le sujet ne doit pas dépasser 200 caractères.")
	}
	if len([]rune(req.Intro)) > 5000 {
		return req, NewValidationError("L'introduction ne doit pas dépasser 5000 caractères.")
	}

	unique := make([]uuid.UUID, 0, len(req.ElectionUUIDs))
	seen := make(map[uuid.UUID]struct{}, len(req.ElectionUUIDs))
	for _, electionUUID := range req.ElectionUUIDs {
		if electionUUID == uuid.Nil {
			return req, NewValidationError("Élection invalide.")
		}
		if _, exists := seen[electionUUID]; exists {
			continue
		}
		seen[electionUUID] = struct{}{}
		unique = append(unique, electionUUID)
	}
	if len(unique) == 0 {
		return req, NewValidationError("Sélectionnez au moins une élection.")
	}
	if len(unique) > 100 {
		return req, NewValidationError("Trop d'élections sélectionnées.")
	}
	req.ElectionUUIDs = unique

	return req, nil
}

// buildRoster loads users, audiences, memberships and existing actions in a
// handful of queries, then computes each user's digest in memory. It is used
// for both preview and the real campaign.
func (s *AnnouncementService) buildRoster(req AnnouncementRequest) (*announcementRoster, error) {
	var elections []models.Election
	if err := s.db.Preload("Audiences").Preload("Group").
		Where("uuid IN ?", req.ElectionUUIDs).Find(&elections).Error; err != nil {
		return nil, fmt.Errorf("failed to load announcement elections: %w", err)
	}
	if len(elections) != len(req.ElectionUUIDs) {
		return nil, ErrElectionNotFound
	}

	eligibilities := make([]announcementEligibility, 0, len(elections))
	// Keep the admin's selection order stable in the email.
	byUUID := make(map[uuid.UUID]*models.Election, len(elections))
	now := time.Now()
	for i := range elections {
		byUUID[elections[i].UUID] = &elections[i]
	}
	for _, electionUUID := range req.ElectionUUIDs {
		election := byUUID[electionUUID]
		eligibility := announcementEligibility{
			election:            election,
			voteAudience:        audienceFor(election, models.AudienceKindVote),
			candidacyAudience:   audienceFor(election, models.AudienceKindCandidacy),
			announceable:        election.IsOpen || !election.HasBeenOpened,
			isVotePossible:      election.IsOpen,
			isCandidacyPossible: ElectionCandidacyPhase(election, now) == CandidacyPhaseOpen,
			// Manual candidacies have no user action before the vote opens, so
			// the only thing to announce is the upcoming opening. Elections
			// whose candidacy window is already open keep the candidacy section.
			isVoteUpcoming: election.ManualCandidacies && !election.IsOpen && !election.HasBeenOpened,
		}
		if !eligibility.announceable {
			return nil, fmt.Errorf("%w: %s", ErrElectionNotAnnounceable, election.Title)
		}
		eligibilities = append(eligibilities, eligibility)
	}

	var users []models.User
	if err := s.db.Order("created_at ASC").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to load announcement users: %w", err)
	}

	var memberships []models.UserGroupMember
	if err := s.db.Select("user_uuid", "user_group_uuid").Find(&memberships).Error; err != nil {
		return nil, fmt.Errorf("failed to load announcement memberships: %w", err)
	}
	userGroups := make(map[uuid.UUID]map[uuid.UUID]struct{}, len(users))
	for _, membership := range memberships {
		if userGroups[membership.UserUUID] == nil {
			userGroups[membership.UserUUID] = make(map[uuid.UUID]struct{})
		}
		userGroups[membership.UserUUID][membership.UserGroupUUID] = struct{}{}
	}

	var candidacies []models.Candidacy
	if err := s.db.Where("election_uuid IN ? AND user_uuid IS NOT NULL", req.ElectionUUIDs).
		Find(&candidacies).Error; err != nil {
		return nil, fmt.Errorf("failed to load announcement candidacies: %w", err)
	}
	hasCandidacy := make(map[uuid.UUID]map[uuid.UUID]struct{}, len(candidacies))
	for _, candidacy := range candidacies {
		if candidacy.UserUUID == nil {
			continue
		}
		if hasCandidacy[*candidacy.UserUUID] == nil {
			hasCandidacy[*candidacy.UserUUID] = make(map[uuid.UUID]struct{})
		}
		hasCandidacy[*candidacy.UserUUID][candidacy.ElectionUUID] = struct{}{}
	}

	var trackings []models.UserVoteTracking
	if err := s.db.Where("election_uuid IN ?", req.ElectionUUIDs).Find(&trackings).Error; err != nil {
		return nil, fmt.Errorf("failed to load announcement votes: %w", err)
	}
	hasVoted := make(map[uuid.UUID]map[uuid.UUID]struct{}, len(trackings))
	for _, tracking := range trackings {
		if hasVoted[tracking.UserUUID] == nil {
			hasVoted[tracking.UserUUID] = make(map[uuid.UUID]struct{})
		}
		hasVoted[tracking.UserUUID][tracking.ElectionUUID] = struct{}{}
	}

	roster := &announcementRoster{
		byUser:        make(map[uuid.UUID]announcementRecipient),
		eligibilities: eligibilities,
	}

	for _, user := range users {
		if strings.TrimSpace(user.Email) == "" || !validEmail(user.Email) {
			roster.skipped++
			continue
		}

		groups := userGroups[user.UUID]
		recipient := announcementRecipient{user: user}
		for _, eligibility := range eligibilities {
			electionUUID := eligibility.election.UUID
			if eligibility.isCandidacyPossible {
				if _, done := hasCandidacy[user.UUID][electionUUID]; done {
					continue
				}
				if eligibility.candidacyAudience.allows(groups) {
					recipient.candidacies = append(recipient.candidacies, s.announcementElection(eligibility.election))
				}
			}
			if eligibility.isVotePossible {
				if _, done := hasVoted[user.UUID][electionUUID]; done {
					continue
				}
				if eligibility.voteAudience.allows(groups) {
					recipient.votes = append(recipient.votes, s.announcementElection(eligibility.election))
				}
			}
			if eligibility.isVoteUpcoming {
				if _, done := hasVoted[user.UUID][electionUUID]; done {
					continue
				}
				if eligibility.voteAudience.allows(groups) {
					recipient.upcoming = append(recipient.upcoming, s.announcementElection(eligibility.election))
				}
			}
		}

		if len(recipient.candidacies) == 0 && len(recipient.upcoming) == 0 && len(recipient.votes) == 0 {
			roster.skipped++
			continue
		}
		roster.recipients = append(roster.recipients, recipient)
		roster.byUser[user.UUID] = recipient
	}

	return roster, nil
}

func audienceFor(election *models.Election, kind string) audience {
	result := audience{groups: make(map[uuid.UUID]struct{})}
	for _, item := range election.Audiences {
		if item.Kind != kind {
			continue
		}
		result.groups[item.UserGroupUUID] = struct{}{}
	}
	result.everyone = len(result.groups) == 0
	return result
}

func validEmail(value string) bool {
	address, err := stdmail.ParseAddress(value)
	return err == nil && address.Address == value
}

// announcementElection builds the display data for one election. Description is
// bounded so a long text cannot make the message unreadable.
func (s *AnnouncementService) announcementElection(election *models.Election) announcementElection {
	item := announcementElection{
		Title:       election.Title,
		RoleLabel:   announcementRoleLabel(election.Role),
		Description: truncateRunes(election.Description, 360),
		URL:         fmt.Sprintf("%s/elections/%s", s.appURL, election.UUID),
	}
	if election.Group != nil {
		item.GroupTitle = election.Group.Title
	}
	item.OpensAt, item.ClosesAt = announcementSchedule(election, s.location)
	return item
}

func (s *AnnouncementService) PreviewAnnouncement(req AnnouncementRequest, adminUUID uuid.UUID) (*AnnouncementPreview, error) {
	validated, err := s.ValidateRequest(req)
	if err != nil {
		return nil, err
	}
	roster, err := s.buildRoster(validated)
	if err != nil {
		return nil, err
	}

	sample, ok := roster.byUser[adminUUID]
	if !ok && len(roster.recipients) > 0 {
		sample = roster.recipients[0]
	}
	if !ok && len(roster.recipients) == 0 {
		// No recipient is eligible: still show what the selected elections look
		// like, so the admin understands why nobody would receive the message.
		sample = announcementRecipient{user: models.User{Name: "Aucun destinataire"}}
		for _, eligibility := range roster.eligibilities {
			item := s.announcementElection(eligibility.election)
			switch {
			case eligibility.isVoteUpcoming:
				sample.upcoming = append(sample.upcoming, item)
			case eligibility.isCandidacyPossible:
				sample.candidacies = append(sample.candidacies, item)
			default:
				sample.votes = append(sample.votes, item)
			}
		}
	}

	htmlBody, textBody := renderAnnouncementSections(
		sample.user.Name,
		validated.Intro,
		sample.candidacies,
		sample.upcoming,
		sample.votes,
		s.appURL,
	)
	return &AnnouncementPreview{
		RecipientCount:   len(roster.recipients),
		SkippedUserCount: roster.skipped,
		Subject:          validated.Subject,
		HTML:             htmlBody,
		Text:             textBody,
	}, nil
}

// CreateAnnouncement validates the request, freezes the audience and rendered
// bodies, then queues the campaign. Rendering at creation time is what makes a
// restart resume the exact same messages.
func (s *AnnouncementService) CreateAnnouncement(req AnnouncementRequest, adminUUID uuid.UUID) (*models.EmailCampaign, error) {
	validated, err := s.ValidateRequest(req)
	if err != nil {
		return nil, err
	}
	roster, err := s.buildRoster(validated)
	if err != nil {
		return nil, err
	}
	if len(roster.recipients) == 0 {
		return nil, ErrNoAnnouncementRecipients
	}

	var campaign models.EmailCampaign
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var active int64
		if err := tx.Model(&models.EmailCampaign{}).
			Where("status IN ?", []string{models.EmailCampaignStatusQueued, models.EmailCampaignStatusSending}).
			Count(&active).Error; err != nil {
			return fmt.Errorf("failed to check active campaign: %w", err)
		}
		if active > 0 {
			return ErrCampaignInProgress
		}

		campaign = models.EmailCampaign{
			Subject:         validated.Subject,
			Intro:           validated.Intro,
			CreatedByUUID:   adminUUID,
			Status:          models.EmailCampaignStatusQueued,
			TotalRecipients: len(roster.recipients),
		}
		if err := tx.Create(&campaign).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrCampaignInProgress
			}
			return fmt.Errorf("failed to create campaign: %w", err)
		}

		for _, electionUUID := range validated.ElectionUUIDs {
			link := models.EmailCampaignElection{CampaignUUID: campaign.UUID, ElectionUUID: electionUUID}
			if err := tx.Create(&link).Error; err != nil {
				return fmt.Errorf("failed to link campaign election: %w", err)
			}
		}

		// Render and insert in batches: the roster only holds per-user election
		// references, while the rendered bodies are the memory-heavy part.
		batch := make([]models.EmailCampaignRecipient, 0, recipientRenderBatchSize)
		flush := func() error {
			if len(batch) == 0 {
				return nil
			}
			if err := tx.Create(&batch).Error; err != nil {
				return fmt.Errorf("failed to create campaign recipients: %w", err)
			}
			batch = batch[:0]
			return nil
		}
		for _, recipient := range roster.recipients {
			htmlBody, textBody := renderAnnouncementSections(
				recipient.user.Name,
				validated.Intro,
				recipient.candidacies,
				recipient.upcoming,
				recipient.votes,
				s.appURL,
			)
			batch = append(batch, models.EmailCampaignRecipient{
				CampaignUUID: campaign.UUID,
				UserUUID:     recipient.user.UUID,
				Email:        recipient.user.Email,
				Status:       models.EmailRecipientStatusPending,
				HTMLBody:     htmlBody,
				TextBody:     textBody,
			})
			if len(batch) == recipientRenderBatchSize {
				if err := flush(); err != nil {
					return err
				}
			}
		}
		return flush()
	})
	if err != nil {
		return nil, err
	}

	s.notify()
	return &campaign, nil
}

func (s *AnnouncementService) ListCampaigns(limit, offset int) ([]*models.EmailCampaign, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	var total int64
	if err := s.db.Model(&models.EmailCampaign{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count campaigns: %w", err)
	}
	var campaigns []*models.EmailCampaign
	if err := s.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&campaigns).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list campaigns: %w", err)
	}
	return campaigns, total, nil
}

func (s *AnnouncementService) GetCampaign(campaignUUID uuid.UUID) (*AnnouncementCampaignDetail, error) {
	var campaign models.EmailCampaign
	result := s.db.Where("uuid = ?", campaignUUID).Limit(1).Find(&campaign)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get campaign: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, ErrCampaignNotFound
	}

	var failures []models.EmailCampaignRecipient
	if err := s.db.Where("campaign_uuid = ? AND status = ?", campaignUUID, models.EmailRecipientStatusFailed).
		Order("email ASC").Limit(200).Find(&failures).Error; err != nil {
		return nil, fmt.Errorf("failed to list campaign failures: %w", err)
	}
	detail := &AnnouncementCampaignDetail{Campaign: &campaign, Failures: make([]AnnouncementFailure, 0, len(failures))}
	for _, failure := range failures {
		detail.Failures = append(detail.Failures, AnnouncementFailure{Email: failure.Email, Error: failure.LastError})
	}
	return detail, nil
}

func (s *AnnouncementService) RetryCampaign(campaignUUID uuid.UUID) (*models.EmailCampaign, error) {
	var campaign models.EmailCampaign
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", campaignUUID).Limit(1).Find(&campaign)
		if result.Error != nil {
			return fmt.Errorf("failed to get campaign: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrCampaignNotFound
		}
		if campaign.Status == models.EmailCampaignStatusQueued || campaign.Status == models.EmailCampaignStatusSending {
			return ErrCampaignInProgress
		}

		// A campaign can end as failed with pending recipients when a database
		// error interrupted the worker: those must be retryable too.
		var retryable int64
		if err := tx.Model(&models.EmailCampaignRecipient{}).
			Where("campaign_uuid = ? AND status IN ?", campaignUUID, []string{
				models.EmailRecipientStatusFailed,
				models.EmailRecipientStatusPending,
			}).Count(&retryable).Error; err != nil {
			return fmt.Errorf("failed to count retryable recipients: %w", err)
		}
		if retryable == 0 {
			return ErrNothingToRetry
		}

		var active int64
		if err := tx.Model(&models.EmailCampaign{}).
			Where("status IN ?", []string{models.EmailCampaignStatusQueued, models.EmailCampaignStatusSending}).
			Count(&active).Error; err != nil {
			return fmt.Errorf("failed to check active campaign: %w", err)
		}
		if active > 0 {
			return ErrCampaignInProgress
		}

		if err := tx.Model(&models.EmailCampaignRecipient{}).
			Where("campaign_uuid = ? AND status = ?", campaignUUID, models.EmailRecipientStatusFailed).
			Updates(map[string]interface{}{
				"status":     models.EmailRecipientStatusPending,
				"last_error": "",
				"sent_at":    nil,
			}).Error; err != nil {
			return fmt.Errorf("failed to reset campaign failures: %w", err)
		}

		updates := map[string]interface{}{
			"status":       models.EmailCampaignStatusQueued,
			"failed_count": 0,
			"last_error":   "",
			"finished_at":  nil,
			"started_at":   nil,
		}
		if err := tx.Model(&campaign).Updates(updates).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrCampaignInProgress
			}
			return fmt.Errorf("failed to reset campaign: %w", err)
		}
		return tx.Where("uuid = ?", campaignUUID).First(&campaign).Error
	})
	if err != nil {
		return nil, err
	}

	s.notify()
	return &campaign, nil
}

// Start launches the single background worker and resumes any campaign left in
// "sending" by a previous process.
func (s *AnnouncementService) Start(ctx context.Context) {
	s.startOnce.Do(func() {
		go s.worker(ctx)
	})
}

func (s *AnnouncementService) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *AnnouncementService) worker(ctx context.Context) {
	defer func() {
		if err := s.mailer.Close(); err != nil {
			log.Printf("announcement worker: close mailer: %v", err)
		}
	}()

	s.resumeSending(ctx)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-ticker.C:
		}

		for {
			campaign, ok := s.claimQueued()
			if !ok {
				break
			}
			s.runCampaign(ctx, campaign)
		}
	}
}

func (s *AnnouncementService) resumeSending(ctx context.Context) {
	var campaign models.EmailCampaign
	result := s.db.Where("status = ?", models.EmailCampaignStatusSending).
		Order("created_at ASC").Limit(1).Find(&campaign)
	if result.Error != nil {
		log.Printf("announcement worker: resume campaign: %v", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		return
	}
	s.runCampaign(ctx, &campaign)
}

func (s *AnnouncementService) claimQueued() (*models.EmailCampaign, bool) {
	var campaign models.EmailCampaign
	claimed := false
	// Find + RowsAffected avoids GORM logging a "record not found" error on
	// every poll while no campaign is queued.
	err := s.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ?", models.EmailCampaignStatusQueued).
			Order("created_at ASC").Limit(1).Find(&campaign)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}
		now := time.Now()
		if err := tx.Model(&campaign).Updates(map[string]interface{}{
			"status":     models.EmailCampaignStatusSending,
			"started_at": now,
		}).Error; err != nil {
			return err
		}
		claimed = true
		return nil
	})
	if err != nil {
		log.Printf("announcement worker: claim campaign: %v", err)
		return nil, false
	}
	if !claimed {
		return nil, false
	}
	campaign.Status = models.EmailCampaignStatusSending
	return &campaign, true
}

func (s *AnnouncementService) runCampaign(ctx context.Context, campaign *models.EmailCampaign) {
	// Recipients are streamed by email address so a large audience is never
	// loaded in memory with its rendered HTML and text bodies. The status index
	// on (campaign_uuid, status) keeps every batch cheap.
	cursor := ""
	for {
		if ctx.Err() != nil {
			// Leave the campaign "sending" and the remaining recipients "pending"
			// so a restart can resume it.
			return
		}

		recipients, err := s.pendingRecipients(campaign.UUID, cursor)
		if err != nil {
			s.finishCampaign(campaign, err)
			return
		}
		if len(recipients) == 0 {
			break
		}

		for i := range recipients {
			recipient := &recipients[i]
			cursor = recipient.Email
			if ctx.Err() != nil {
				return
			}

			err := s.mailer.Send(ctx, maillib.Message{
				To:      recipient.Email,
				Subject: campaign.Subject,
				Text:    recipient.TextBody,
				HTML:    recipient.HTMLBody,
			})
			if err != nil {
				if ctx.Err() != nil || errors.Is(err, context.Canceled) {
					// The payload was never transmitted: keep the recipient
					// pending so the next process sends it exactly once.
					return
				}
				if dbErr := s.markRecipientFailed(recipient, err); dbErr != nil {
					s.finishCampaign(campaign, dbErr)
					return
				}
				continue
			}

			if dbErr := s.markRecipientSent(recipient, campaign.UUID); dbErr != nil {
				// The email is gone, so stopping is safer than continuing and
				// risking a resend of this recipient after a restart.
				s.finishCampaign(campaign, dbErr)
				return
			}
		}
	}

	s.finishCampaign(campaign, nil)
}

// pendingRecipients loads at most one delivery batch, ordered by email so the
// caller can page with a stable cursor instead of OFFSET.
func (s *AnnouncementService) pendingRecipients(campaignUUID uuid.UUID, afterEmail string) ([]models.EmailCampaignRecipient, error) {
	query := s.db.Where("campaign_uuid = ? AND status = ?", campaignUUID, models.EmailRecipientStatusPending)
	if afterEmail != "" {
		query = query.Where("email > ?", afterEmail)
	}
	var recipients []models.EmailCampaignRecipient
	if err := query.Order("email ASC").Limit(recipientSendBatchSize).Find(&recipients).Error; err != nil {
		return nil, fmt.Errorf("failed to load campaign recipients: %w", err)
	}
	return recipients, nil
}

// markRecipientFailed records a delivery error. A failure here is a database
// problem, not a mail problem, so the caller aborts the campaign.
func (s *AnnouncementService) markRecipientFailed(recipient *models.EmailCampaignRecipient, sendErr error) error {
	if err := s.db.Model(recipient).Updates(map[string]interface{}{
		"status":     models.EmailRecipientStatusFailed,
		"last_error": truncateRunes(sendErr.Error(), 500),
		"sent_at":    nil,
	}).Error; err != nil {
		return fmt.Errorf("failed to mark recipient %s as failed: %w", recipient.Email, err)
	}
	return nil
}

// markRecipientSent records a successful delivery and increments the campaign
// counter in one short transaction. Doing it atomically means a restart cannot
// see a sent recipient while the counter still says pending.
func (s *AnnouncementService) markRecipientSent(recipient *models.EmailCampaignRecipient, campaignUUID uuid.UUID) error {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(recipient).Updates(map[string]interface{}{
			"status":     models.EmailRecipientStatusSent,
			"last_error": "",
			"sent_at":    time.Now(),
		}).Error; err != nil {
			return fmt.Errorf("failed to mark recipient %s as sent: %w", recipient.Email, err)
		}
		if err := tx.Model(&models.EmailCampaign{}).Where("uuid = ?", campaignUUID).
			Update("sent_count", gorm.Expr("sent_count + 1")).Error; err != nil {
			return fmt.Errorf("failed to update campaign sent count: %w", err)
		}
		return nil
	})
	return err
}

func (s *AnnouncementService) finishCampaign(campaign *models.EmailCampaign, cause error) {
	var sent, failed int64
	if err := s.db.Model(&models.EmailCampaignRecipient{}).
		Where("campaign_uuid = ? AND status = ?", campaign.UUID, models.EmailRecipientStatusSent).
		Count(&sent).Error; err != nil {
		log.Printf("announcement worker: count sent: %v", err)
	}
	if err := s.db.Model(&models.EmailCampaignRecipient{}).
		Where("campaign_uuid = ? AND status = ?", campaign.UUID, models.EmailRecipientStatusFailed).
		Count(&failed).Error; err != nil {
		log.Printf("announcement worker: count failed: %v", err)
	}

	status := models.EmailCampaignStatusCompleted
	if cause != nil || (sent == 0 && failed > 0) {
		status = models.EmailCampaignStatusFailed
	}
	updates := map[string]interface{}{
		"status":       status,
		"sent_count":   sent,
		"failed_count": failed,
		"finished_at":  time.Now(),
	}
	if cause != nil {
		updates["last_error"] = truncateRunes(cause.Error(), 500)
	} else if failed > 0 {
		var last models.EmailCampaignRecipient
		if err := s.db.Where("campaign_uuid = ? AND status = ?", campaign.UUID, models.EmailRecipientStatusFailed).
			Order("email ASC").First(&last).Error; err == nil {
			updates["last_error"] = last.LastError
		}
	}
	if err := s.db.Model(&models.EmailCampaign{}).Where("uuid = ?", campaign.UUID).
		Updates(updates).Error; err != nil {
		log.Printf("announcement worker: finish campaign: %v", err)
	}
}
