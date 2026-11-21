package models

import (
	"github.com/google/uuid"
)

// ElectionResultRow is one candidate line in the results. A typed slice keeps
// the service and the HTTP layer aligned instead of passing map[string]any.
type ElectionResultRow struct {
	CandidacyUUID uuid.UUID `json:"candidacy_uuid"`
	CandidateName string    `json:"candidate_name"`
	VoteCount     int       `json:"vote_count"`
	Percentage    float64   `json:"percentage"`
}

type ElectionResults struct {
	ElectionUUID  uuid.UUID           `json:"election_uuid"`
	ElectionTitle string              `json:"election_title"`
	TotalVotes    int                 `json:"total_votes"`
	Results       []ElectionResultRow `json:"results"`
}
