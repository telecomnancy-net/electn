package services

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	maillib "elect-tn-backend/internal/mail"
	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type fakeMailer struct {
	mu       sync.Mutex
	messages []maillib.Message
	failures map[string]error
	closed   bool
}

func (m *fakeMailer) Send(_ context.Context, msg maillib.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err, ok := m.failures[msg.To]; ok {
		return err
	}
	m.messages = append(m.messages, msg)
	return nil
}

func (m *fakeMailer) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil
}

func createUserGroup(t *testing.T, db *gorm.DB, creator *models.User, name string, members ...*models.User) *models.UserGroup {
	t.Helper()
	group := &models.UserGroup{Name: name, CreatedByUUID: creator.UUID}
	if err := db.Create(group).Error; err != nil {
		t.Fatalf("create user group: %v", err)
	}
	for _, member := range members {
		link := &models.UserGroupMember{UserGroupUUID: group.UUID, UserUUID: member.UUID}
		if err := db.Create(link).Error; err != nil {
			t.Fatalf("add group member: %v", err)
		}
	}
	return group
}

func createElectionWithAudience(t *testing.T, db *gorm.DB, owner *models.User, title string, isOpen bool, voteGroups, candidacyGroups []*models.UserGroup) *models.Election {
	t.Helper()
	election := &models.Election{
		Title:         title,
		IsOpen:        isOpen,
		HasBeenOpened: isOpen,
		CreatedByUUID: owner.UUID,
	}
	if err := db.Create(election).Error; err != nil {
		t.Fatalf("create election: %v", err)
	}
	for _, group := range voteGroups {
		audience := &models.ElectionAudience{
			ElectionUUID:  election.UUID,
			UserGroupUUID: group.UUID,
			Kind:          models.AudienceKindVote,
		}
		if err := db.Create(audience).Error; err != nil {
			t.Fatalf("create vote audience: %v", err)
		}
	}
	for _, group := range candidacyGroups {
		audience := &models.ElectionAudience{
			ElectionUUID:  election.UUID,
			UserGroupUUID: group.UUID,
			Kind:          models.AudienceKindCandidacy,
		}
		if err := db.Create(audience).Error; err != nil {
			t.Fatalf("create candidacy audience: %v", err)
		}
	}
	return election
}

func TestAnnouncementRosterHonoursAudiencesAndExistingActions(t *testing.T) {
	db := newTestDB(t)
	alice := createUser(t, db)
	bob := createUser(t, db)
	group := createUserGroup(t, db, alice, "Membres", alice)

	candidacy := createElectionWithAudience(t, db, alice, "Candidatures", false, nil, []*models.UserGroup{group})
	vote := createElectionWithAudience(t, db, alice, "Votes", true, nil, nil)
	// Bob already voted: he must not see the open election in his digest.
	tracking := &models.UserVoteTracking{ElectionUUID: vote.UUID, UserUUID: bob.UUID}
	if err := db.Create(tracking).Error; err != nil {
		t.Fatalf("create vote tracking: %v", err)
	}

	svc := NewAnnouncementService(db, &fakeMailer{}, "https://app.example.com", time.UTC)
	req := AnnouncementRequest{
		Subject:       "Élections",
		ElectionUUIDs: []uuid.UUID{candidacy.UUID, vote.UUID},
	}
	validated, err := svc.ValidateRequest(req)
	if err != nil {
		t.Fatalf("validate request: %v", err)
	}
	roster, err := svc.buildRoster(validated)
	if err != nil {
		t.Fatalf("build roster: %v", err)
	}

	if len(roster.recipients) != 1 {
		t.Fatalf("expected Alice only, got %d recipients", len(roster.recipients))
	}
	if roster.skipped != 1 {
		t.Fatalf("expected Bob to be skipped, got skipped=%d", roster.skipped)
	}
	recipient := roster.recipients[0]
	if recipient.user.UUID != alice.UUID {
		t.Fatalf("unexpected recipient %s", recipient.user.Email)
	}
	if len(recipient.candidacies) != 1 || recipient.candidacies[0].Title != "Candidatures" {
		t.Fatalf("unexpected candidacies: %+v", recipient.candidacies)
	}
	if len(recipient.votes) != 1 || recipient.votes[0].Title != "Votes" {
		t.Fatalf("unexpected votes: %+v", recipient.votes)
	}
}

func TestAnnouncementAnnouncesOnlyOpenCandidacies(t *testing.T) {
	db := newTestDB(t)
	organiser := createUser(t, db)

	start := time.Now().Add(time.Hour)
	scheduled := &models.Election{
		Title:            "À venir",
		CreatedByUUID:    organiser.UUID,
		CandidacyOpensAt: &start,
	}
	if err := db.Create(scheduled).Error; err != nil {
		t.Fatalf("create election: %v", err)
	}

	svc := NewAnnouncementService(db, &fakeMailer{}, "https://app.example.com", time.UTC)
	validated, err := svc.ValidateRequest(AnnouncementRequest{
		Subject:       "Élections",
		ElectionUUIDs: []uuid.UUID{scheduled.UUID},
	})
	if err != nil {
		t.Fatalf("validate request: %v", err)
	}

	roster, err := svc.buildRoster(validated)
	if err != nil {
		t.Fatalf("build roster: %v", err)
	}
	if len(roster.recipients) != 0 {
		t.Fatalf("expected no recipient before the candidacy window opens, got %d", len(roster.recipients))
	}
	if roster.skipped != 1 {
		t.Fatalf("expected the organiser to be skipped, got skipped=%d", roster.skipped)
	}

	openedAt := time.Now().Add(-time.Minute)
	if err := db.Model(&models.Election{}).Where("uuid = ?", scheduled.UUID).
		Update("candidacy_opens_at", openedAt).Error; err != nil {
		t.Fatalf("open the candidacy window: %v", err)
	}
	roster, err = svc.buildRoster(validated)
	if err != nil {
		t.Fatalf("build roster after opening: %v", err)
	}
	if len(roster.recipients) != 1 || len(roster.recipients[0].candidacies) != 1 {
		t.Fatalf("expected the organiser to be announced the open candidacy, got %+v", roster.recipients)
	}
}

func TestAnnouncementIncludesManualElectionAsUpcoming(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	opensAt := time.Now().Add(48 * time.Hour)
	manual := &models.Election{
		Title:             "Candidats manuels",
		ManualCandidacies: true,
		CreatedByUUID:     admin.UUID,
		OpensAt:           &opensAt,
	}
	if err := db.Create(manual).Error; err != nil {
		t.Fatalf("create election: %v", err)
	}

	svc := NewAnnouncementService(db, &fakeMailer{}, "https://app.example.com", time.UTC)
	roster, err := svc.buildRoster(AnnouncementRequest{
		Subject:       "Élections",
		ElectionUUIDs: []uuid.UUID{manual.UUID},
	})
	if err != nil {
		t.Fatalf("build roster: %v", err)
	}
	if len(roster.recipients) != 1 {
		t.Fatalf("expected the organiser to be announced the upcoming election, got %d", len(roster.recipients))
	}
	recipient := roster.recipients[0]
	if len(recipient.upcoming) != 1 || recipient.upcoming[0].Title != "Candidats manuels" {
		t.Fatalf("unexpected upcoming elections: %+v", recipient.upcoming)
	}
	if len(recipient.candidacies) != 0 || len(recipient.votes) != 0 {
		t.Fatalf("manual elections must not appear as a candidacy or an open vote: %+v", recipient)
	}
}

func TestAnnouncementRejectsManualElectionAlreadyVoted(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	openedAt := time.Now().Add(-time.Hour)
	manual := &models.Election{
		Title:             "Scrutin passé",
		ManualCandidacies: true,
		HasBeenOpened:     true,
		CreatedByUUID:     admin.UUID,
		OpensAt:           &openedAt,
	}
	if err := db.Create(manual).Error; err != nil {
		t.Fatalf("create election: %v", err)
	}

	svc := NewAnnouncementService(db, &fakeMailer{}, "https://app.example.com", time.UTC)
	_, err := svc.PreviewAnnouncement(AnnouncementRequest{
		Subject:       "Élections",
		ElectionUUIDs: []uuid.UUID{manual.UUID},
	}, admin.UUID)
	if !errors.Is(err, ErrElectionNotAnnounceable) {
		t.Fatalf("expected ErrElectionNotAnnounceable, got %v", err)
	}
}

func TestAnnouncementCreateStoresRenderedRecipientsAndRunsCampaign(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	createUser(t, db)
	election := createElectionWithAudience(t, db, admin, "Présidence", true, nil, nil)

	mailer := &fakeMailer{}
	svc := NewAnnouncementService(db, mailer, "https://app.example.com/", time.UTC)
	preview, err := svc.PreviewAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		Intro:         "Merci de participer.",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.RecipientCount != 2 {
		t.Fatalf("expected 2 recipients, got %d", preview.RecipientCount)
	}

	campaign, err := svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		Intro:         "Merci de participer.",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}
	if campaign.TotalRecipients != 2 || campaign.Status != models.EmailCampaignStatusQueued {
		t.Fatalf("unexpected campaign: %+v", campaign)
	}

	// A second campaign cannot be queued while the first one is pending.
	_, err = svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Doublon",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if !errors.Is(err, ErrCampaignInProgress) {
		t.Fatalf("expected ErrCampaignInProgress, got %v", err)
	}

	var recipients []models.EmailCampaignRecipient
	if err := db.Where("campaign_uuid = ?", campaign.UUID).Find(&recipients).Error; err != nil {
		t.Fatalf("load recipients: %v", err)
	}
	if len(recipients) != 2 {
		t.Fatalf("expected 2 stored recipients, got %d", len(recipients))
	}
	for _, recipient := range recipients {
		if !strings.Contains(recipient.HTMLBody, "Présidence") ||
			!strings.Contains(recipient.HTMLBody, "https://app.example.com/elections/"+election.UUID.String()) {
			t.Fatalf("rendered body is missing the election: %s", recipient.HTMLBody)
		}
	}

	claimed, ok := svc.claimQueued()
	if !ok {
		t.Fatal("expected a queued campaign")
	}
	svc.runCampaign(context.Background(), claimed)

	mailer.mu.Lock()
	sent := len(mailer.messages)
	mailer.mu.Unlock()
	if sent != 2 {
		t.Fatalf("expected 2 sent messages, got %d", sent)
	}
	var refreshed models.EmailCampaign
	if err := db.Where("uuid = ?", campaign.UUID).First(&refreshed).Error; err != nil {
		t.Fatalf("reload campaign: %v", err)
	}
	if refreshed.Status != models.EmailCampaignStatusCompleted || refreshed.SentCount != 2 || refreshed.FailedCount != 0 {
		t.Fatalf("unexpected finished campaign: %+v", refreshed)
	}
}

func TestAnnouncementRetryOnlyResendsFailures(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	member := createUser(t, db)
	election := createElectionWithAudience(t, db, admin, "Vote", true, nil, nil)

	mailer := &fakeMailer{failures: map[string]error{member.Email: errors.New("mailbox unavailable")}}
	svc := NewAnnouncementService(db, mailer, "https://app.example.com", time.UTC)
	campaign, err := svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}
	claimed, ok := svc.claimQueued()
	if !ok {
		t.Fatal("expected a queued campaign")
	}
	svc.runCampaign(context.Background(), claimed)

	var failed models.EmailCampaign
	if err := db.Where("uuid = ?", campaign.UUID).First(&failed).Error; err != nil {
		t.Fatalf("reload campaign: %v", err)
	}
	if failed.SentCount != 1 || failed.FailedCount != 1 {
		t.Fatalf("unexpected failed counts: sent=%d failed=%d", failed.SentCount, failed.FailedCount)
	}

	mailer.mu.Lock()
	mailer.failures = nil
	mailer.mu.Unlock()

	retried, err := svc.RetryCampaign(campaign.UUID)
	if err != nil {
		t.Fatalf("retry campaign: %v", err)
	}
	if retried.Status != models.EmailCampaignStatusQueued || retried.FailedCount != 0 {
		t.Fatalf("unexpected retried campaign: %+v", retried)
	}
	claimed, ok = svc.claimQueued()
	if !ok {
		t.Fatal("expected the retried campaign to be queued")
	}
	svc.runCampaign(context.Background(), claimed)

	var finished models.EmailCampaign
	if err := db.Where("uuid = ?", campaign.UUID).First(&finished).Error; err != nil {
		t.Fatalf("reload campaign: %v", err)
	}
	if finished.SentCount != 2 || finished.FailedCount != 0 {
		t.Fatalf("unexpected retried result: sent=%d failed=%d", finished.SentCount, finished.FailedCount)
	}
}

func TestAnnouncementSendStreamsLargeAudience(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	election := createElectionWithAudience(t, db, admin, "Vote", true, nil, nil)

	// More recipients than one delivery batch: the campaign must page through
	// them instead of loading the whole audience with its rendered bodies.
	others := make([]models.User, 0, recipientSendBatchSize+10)
	for i := 0; i < recipientSendBatchSize+10; i++ {
		others = append(others, models.User{Email: uuid.NewString() + "@example.com", Name: "Test User"})
	}
	if err := db.Create(&others).Error; err != nil {
		t.Fatalf("create users: %v", err)
	}
	expected := len(others) + 1

	mailer := &fakeMailer{}
	svc := NewAnnouncementService(db, mailer, "https://app.example.com", time.UTC)
	campaign, err := svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}
	claimed, ok := svc.claimQueued()
	if !ok {
		t.Fatal("expected a queued campaign")
	}
	svc.runCampaign(context.Background(), claimed)

	mailer.mu.Lock()
	sent := len(mailer.messages)
	mailer.mu.Unlock()
	if sent != expected {
		t.Fatalf("expected %d sent messages, got %d", expected, sent)
	}

	var finished models.EmailCampaign
	if err := db.Where("uuid = ?", campaign.UUID).First(&finished).Error; err != nil {
		t.Fatalf("reload campaign: %v", err)
	}
	if finished.Status != models.EmailCampaignStatusCompleted ||
		finished.SentCount != expected || finished.FailedCount != 0 {
		t.Fatalf("unexpected finished campaign: %+v", finished)
	}
}

func TestAnnouncementCancelledSendKeepsRecipientsPending(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	member := createUser(t, db)
	election := createElectionWithAudience(t, db, admin, "Vote", true, nil, nil)

	// A shutdown interrupts Send before the payload is transmitted: the
	// recipient must stay pending instead of being recorded as a failure.
	mailer := &fakeMailer{failures: map[string]error{member.Email: context.Canceled}}
	svc := NewAnnouncementService(db, mailer, "https://app.example.com", time.UTC)
	campaign, err := svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}
	claimed, ok := svc.claimQueued()
	if !ok {
		t.Fatal("expected a queued campaign")
	}
	svc.runCampaign(context.Background(), claimed)

	var current models.EmailCampaign
	if err := db.Where("uuid = ?", campaign.UUID).First(&current).Error; err != nil {
		t.Fatalf("reload campaign: %v", err)
	}
	if current.Status != models.EmailCampaignStatusSending || current.FailedCount != 0 {
		t.Fatalf("expected the campaign to stay resumable, got %+v", current)
	}
	var pending int64
	if err := db.Model(&models.EmailCampaignRecipient{}).
		Where("campaign_uuid = ? AND status = ?", campaign.UUID, models.EmailRecipientStatusPending).
		Count(&pending).Error; err != nil {
		t.Fatalf("count pending recipients: %v", err)
	}
	if pending == 0 {
		t.Fatal("expected the cancelled recipient to stay pending")
	}
}

func TestAnnouncementRetryAcceptsCampaignWithPendingRecipients(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	election := createElectionWithAudience(t, db, admin, "Vote", true, nil, nil)

	svc := NewAnnouncementService(db, &fakeMailer{}, "https://app.example.com", time.UTC)
	campaign, err := svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}

	// A database error can stop the worker after the campaign was claimed:
	// no recipient is marked failed, but the campaign ends as failed with
	// pending recipients left behind.
	if err := db.Model(&models.EmailCampaign{}).Where("uuid = ?", campaign.UUID).
		Updates(map[string]interface{}{
			"status":       models.EmailCampaignStatusFailed,
			"failed_count": 0,
		}).Error; err != nil {
		t.Fatalf("mark campaign failed: %v", err)
	}

	retried, err := svc.RetryCampaign(campaign.UUID)
	if err != nil {
		t.Fatalf("retry campaign with pending recipients: %v", err)
	}
	if retried.Status != models.EmailCampaignStatusQueued {
		t.Fatalf("expected a queued campaign, got %s", retried.Status)
	}
}

func TestAnnouncementCampaignDoesNotBlockElectionDeletion(t *testing.T) {
	db := newTestDB(t)
	admin := createUser(t, db)
	createUser(t, db)
	election := createElectionWithAudience(t, db, admin, "Vote", true, nil, nil)

	svc := NewAnnouncementService(db, &fakeMailer{}, "https://app.example.com", time.UTC)
	campaign, err := svc.CreateAnnouncement(AnnouncementRequest{
		Subject:       "Vote ouvert",
		ElectionUUIDs: []uuid.UUID{election.UUID},
	}, admin.UUID)
	if err != nil {
		t.Fatalf("create announcement: %v", err)
	}

	if err := NewElectionService(db).DeleteElection(election.UUID, admin.UUID, true); err != nil {
		t.Fatalf("delete announced election: %v", err)
	}

	// The campaign and its frozen bodies survive as the audit trail.
	var recipients int64
	if err := db.Model(&models.EmailCampaignRecipient{}).
		Where("campaign_uuid = ?", campaign.UUID).Count(&recipients).Error; err != nil {
		t.Fatalf("count recipients: %v", err)
	}
	if recipients == 0 {
		t.Fatal("expected the campaign recipients to be kept")
	}

	// Only the informational election link is cascaded away.
	var links int64
	if err := db.Model(&models.EmailCampaignElection{}).
		Where("campaign_uuid = ?", campaign.UUID).Count(&links).Error; err != nil {
		t.Fatalf("count election links: %v", err)
	}
	if links != 0 {
		t.Fatalf("expected the election link to be cascaded, got %d", links)
	}
}
