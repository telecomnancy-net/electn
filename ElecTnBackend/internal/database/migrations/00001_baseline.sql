-- +goose Up
-- Baseline schema, adopted from the GORM AutoMigrate setup that predated
-- versioned migrations. Every statement is idempotent so an existing database
-- created by AutoMigrate is adopted in place instead of being rewritten.

CREATE TABLE IF NOT EXISTS users (
    uuid uuid NOT NULL,
    email text NOT NULL,
    name text NOT NULL,
    is_admin boolean DEFAULT false,
    last_login_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    CONSTRAINT users_pkey PRIMARY KEY (uuid)
);

CREATE TABLE IF NOT EXISTS user_groups (
    uuid uuid NOT NULL,
    name text NOT NULL,
    description text,
    created_by_uuid uuid NOT NULL,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    CONSTRAINT user_groups_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_user_groups_creator FOREIGN KEY (created_by_uuid) REFERENCES users (uuid)
);

CREATE TABLE IF NOT EXISTS user_group_members (
    uuid uuid NOT NULL,
    user_group_uuid uuid NOT NULL,
    user_uuid uuid NOT NULL,
    created_at timestamptz,
    CONSTRAINT user_group_members_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_user_groups_members FOREIGN KEY (user_group_uuid) REFERENCES user_groups (uuid),
    CONSTRAINT fk_users_group_memberships FOREIGN KEY (user_uuid) REFERENCES users (uuid)
);

CREATE TABLE IF NOT EXISTS election_groups (
    uuid uuid NOT NULL,
    title text NOT NULL,
    description text,
    created_by_uuid uuid NOT NULL,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    CONSTRAINT election_groups_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_election_groups_creator FOREIGN KEY (created_by_uuid) REFERENCES users (uuid)
);

CREATE TABLE IF NOT EXISTS elections (
    uuid uuid NOT NULL,
    title text NOT NULL,
    description text,
    is_open boolean DEFAULT false,
    is_live_results boolean DEFAULT false,
    has_been_opened boolean DEFAULT false,
    opens_at timestamptz,
    closes_at timestamptz,
    manual_candidacies boolean DEFAULT false,
    created_by_uuid uuid NOT NULL,
    group_uuid uuid,
    role character varying(32),
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    CONSTRAINT elections_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_users_created_elections FOREIGN KEY (created_by_uuid) REFERENCES users (uuid),
    CONSTRAINT fk_election_groups_elections FOREIGN KEY (group_uuid) REFERENCES election_groups (uuid)
);

CREATE TABLE IF NOT EXISTS election_audiences (
    uuid uuid NOT NULL,
    election_uuid uuid NOT NULL,
    user_group_uuid uuid NOT NULL,
    kind character varying(16) NOT NULL,
    created_at timestamptz,
    CONSTRAINT election_audiences_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_elections_audiences FOREIGN KEY (election_uuid) REFERENCES elections (uuid),
    CONSTRAINT fk_election_audiences_user_group FOREIGN KEY (user_group_uuid) REFERENCES user_groups (uuid)
);

CREATE TABLE IF NOT EXISTS candidacies (
    uuid uuid NOT NULL,
    user_uuid uuid,
    election_uuid uuid NOT NULL,
    name character varying(255) DEFAULT '' NOT NULL,
    message text,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    CONSTRAINT candidacies_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_users_candidacies FOREIGN KEY (user_uuid) REFERENCES users (uuid),
    CONSTRAINT fk_elections_candidacies FOREIGN KEY (election_uuid) REFERENCES elections (uuid)
);

CREATE TABLE IF NOT EXISTS candidacy_logos (
    candidacy_uuid uuid NOT NULL,
    data bytea NOT NULL,
    content_type character varying(64) NOT NULL,
    updated_at timestamptz,
    CONSTRAINT candidacy_logos_pkey PRIMARY KEY (candidacy_uuid),
    CONSTRAINT fk_candidacies_logo FOREIGN KEY (candidacy_uuid) REFERENCES candidacies (uuid)
);

CREATE TABLE IF NOT EXISTS user_vote_trackings (
    uuid uuid NOT NULL,
    election_uuid uuid NOT NULL,
    user_uuid uuid NOT NULL,
    is_blank boolean DEFAULT false,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    CONSTRAINT user_vote_trackings_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_elections_vote_trackings FOREIGN KEY (election_uuid) REFERENCES elections (uuid),
    CONSTRAINT fk_users_vote_trackings FOREIGN KEY (user_uuid) REFERENCES users (uuid)
);

CREATE TABLE IF NOT EXISTS vote_counts (
    uuid uuid NOT NULL,
    election_uuid uuid NOT NULL,
    candidacy_uuid uuid NOT NULL,
    vote_count bigint DEFAULT 0,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT vote_counts_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_elections_vote_counts FOREIGN KEY (election_uuid) REFERENCES elections (uuid),
    CONSTRAINT fk_candidacies_vote_counts FOREIGN KEY (candidacy_uuid) REFERENCES candidacies (uuid)
);

CREATE TABLE IF NOT EXISTS blank_vote_counts (
    election_uuid uuid NOT NULL,
    vote_count bigint DEFAULT 0,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT blank_vote_counts_pkey PRIMARY KEY (election_uuid),
    CONSTRAINT fk_blank_vote_counts_election FOREIGN KEY (election_uuid) REFERENCES elections (uuid)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_groups_name ON user_groups (name);
CREATE INDEX IF NOT EXISTS idx_user_groups_deleted_at ON user_groups (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_group_member ON user_group_members (user_group_uuid, user_uuid);

CREATE INDEX IF NOT EXISTS idx_election_groups_deleted_at ON election_groups (deleted_at);

CREATE INDEX IF NOT EXISTS idx_elections_group_uuid ON elections (group_uuid);
CREATE INDEX IF NOT EXISTS idx_elections_opens_at ON elections (opens_at);
CREATE INDEX IF NOT EXISTS idx_elections_closes_at ON elections (closes_at);
CREATE INDEX IF NOT EXISTS idx_elections_deleted_at ON elections (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_election_audience ON election_audiences (election_uuid, user_group_uuid, kind);

CREATE UNIQUE INDEX IF NOT EXISTS idx_candidacy_election_user ON candidacies (user_uuid, election_uuid) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_candidacies_deleted_at ON candidacies (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_election_user ON user_vote_trackings (election_uuid, user_uuid);
CREATE INDEX IF NOT EXISTS idx_user_vote_trackings_deleted_at ON user_vote_trackings (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS idx_election_candidacy ON vote_counts (candidacy_uuid);

-- An existing database may still carry the old NOT NULL constraint on
-- candidacies.user_uuid. Manually created candidates have no account.
ALTER TABLE candidacies ALTER COLUMN user_uuid DROP NOT NULL;

-- Elections that were already opened, or that already received votes, must not
-- fall back into the candidacy phase. Idempotent: only ever sets the flag.
UPDATE elections
SET has_been_opened = true
WHERE is_open = true
   OR EXISTS (
        SELECT 1 FROM user_vote_trackings
        WHERE user_vote_trackings.election_uuid = elections.uuid
   );

-- +goose Down
DROP TABLE IF EXISTS blank_vote_counts;
DROP TABLE IF EXISTS vote_counts;
DROP TABLE IF EXISTS user_vote_trackings;
DROP TABLE IF EXISTS candidacy_logos;
DROP TABLE IF EXISTS candidacies;
DROP TABLE IF EXISTS election_audiences;
DROP TABLE IF EXISTS elections;
DROP TABLE IF EXISTS election_groups;
DROP TABLE IF EXISTS user_group_members;
DROP TABLE IF EXISTS user_groups;
DROP TABLE IF EXISTS users;
