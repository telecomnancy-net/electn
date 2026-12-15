-- +goose Up
-- Blank votes are no longer stored separately: the tracking row only proves a
-- user voted, and the blank count is derived from the turnout (trackings minus
-- candidate votes). The database can no longer tell who voted blank.
ALTER TABLE user_vote_trackings DROP COLUMN IF EXISTS is_blank;
DROP TABLE IF EXISTS blank_vote_counts;

-- +goose Down
ALTER TABLE user_vote_trackings ADD COLUMN IF NOT EXISTS is_blank boolean DEFAULT false;

CREATE TABLE IF NOT EXISTS blank_vote_counts (
    election_uuid uuid NOT NULL,
    vote_count bigint DEFAULT 0,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT blank_vote_counts_pkey PRIMARY KEY (election_uuid),
    CONSTRAINT fk_blank_vote_counts_election FOREIGN KEY (election_uuid) REFERENCES elections (uuid)
);
