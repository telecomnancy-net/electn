package services

import (
	"html/template"
	"strings"
	texttemplate "text/template"
	"time"

	"elect-tn-backend/internal/models"
)

// announcementElection is the subset of an election shown to one recipient.
type announcementElection struct {
	Title       string
	RoleLabel   string
	GroupTitle  string
	Description string
	URL         string
	OpensAt     string
	ClosesAt    string
}

type announcementRenderData struct {
	RecipientName string
	Intro         string
	AppURL        string
	Candidacies   []announcementElection
	Upcoming      []announcementElection
	Votes         []announcementElection
}

// renderAnnouncementSections renders one recipient with explicit sections.
func renderAnnouncementSections(recipientName, intro string, candidacies, upcoming, votes []announcementElection, appURL string) (string, string) {
	data := announcementRenderData{
		RecipientName: strings.TrimSpace(recipientName),
		Intro:         strings.TrimSpace(intro),
		AppURL:        strings.TrimSuffix(appURL, "/"),
		Candidacies:   candidacies,
		Upcoming:      upcoming,
		Votes:         votes,
	}

	var htmlBuffer strings.Builder
	if err := announcementHTMLTemplate.Execute(&htmlBuffer, data); err != nil {
		return "", ""
	}
	var textBuffer strings.Builder
	if err := announcementTextTemplate.Execute(&textBuffer, data); err != nil {
		return "", ""
	}
	return htmlBuffer.String(), textBuffer.String()
}

func announcementRoleLabel(role string) string {
	for _, item := range models.GroupRoles {
		if item.Key == role {
			return item.Label
		}
	}
	return ""
}

func announcementSchedule(election *models.Election, location *time.Location) (string, string) {
	if location == nil {
		location = time.Local
	}
	format := func(value *time.Time) string {
		if value == nil {
			return ""
		}
		return value.In(location).Format("02/01/2006 à 15:04")
	}
	return format(election.OpensAt), format(election.ClosesAt)
}

func truncateRunes(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}

const announcementStyle = `
body { margin: 0; padding: 24px; background: #f8fafc; color: #172033; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; line-height: 1.55; }
.container { max-width: 620px; margin: 0 auto; background: #ffffff; border: 1px solid #e2e8f0; border-radius: 12px; padding: 28px; }
h1 { margin: 0 0 12px; font-size: 22px; }
h2 { margin: 28px 0 10px; font-size: 16px; text-transform: uppercase; letter-spacing: .04em; color: #475569; }
.intro { white-space: pre-line; margin: 0 0 8px; }
.election { border-top: 1px solid #e2e8f0; padding: 14px 0; }
.election:first-child { border-top: 0; }
.election h3 { margin: 0; font-size: 16px; }
.meta { margin: 3px 0 0; color: #64748b; font-size: 13px; }
.description { margin: 8px 0 0; }
.button { display: inline-block; margin-top: 10px; background: #7c005a; color: #ffffff !important; text-decoration: none; padding: 8px 14px; border-radius: 8px; font-size: 14px; font-weight: 600; }
.footer { margin-top: 26px; padding-top: 16px; border-top: 1px solid #e2e8f0; color: #64748b; font-size: 12px; }
`

var announcementHTMLTemplate = template.Must(template.New("announcement-html").Parse(`<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8">
<style>` + announcementStyle + `</style>
</head>
<body>
<div class="container">
<img src="{{.AppURL}}/logo.png" alt="ElectTN" width="48" height="48" style="display: block; width: 48px; height: 48px; margin: 0 0 18px; border: 0;">
{{if .RecipientName}}<p>Bonjour {{.RecipientName}},</p>{{else}}<p>Bonjour,</p>{{end}}
{{if .Intro}}<p class="intro">{{.Intro}}</p>{{end}}
<p>Voici les élections liées à votre compte ElectTN.</p>
{{if .Candidacies}}
<h2>Candidatures ouvertes</h2>
{{range .Candidacies}}
<div class="election">
<h3>{{.Title}}{{if .RoleLabel}} — {{.RoleLabel}}{{end}}</h3>
{{if .GroupTitle}}<p class="meta">{{.GroupTitle}}</p>{{end}}
{{if .Description}}<p class="description">{{.Description}}</p>{{end}}
{{if .OpensAt}}<p class="meta">Candidatures closes à l'ouverture du scrutin le {{.OpensAt}}</p>{{end}}
<a class="button" href="{{.URL}}">Déposer ma candidature</a>
</div>
{{end}}
{{end}}
{{if .Upcoming}}
<h2>Scrutins à venir</h2>
{{range .Upcoming}}
<div class="election">
<h3>{{.Title}}{{if .RoleLabel}} — {{.RoleLabel}}{{end}}</h3>
{{if .GroupTitle}}<p class="meta">{{.GroupTitle}}</p>{{end}}
{{if .Description}}<p class="description">{{.Description}}</p>{{end}}
{{if .OpensAt}}<p class="meta">Ouverture le {{.OpensAt}}{{if .ClosesAt}} · fermeture le {{.ClosesAt}}{{end}}</p>{{else}}<p class="meta">Ouverture prochaine</p>{{end}}
<a class="button" href="{{.URL}}">Consulter l'élection</a>
</div>
{{end}}
{{end}}
{{if .Votes}}
<h2>Votes ouverts</h2>
{{range .Votes}}
<div class="election">
<h3>{{.Title}}{{if .RoleLabel}} — {{.RoleLabel}}{{end}}</h3>
{{if .GroupTitle}}<p class="meta">{{.GroupTitle}}</p>{{end}}
{{if .Description}}<p class="description">{{.Description}}</p>{{end}}
{{if .ClosesAt}}<p class="meta">Fermeture le {{.ClosesAt}}</p>{{end}}
<a class="button" href="{{.URL}}">Voter</a>
</div>
{{end}}
{{end}}
<p class="footer">Vous recevez ce message parce qu'un compte ElectTN est associé à cette adresse email. Si vous pensez qu'il s'agit d'une erreur, contactez l'organisation.</p>
</div>
</body>
</html>
`))

var announcementTextTemplate = texttemplate.Must(texttemplate.New("announcement-text").Parse(`{{if .RecipientName}}Bonjour {{.RecipientName}},{{else}}Bonjour,{{end}}

{{if .Intro}}{{.Intro}}

{{end}}Voici les élections liées à votre compte ElectTN.
{{if .Candidacies}}
CANDIDATURES OUVERTES
{{range .Candidacies}}
- {{.Title}}{{if .RoleLabel}} ({{.RoleLabel}}){{end}}
{{if .GroupTitle}}  {{.GroupTitle}}
{{end}}{{if .Description}}  {{.Description}}
{{end}}{{if .OpensAt}}  Candidatures closes à l'ouverture du scrutin le {{.OpensAt}}
{{end}}  {{.URL}}
{{end}}{{end}}
{{if .Upcoming}}
SCRUTINS À VENIR
{{range .Upcoming}}
- {{.Title}}{{if .RoleLabel}} ({{.RoleLabel}}){{end}}
{{if .GroupTitle}}  {{.GroupTitle}}
{{end}}{{if .Description}}  {{.Description}}
{{end}}{{if .OpensAt}}  Ouverture le {{.OpensAt}}{{if .ClosesAt}} · fermeture le {{.ClosesAt}}{{end}}
{{else}}  Ouverture prochaine
{{end}}  {{.URL}}
{{end}}{{end}}
{{if .Votes}}
VOTES OUVERTS
{{range .Votes}}
- {{.Title}}{{if .RoleLabel}} ({{.RoleLabel}}){{end}}
{{if .GroupTitle}}  {{.GroupTitle}}
{{end}}{{if .Description}}  {{.Description}}
{{end}}{{if .OpensAt}}  Ouverture le {{.OpensAt}}
{{end}}{{if .ClosesAt}}  Fermeture le {{.ClosesAt}}
{{end}}  {{.URL}}
{{end}}{{end}}
Vous recevez ce message parce qu'un compte ElectTN est associé à cette adresse email.
`))
