package handlers

import (
	"fmt"
	"net/http"
	"time"

	"elect-tn-backend/internal/api"
	"elect-tn-backend/internal/auth"
	"elect-tn-backend/internal/models"
	"elect-tn-backend/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/nullable"
	"github.com/oapi-codegen/runtime/types"
)

// nullableTimeValue converts an optional JSON field to a nil-able time. An
// absent or null field yields nil; callers use IsSpecified to tell "clear"
// apart from "leave unchanged". A value that fails to convert is reported
// instead of silently clearing the field.
func nullableTimeValue(value nullable.Nullable[time.Time]) (*time.Time, error) {
	if !value.IsSpecified() || value.IsNull() {
		return nil, nil
	}
	t, err := value.Get()
	if err != nil {
		return nil, fmt.Errorf("invalid date: %w", err)
	}
	return &t, nil
}

// Helper function to convert string to pointer string
func stringPtr(s string) *string {
	return &s
}

// apiError builds the generated Error payload so every handler returns the same
// shape without repeating pointer boilerplate.
func apiError(code, message string) api.Error {
	return api.Error{
		Error:   stringPtr(code),
		Message: stringPtr(message),
	}
}

// electionToAPI converts an election model to its API representation.
func electionToAPI(election *models.Election) api.Election {
	uuidVal := types.UUID(election.UUID)
	title := election.Title
	description := stringPtr(election.Description)
	isOpen := election.IsOpen
	isLiveResults := election.IsLiveResults
	createdByUUID := types.UUID(election.CreatedByUUID)
	createdAt := election.CreatedAt
	updatedAt := election.UpdatedAt

	response := api.Election{
		Uuid:              &uuidVal,
		Title:             &title,
		Description:       description,
		IsOpen:            &isOpen,
		IsLiveResults:     &isLiveResults,
		HasBeenOpened:     &election.HasBeenOpened,
		ManualCandidacies: &election.ManualCandidacies,
		CreatedByUuid:     &createdByUUID,
		CreatedAt:         &createdAt,
		UpdatedAt:         &updatedAt,
		OpensAt:           election.OpensAt,
		ClosesAt:          election.ClosesAt,
	}

	if election.GroupUUID != nil {
		groupUUID := types.UUID(*election.GroupUUID)
		response.GroupUuid = &groupUUID
	}
	if election.Role != "" {
		role := election.Role
		response.Role = &role
	}

	voterGroupUUIDs := make([]types.UUID, 0)
	candidateGroupUUIDs := make([]types.UUID, 0)
	for _, audience := range election.Audiences {
		switch audience.Kind {
		case models.AudienceKindVote:
			voterGroupUUIDs = append(voterGroupUUIDs, types.UUID(audience.UserGroupUUID))
		case models.AudienceKindCandidacy:
			candidateGroupUUIDs = append(candidateGroupUUIDs, types.UUID(audience.UserGroupUUID))
		}
	}
	response.VoterGroupUuids = &voterGroupUUIDs
	response.CandidateGroupUuids = &candidateGroupUUIDs

	return response
}

// userGroupToAPI converts a user group model (with its aggregate counts) to the
// generated API representation.
func userGroupToAPI(group *services.UserGroupWithCounts) api.UserGroup {
	uuidVal := types.UUID(group.UUID)
	name := group.Name
	description := stringPtr(group.Description)
	createdByUUID := types.UUID(group.CreatedByUUID)
	memberCount := group.MemberCount
	electionCount := group.ElectionCount
	createdAt := group.CreatedAt
	updatedAt := group.UpdatedAt

	return api.UserGroup{
		Uuid:          &uuidVal,
		Name:          &name,
		Description:   description,
		CreatedByUuid: &createdByUUID,
		MemberCount:   &memberCount,
		ElectionCount: &electionCount,
		CreatedAt:     &createdAt,
		UpdatedAt:     &updatedAt,
	}
}

func userGroupMemberToAPI(member *services.UserGroupMemberView) api.UserGroupMember {
	userUUID := types.UUID(member.UserUUID)
	email := types.Email(member.Email)
	name := member.Name
	addedAt := member.AddedAt

	return api.UserGroupMember{
		UserUuid:    &userUUID,
		Email:       &email,
		Name:        &name,
		AddedAt:     &addedAt,
		LastLoginAt: member.LastLoginAt,
	}
}

func userToAPI(user *models.User) api.User {
	uuidVal := types.UUID(user.UUID)
	email := types.Email(user.Email)
	name := user.Name
	isAdmin := user.IsAdmin
	createdAt := user.CreatedAt
	updatedAt := user.UpdatedAt

	return api.User{
		Uuid:        &uuidVal,
		Email:       &email,
		Name:        &name,
		IsAdmin:     &isAdmin,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   &createdAt,
		UpdatedAt:   &updatedAt,
	}
}

// candidacyWithUserToAPI converts the joined candidacy view used by the list
// endpoint. Manually created candidates have no user UUID and use Name instead.
func candidacyWithUserToAPI(candidacy *services.CandidacyWithUser) api.Candidacy {
	uuidVal := types.UUID(candidacy.UUID)
	electionUUID := types.UUID(candidacy.ElectionUUID)
	userName := candidacy.UserName
	name := candidacy.Name
	message := candidacy.Message
	hasLogo := candidacy.HasLogo
	createdAt := candidacy.CreatedAt

	response := api.Candidacy{
		Uuid:          &uuidVal,
		ElectionUuid:  &electionUUID,
		UserName:      &userName,
		Name:          &name,
		Message:       &message,
		HasLogo:       &hasLogo,
		LogoUpdatedAt: candidacy.LogoUpdatedAt,
		CreatedAt:     &createdAt,
	}

	if candidacy.UserUUID != nil {
		userUUID := types.UUID(*candidacy.UserUUID)
		response.UserUuid = &userUUID
	}

	return response
}

// candidacyModelToAPI converts a freshly created candidacy. UserName is left
// empty on purpose: the caller only needs the new identifier and stored fields.
func candidacyModelToAPI(candidacy *models.Candidacy) api.Candidacy {
	uuidVal := types.UUID(candidacy.UUID)
	electionUUID := types.UUID(candidacy.ElectionUUID)
	userName := ""
	name := candidacy.Name
	message := candidacy.Message
	hasLogo := false
	createdAt := candidacy.CreatedAt

	response := api.Candidacy{
		Uuid:         &uuidVal,
		ElectionUuid: &electionUUID,
		UserName:     &userName,
		Name:         &name,
		Message:      &message,
		HasLogo:      &hasLogo,
		CreatedAt:    &createdAt,
	}

	if candidacy.UserUUID != nil {
		userUUID := types.UUID(*candidacy.UserUUID)
		response.UserUuid = &userUUID
	}

	return response
}

func importReportToAPI(report *services.UserImportReport) api.UserImportReport {
	totalRows := report.TotalRows
	createdUsers := report.CreatedUsers
	existingUsers := report.ExistingUsers
	addedMembers := report.AddedMembers
	alreadyMembers := report.AlreadyMembers

	skipped := make([]api.ImportSkip, len(report.Skipped))
	for i, item := range report.Skipped {
		line := item.Line
		reason := item.Reason
		skip := api.ImportSkip{Line: &line, Reason: &reason}
		if item.Email != "" {
			email := item.Email
			skip.Email = &email
		}
		skipped[i] = skip
	}

	return api.UserImportReport{
		TotalRows:      &totalRows,
		CreatedUsers:   &createdUsers,
		ExistingUsers:  &existingUsers,
		AddedMembers:   &addedMembers,
		AlreadyMembers: &alreadyMembers,
		Skipped:        &skipped,
	}
}

func uuidSlice(values *[]types.UUID) []uuid.UUID {
	if values == nil {
		return nil
	}
	result := make([]uuid.UUID, len(*values))
	for i, value := range *values {
		result[i] = uuid.UUID(value)
	}
	return result
}

// electionGroupToAPI converts an election group model to its API representation.
func electionGroupToAPI(group *models.ElectionGroup) api.ElectionGroup {
	uuidVal := types.UUID(group.UUID)
	title := group.Title
	description := stringPtr(group.Description)
	createdByUUID := types.UUID(group.CreatedByUUID)
	createdAt := group.CreatedAt
	updatedAt := group.UpdatedAt

	elections := make([]api.Election, len(group.Elections))
	for i := range group.Elections {
		elections[i] = electionToAPI(&group.Elections[i])
	}

	return api.ElectionGroup{
		Uuid:          &uuidVal,
		Title:         &title,
		Description:   description,
		CreatedByUuid: &createdByUUID,
		CreatedAt:     &createdAt,
		UpdatedAt:     &updatedAt,
		Elections:     &elections,
	}
}

// ballotToAPI converts the grouped ballot returned by the service. Already
// voted elections stay in the payload so the page can show them as done.
func ballotToAPI(ballot *services.Ballot) api.Ballot {
	groups := make([]api.BallotGroup, len(ballot.Groups))
	for i, group := range ballot.Groups {
		groupUUID := types.UUID(group.UUID)
		title := group.Title
		description := stringPtr(group.Description)

		elections := make([]api.BallotElection, len(group.Elections))
		for j, item := range group.Elections {
			candidacies := make([]api.Candidacy, len(item.Candidacies))
			for k, candidacy := range item.Candidacies {
				candidacies[k] = candidacyWithUserToAPI(candidacy)
			}

			election := electionToAPI(item.Election)
			hasVoted := item.HasVoted
			votedBlank := item.VotedBlank
			elections[j] = api.BallotElection{
				Election:    &election,
				Candidacies: &candidacies,
				HasVoted:    &hasVoted,
				VotedBlank:  &votedBlank,
			}
		}

		groups[i] = api.BallotGroup{
			Uuid:        &groupUUID,
			Title:       &title,
			Description: description,
			Elections:   &elections,
		}
	}

	return api.Ballot{Groups: &groups}
}

// electionResultsToAPI converts the service result rows to the generated API
// type. Keeping the conversion here isolates the wire shape from the model.
func electionResultsToAPI(results *models.ElectionResults) api.ElectionResults {
	electionUUID := types.UUID(results.ElectionUUID)
	title := results.ElectionTitle
	totalVotes := int32(results.TotalVotes)
	blankVotes := int32(results.BlankVotes)
	blankPercentage := float32(results.BlankPercentage)

	rows := make([]api.ElectionResult, len(results.Results))
	for i, row := range results.Results {
		candidacyUUID := types.UUID(row.CandidacyUUID)
		candidateName := row.CandidateName
		voteCount := int32(row.VoteCount)
		percentage := float32(row.Percentage)
		hasLogo := row.HasLogo
		rows[i] = api.ElectionResult{
			CandidacyUuid: &candidacyUUID,
			CandidateName: &candidateName,
			VoteCount:     &voteCount,
			Percentage:    &percentage,
			HasLogo:       &hasLogo,
			LogoUpdatedAt: row.LogoUpdatedAt,
		}
	}

	return api.ElectionResults{
		ElectionUuid:    &electionUUID,
		ElectionTitle:   &title,
		TotalVotes:      &totalVotes,
		BlankVotes:      &blankVotes,
		BlankPercentage: &blankPercentage,
		Results:         &rows,
	}
}

// GetUserFromSession retrieves the current user from the session.
// Authentication is already validated by the middleware, so an error here means
// the session is corrupt and the request must be rejected instead of panicking.
func (s *ServerHandler) GetUserFromSession(c echo.Context) (userID uuid.UUID, isAdmin bool, err error) {
	// The authenticator stores the user freshly loaded from the database, so
	// role changes apply immediately instead of using the session snapshot.
	// Fail closed: an authenticated route without this value is a bug, and the
	// old fallback trusted an admin flag that could be stale.
	value := c.Get(auth.UserContextKey)
	user, ok := value.(*models.User)
	if !ok || user == nil {
		return uuid.Nil, false, services.ErrNotAuthenticated
	}

	return user.UUID, user.IsAdmin, nil
}

// unauthorized is returned when the session exists but cannot be trusted.
func unauthorized(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, api.Error{
		Error:   stringPtr("unauthorized"),
		Message: stringPtr("Invalid or expired session"),
	})
}
