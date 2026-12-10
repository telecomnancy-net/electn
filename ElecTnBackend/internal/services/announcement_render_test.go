package services

import (
	"strings"
	"testing"
	"time"

	"elect-tn-backend/internal/models"
)

func TestRenderAnnouncementEscapesAdminAndElectionText(t *testing.T) {
	htmlBody, textBody := renderAnnouncementSections(
		"<b>Alice</b>",
		"Bonjour <script>alert('x')</script>",
		[]announcementElection{{
			Title:       "<em>Présidence</em>",
			RoleLabel:   "Président",
			Description: "Une description & utile",
			URL:         "https://app.example.com/elections/uuid",
			ClosesAt:    "12/01/2026 à 18:00",
		}},
		nil,
		nil,
		"https://app.example.com/",
	)

	if strings.Contains(htmlBody, "<script>") || strings.Contains(htmlBody, "<em>Présidence</em>") {
		t.Fatalf("HTML template did not escape admin/election text:\n%s", htmlBody)
	}
	if !strings.Contains(htmlBody, "&lt;script&gt;") {
		t.Fatalf("expected escaped introduction in HTML body:\n%s", htmlBody)
	}
	if !strings.Contains(htmlBody, "https://app.example.com/elections/uuid") {
		t.Fatalf("expected election link in HTML body")
	}
	if !strings.Contains(htmlBody, `src="https://app.example.com/logo.png"`) {
		t.Fatalf("expected the brand logo in the HTML body")
	}
	if !strings.Contains(textBody, "Présidence") || !strings.Contains(textBody, "https://app.example.com/elections/uuid") {
		t.Fatalf("unexpected text body:\n%s", textBody)
	}
}

func TestRenderAnnouncementCandidacyDeadlineIsTheVoteOpening(t *testing.T) {
	htmlBody, textBody := renderAnnouncementSections(
		"Alice",
		"",
		[]announcementElection{{
			Title:    "Présidence",
			OpensAt:  "12/01/2026 à 18:00",
			ClosesAt: "12/01/2026 à 19:30",
		}},
		nil,
		nil,
		"https://app.example.com/",
	)

	const expected = "Candidatures closes à l'ouverture du scrutin le 12/01/2026 à 18:00"
	if !strings.Contains(htmlBody, expected) {
		t.Fatalf("expected the candidacy deadline in the HTML body:\n%s", htmlBody)
	}
	if !strings.Contains(textBody, expected) {
		t.Fatalf("expected the candidacy deadline in the text body:\n%s", textBody)
	}
	// The vote closing date is irrelevant to candidacies and must not leak into
	// the candidacy section.
	if strings.Contains(htmlBody, "Fermeture le") || strings.Contains(textBody, "Fermeture le") {
		t.Fatalf("the candidacy section must not show the vote closing date:\n%s\n%s", htmlBody, textBody)
	}
}

func TestRenderAnnouncementUpcomingSection(t *testing.T) {
	htmlBody, textBody := renderAnnouncementSections(
		"Alice",
		"",
		nil,
		[]announcementElection{
			{
				Title:   "Présidence",
				OpensAt: "12/01/2026 à 18:00",
				URL:     "https://app.example.com/elections/one",
			},
			{
				Title: "Trésorerie",
				URL:   "https://app.example.com/elections/two",
			},
		},
		nil,
		"https://app.example.com/",
	)

	for _, body := range []string{htmlBody, textBody} {
		if !strings.Contains(body, "Scrutins à venir") && !strings.Contains(body, "SCRUTINS À VENIR") {
			t.Fatalf("expected the upcoming section:\n%s", body)
		}
		if !strings.Contains(body, "Ouverture le 12/01/2026 à 18:00") {
			t.Fatalf("expected the scheduled opening date:\n%s", body)
		}
		if !strings.Contains(body, "Ouverture prochaine") {
			t.Fatalf("expected a fallback when no opening date is set:\n%s", body)
		}
	}
	if strings.Contains(htmlBody, "Déposer ma candidature") || strings.Contains(htmlBody, ">Voter<") {
		t.Fatalf("an upcoming election must not offer an action:\n%s", htmlBody)
	}
}

func TestAnnouncementScheduleUsesConfiguredLocation(t *testing.T) {
	location, err := time.LoadLocation("Africa/Tunis")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	opensAt := time.Date(2026, 1, 12, 17, 0, 0, 0, time.UTC)
	closesAt := time.Date(2026, 1, 12, 18, 30, 0, 0, time.UTC)
	election := models.Election{OpensAt: &opensAt, ClosesAt: &closesAt}

	gotOpens, gotCloses := announcementSchedule(&election, location)
	if gotOpens != "12/01/2026 à 18:00" {
		t.Fatalf("unexpected opening date: %q", gotOpens)
	}
	if gotCloses != "12/01/2026 à 19:30" {
		t.Fatalf("unexpected closing date: %q", gotCloses)
	}
}
