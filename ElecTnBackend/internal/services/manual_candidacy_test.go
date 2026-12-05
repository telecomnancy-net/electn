package services

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"elect-tn-backend/internal/models"

	"gorm.io/gorm"
)

func createManualElection(t *testing.T, db *gorm.DB, owner *models.User) *models.Election {
	t.Helper()
	elections := NewElectionService(db)
	election, err := elections.CreateElection("Candidats manuels", "", owner.UUID, false, true, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create manual election: %v", err)
	}
	return election
}

func makePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 20, G: 120, B: 200, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buffer.Bytes()
}

func TestSubmitCandidacyRejectedInManualMode(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	user := createUser(t, db)
	election := createManualElection(t, db, owner)

	candidacies := NewCandidacyService(db)
	if _, err := candidacies.SubmitCandidacy(election.UUID, user.UUID, ""); !errors.Is(err, ErrManualCandidaciesEnabled) {
		t.Fatalf("expected ErrManualCandidaciesEnabled, got %v", err)
	}
}

func TestAddManualCandidacyByCreator(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)

	candidacies := NewCandidacyService(db)
	candidacy, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "  Liste BDE  ", "Une équipe", nil)
	if err != nil {
		t.Fatalf("add manual candidacy: %v", err)
	}
	if candidacy.Name != "Liste BDE" {
		t.Fatalf("expected trimmed name, got %q", candidacy.Name)
	}
	if candidacy.UserUUID != nil {
		t.Fatalf("expected a manual candidacy without user, got %v", candidacy.UserUUID)
	}
	if count := assertRowCount(t, db, &models.VoteCount{}, "candidacy_uuid = ?", candidacy.UUID); count != 1 {
		t.Fatalf("expected a vote count row, got %d", count)
	}
}

func TestAddManualCandidacyRequiresAdminOrCreator(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	other := createUser(t, db)
	election := createManualElection(t, db, owner)

	candidacies := NewCandidacyService(db)
	if _, err := candidacies.AddManualCandidacy(election.UUID, other.UUID, false, "Liste", "", nil); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if _, err := candidacies.AddManualCandidacy(election.UUID, other.UUID, true, "Liste", "", nil); err != nil {
		t.Fatalf("expected admin to be allowed, got %v", err)
	}
}

func TestAddManualCandidacyRejectedWhenOpen(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}

	candidacies := NewCandidacyService(db)
	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste", "", nil); !errors.Is(err, ErrCandidacyClosed) {
		t.Fatalf("expected ErrCandidacyClosed, got %v", err)
	}
}

func TestAddManualCandidacyRejectsDuplicateName(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)

	candidacies := NewCandidacyService(db)
	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste A", "", nil); err != nil {
		t.Fatalf("add first candidacy: %v", err)
	}
	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "liste a", "", nil); !errors.Is(err, ErrCandidacyNameExists) {
		t.Fatalf("expected ErrCandidacyNameExists, got %v", err)
	}
}

func TestManualCandidacyNameIsUniqueInDatabase(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)

	first := &models.Candidacy{ElectionUUID: election.UUID, Name: "Liste A"}
	if err := db.Create(first).Error; err != nil {
		t.Fatalf("create first candidacy: %v", err)
	}

	// Bypass the service to prove the invariant is enforced by the database,
	// not only by the COUNT check that a concurrent transaction could race.
	duplicate := &models.Candidacy{ElectionUUID: election.UUID, Name: "liste a"}
	if err := db.Create(duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("expected the unique index to reject a duplicate name, got %v", err)
	}
}

func TestAddManualCandidacyRejectsInvalidName(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)

	candidacies := NewCandidacyService(db)
	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "   ", "", nil); !errors.Is(err, ErrInvalidCandidacyName) {
		t.Fatalf("expected ErrInvalidCandidacyName for empty name, got %v", err)
	}
	longName := make([]rune, 256)
	for i := range longName {
		longName[i] = 'a'
	}
	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, string(longName), "", nil); !errors.Is(err, ErrInvalidCandidacyName) {
		t.Fatalf("expected ErrInvalidCandidacyName for long name, got %v", err)
	}
}

func TestManualCandidacyLogoLifecycle(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)
	candidacies := NewCandidacyService(db)

	imageBytes := makePNG(t, 16, 16)
	candidacy, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste BDE", "", &CandidacyLogoInput{Data: imageBytes})
	if err != nil {
		t.Fatalf("add candidacy with logo: %v", err)
	}

	logo, err := candidacies.GetCandidacyLogo(candidacy.UUID)
	if err != nil {
		t.Fatalf("get logo: %v", err)
	}
	if logo.ContentType != "image/png" {
		t.Fatalf("expected image/png, got %q", logo.ContentType)
	}
	if !bytes.Equal(logo.Data, imageBytes) {
		t.Fatalf("stored logo differs from uploaded bytes")
	}

	listed, err := candidacies.GetCandidaciesWithUserByElection(election.UUID)
	if err != nil {
		t.Fatalf("list candidacies: %v", err)
	}
	if len(listed) != 1 || !listed[0].HasLogo || listed[0].LogoUpdatedAt == nil {
		t.Fatalf("expected has_logo in list, got %+v", listed)
	}

	if err := candidacies.DeleteCandidacyLogo(election.UUID, candidacy.UUID, owner.UUID, false); err != nil {
		t.Fatalf("delete logo: %v", err)
	}
	if _, err := candidacies.GetCandidacyLogo(candidacy.UUID); !errors.Is(err, ErrCandidacyLogoNotFound) {
		t.Fatalf("expected ErrCandidacyLogoNotFound, got %v", err)
	}
}

func TestManualCandidacyRejectsInvalidLogo(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)
	candidacies := NewCandidacyService(db)

	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste", "", &CandidacyLogoInput{Data: []byte("<svg></svg>")}); !errors.Is(err, ErrCandidacyLogoInvalid) {
		t.Fatalf("expected ErrCandidacyLogoInvalid, got %v", err)
	}
	if _, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste", "", &CandidacyLogoInput{Data: make([]byte, MaxCandidacyLogoSize+1)}); !errors.Is(err, ErrCandidacyLogoTooLarge) {
		t.Fatalf("expected ErrCandidacyLogoTooLarge, got %v", err)
	}
}

func TestRemoveManualCandidacyDeletesVotesAndLogo(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createManualElection(t, db, owner)
	candidacies := NewCandidacyService(db)
	votes := NewVoteService(db)

	candidacy, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste", "", &CandidacyLogoInput{Data: makePNG(t, 8, 8)})
	if err != nil {
		t.Fatalf("add candidacy: %v", err)
	}

	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}
	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("vote: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).Update("is_open", false).Error; err != nil {
		t.Fatalf("close election: %v", err)
	}

	if err := candidacies.RemoveManualCandidacy(election.UUID, candidacy.UUID, owner.UUID, false); err != nil {
		t.Fatalf("remove candidacy: %v", err)
	}
	if count := assertRawRowCount(t, db, &models.Candidacy{}, "uuid = ?", candidacy.UUID); count != 0 {
		t.Fatalf("expected candidacy to be deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.VoteCount{}, "candidacy_uuid = ?", candidacy.UUID); count != 0 {
		t.Fatalf("expected vote counts to be deleted, got %d", count)
	}
	if count := assertRawRowCount(t, db, &models.CandidacyLogo{}, "candidacy_uuid = ?", candidacy.UUID); count != 0 {
		t.Fatalf("expected logo to be deleted, got %d", count)
	}
}

func TestRemoveManualCandidacyRejectedWhenOpen(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)
	candidacies := NewCandidacyService(db)

	candidacy, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste", "", nil)
	if err != nil {
		t.Fatalf("add candidacy: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}
	if err := candidacies.RemoveManualCandidacy(election.UUID, candidacy.UUID, owner.UUID, false); !errors.Is(err, ErrWithdrawClosed) {
		t.Fatalf("expected ErrWithdrawClosed, got %v", err)
	}
}

func TestRemoveManualCandidacyRejectsAccountCandidacy(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	election := createManualElection(t, db, owner)
	candidacies := NewCandidacyService(db)

	accountCandidacy := createCandidacy(t, db, election, owner)
	if err := candidacies.RemoveManualCandidacy(election.UUID, accountCandidacy.UUID, owner.UUID, false); !errors.Is(err, ErrCandidacyNotManual) {
		t.Fatalf("expected ErrCandidacyNotManual, got %v", err)
	}
}

func TestElectionResultsIncludeManualCandidate(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	voter := createUser(t, db)
	election := createManualElection(t, db, owner)
	candidacies := NewCandidacyService(db)
	votes := NewVoteService(db)

	candidacy, err := candidacies.AddManualCandidacy(election.UUID, owner.UUID, false, "Liste BDE", "", &CandidacyLogoInput{Data: makePNG(t, 8, 8)})
	if err != nil {
		t.Fatalf("add candidacy: %v", err)
	}
	if err := db.Model(&models.Election{}).Where("uuid = ?", election.UUID).Update("is_open", true).Error; err != nil {
		t.Fatalf("open election: %v", err)
	}
	if err := votes.Vote(election.UUID, voter.UUID, candidacy.UUID); err != nil {
		t.Fatalf("vote: %v", err)
	}

	closeElection(t, db, election)

	elections := NewElectionService(db)
	results, err := elections.GetElectionResults(election.UUID)
	if err != nil {
		t.Fatalf("get results: %v", err)
	}
	if len(results.Results) != 1 {
		t.Fatalf("expected one result, got %d", len(results.Results))
	}
	row := results.Results[0]
	if row.CandidateName != "Liste BDE" {
		t.Fatalf("expected entity name, got %q", row.CandidateName)
	}
	if row.VoteCount != 1 || !row.HasLogo || row.LogoUpdatedAt == nil {
		t.Fatalf("unexpected result row: %+v", row)
	}
}

func TestEligibilityDisablesCandidacyInManualMode(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	user := createUser(t, db)
	election := createManualElection(t, db, owner)

	elections := NewElectionService(db)
	eligibility, err := elections.GetEligibility(election.UUID, user.UUID)
	if err != nil {
		t.Fatalf("get eligibility: %v", err)
	}
	if eligibility.CanCandidacy {
		t.Fatalf("expected users not to submit a candidacy in manual mode, got %+v", eligibility)
	}
}

func TestClubManualModePropagatesToAllElections(t *testing.T) {
	db := newTestDB(t)
	owner := createUser(t, db)
	groups := NewElectionGroupService(db)

	club, err := groups.CreateGroup("Club", "", owner.UUID, false, true, ElectionSchedule{}, nil, nil)
	if err != nil {
		t.Fatalf("create club: %v", err)
	}
	if len(club.Elections) != 3 {
		t.Fatalf("expected 3 elections, got %d", len(club.Elections))
	}
	for _, election := range club.Elections {
		if !election.ManualCandidacies {
			t.Fatalf("expected manual mode on %s", election.Title)
		}
		if len(election.Audiences) != 0 {
			t.Fatalf("expected no candidacy audience in manual mode, got %+v", election.Audiences)
		}
	}
}
