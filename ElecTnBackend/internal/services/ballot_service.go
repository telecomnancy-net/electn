package services

import (
	"fmt"
	"sort"

	"elect-tn-backend/internal/models"

	"github.com/google/uuid"
)

// Ballot is the set of open club elections a user may vote in, grouped by club.
// Standalone elections are deliberately excluded: the ballot page is meant for
// the twenty-or-so club elections that are usually held at the same time.
type Ballot struct {
	Groups []*BallotGroup
}

type BallotGroup struct {
	UUID        uuid.UUID
	Title       string
	Description string
	Elections   []*BallotElection
}

type BallotElection struct {
	Election    *models.Election
	Candidacies []*CandidacyWithUser
	HasVoted    bool
	VotedBlank  bool
}

// ballotRoleOrder keeps the three club roles in their canonical order instead
// of relying on the alphabetical order of the role keys.
var ballotRoleOrder = map[string]int{
	models.RolePresident: 0,
	models.RoleSecretary: 1,
	models.RoleTreasurer: 2,
}

func ballotRolePosition(role string) int {
	if position, ok := ballotRoleOrder[role]; ok {
		return position
	}
	return len(ballotRoleOrder)
}

// GetBallot returns every open club election the user can vote in. Elections
// the user already voted in are included with their status so the page can grey
// them out; elections outside the user's electorate are omitted entirely.
func (s *ElectionService) GetBallot(userUUID uuid.UUID) (*Ballot, error) {
	memberGroups, err := s.userGroupUUIDs(userUUID)
	if err != nil {
		return nil, err
	}

	var elections []*models.Election
	if err := s.db.
		Preload("Audiences").
		Preload("Group").
		Where("is_open = ? AND group_uuid IS NOT NULL", true).
		Find(&elections).Error; err != nil {
		return nil, fmt.Errorf("failed to list open club elections: %w", err)
	}

	eligible := make([]*models.Election, 0, len(elections))
	for _, election := range elections {
		if ballotEligible(election, memberGroups) {
			eligible = append(eligible, election)
		}
	}
	if len(eligible) == 0 {
		return &Ballot{Groups: []*BallotGroup{}}, nil
	}

	electionUUIDs := make([]uuid.UUID, len(eligible))
	for i, election := range eligible {
		electionUUIDs[i] = election.UUID
	}

	candidacies, err := s.ballotCandidacies(electionUUIDs)
	if err != nil {
		return nil, err
	}

	trackings, err := s.ballotTrackings(userUUID, electionUUIDs)
	if err != nil {
		return nil, err
	}

	groups := make(map[uuid.UUID]*BallotGroup)
	ordered := make([]*BallotGroup, 0)
	for _, election := range eligible {
		if election.Group == nil {
			continue
		}

		group, exists := groups[election.Group.UUID]
		if !exists {
			group = &BallotGroup{
				UUID:        election.Group.UUID,
				Title:       election.Group.Title,
				Description: election.Group.Description,
			}
			groups[election.Group.UUID] = group
			ordered = append(ordered, group)
		}

		item := &BallotElection{
			Election:    election,
			Candidacies: candidacies[election.UUID],
		}
		if item.Candidacies == nil {
			item.Candidacies = []*CandidacyWithUser{}
		}
		if tracking, voted := trackings[election.UUID]; voted {
			item.HasVoted = true
			item.VotedBlank = tracking.IsBlank
		}
		group.Elections = append(group.Elections, item)
	}

	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Title != ordered[j].Title {
			return ordered[i].Title < ordered[j].Title
		}
		return ordered[i].UUID.String() < ordered[j].UUID.String()
	})
	for _, group := range ordered {
		sort.SliceStable(group.Elections, func(i, j int) bool {
			left := group.Elections[i].Election
			right := group.Elections[j].Election
			if ballotRolePosition(left.Role) != ballotRolePosition(right.Role) {
				return ballotRolePosition(left.Role) < ballotRolePosition(right.Role)
			}
			return left.Title < right.Title
		})
	}

	return &Ballot{Groups: ordered}, nil
}

// userGroupUUIDs loads the user's memberships once so eligibility can be
// evaluated for every election without a query per election. Deleted groups are
// ignored, matching the audience check used when a vote is cast.
func (s *ElectionService) userGroupUUIDs(userUUID uuid.UUID) (map[uuid.UUID]struct{}, error) {
	var ids []uuid.UUID
	if err := s.db.Model(&models.UserGroupMember{}).
		Joins("JOIN user_groups ON user_groups.uuid = user_group_members.user_group_uuid AND user_groups.deleted_at IS NULL").
		Where("user_group_members.user_uuid = ?", userUUID).
		Pluck("user_group_members.user_group_uuid", &ids).Error; err != nil {
		return nil, fmt.Errorf("failed to list user groups: %w", err)
	}

	memberships := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		memberships[id] = struct{}{}
	}
	return memberships, nil
}

// ballotEligible mirrors isEligible: no vote audience means everyone may vote,
// otherwise one matching group membership is enough.
func ballotEligible(election *models.Election, memberGroups map[uuid.UUID]struct{}) bool {
	restricted := false
	for _, audience := range election.Audiences {
		if audience.Kind != models.AudienceKindVote {
			continue
		}
		restricted = true
		if _, member := memberGroups[audience.UserGroupUUID]; member {
			return true
		}
	}
	return !restricted
}

// ballotCandidacies fetches the candidates of every election in one query,
// keeping the same joined view as the per-election endpoint.
func (s *ElectionService) ballotCandidacies(electionUUIDs []uuid.UUID) (map[uuid.UUID][]*CandidacyWithUser, error) {
	var rows []*CandidacyWithUser
	err := s.db.Model(&models.Candidacy{}).
		Select(`candidacies.uuid,
			candidacies.user_uuid,
			candidacies.election_uuid,
			COALESCE(users.name, '') AS user_name,
			candidacies.name,
			candidacies.message,
			candidacies.created_at,
			candidacies.updated_at,
			(candidacy_logos.candidacy_uuid IS NOT NULL) AS has_logo,
			candidacy_logos.updated_at AS logo_updated_at`).
		Joins("LEFT JOIN users ON users.uuid = candidacies.user_uuid AND users.deleted_at IS NULL").
		Joins("LEFT JOIN candidacy_logos ON candidacy_logos.candidacy_uuid = candidacies.uuid").
		Where("candidacies.election_uuid IN ?", electionUUIDs).
		Order("COALESCE(users.name, candidacies.name) ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get ballot candidacies: %w", err)
	}

	byElection := make(map[uuid.UUID][]*CandidacyWithUser, len(electionUUIDs))
	for _, row := range rows {
		byElection[row.ElectionUUID] = append(byElection[row.ElectionUUID], row)
	}
	return byElection, nil
}

func (s *ElectionService) ballotTrackings(userUUID uuid.UUID, electionUUIDs []uuid.UUID) (map[uuid.UUID]models.UserVoteTracking, error) {
	var trackings []models.UserVoteTracking
	if err := s.db.
		Where("user_uuid = ? AND election_uuid IN ?", userUUID, electionUUIDs).
		Find(&trackings).Error; err != nil {
		return nil, fmt.Errorf("failed to get ballot vote status: %w", err)
	}

	byElection := make(map[uuid.UUID]models.UserVoteTracking, len(trackings))
	for _, tracking := range trackings {
		byElection[tracking.ElectionUUID] = tracking
	}
	return byElection, nil
}
