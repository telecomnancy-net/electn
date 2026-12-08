-- +goose Up
-- Email campaigns are the audit trail of an announcement: the admin request is
-- stored once, then each recipient and its per-user rendered message are kept
-- so a restart can resume the send without recomputing an audience that may
-- have changed meanwhile.

CREATE TABLE IF NOT EXISTS email_campaigns (
    uuid uuid NOT NULL,
    subject text NOT NULL,
    intro text NOT NULL DEFAULT '',
    created_by_uuid uuid NOT NULL,
    status character varying(16) NOT NULL DEFAULT 'queued',
    total_recipients bigint NOT NULL DEFAULT 0,
    sent_count bigint NOT NULL DEFAULT 0,
    failed_count bigint NOT NULL DEFAULT 0,
    last_error text NOT NULL DEFAULT '',
    created_at timestamptz,
    started_at timestamptz,
    finished_at timestamptz,
    CONSTRAINT email_campaigns_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_email_campaigns_creator FOREIGN KEY (created_by_uuid) REFERENCES users (uuid)
);

CREATE TABLE IF NOT EXISTS email_campaign_elections (
    campaign_uuid uuid NOT NULL,
    election_uuid uuid NOT NULL,
    CONSTRAINT email_campaign_elections_pkey PRIMARY KEY (campaign_uuid, election_uuid),
    CONSTRAINT fk_email_campaign_elections_campaign FOREIGN KEY (campaign_uuid) REFERENCES email_campaigns (uuid) ON DELETE CASCADE,
    CONSTRAINT fk_email_campaign_elections_election FOREIGN KEY (election_uuid) REFERENCES elections (uuid)
);

CREATE TABLE IF NOT EXISTS email_campaign_recipients (
    uuid uuid NOT NULL,
    campaign_uuid uuid NOT NULL,
    user_uuid uuid NOT NULL,
    email text NOT NULL,
    status character varying(16) NOT NULL DEFAULT 'pending',
    html_body text NOT NULL DEFAULT '',
    text_body text NOT NULL DEFAULT '',
    last_error text NOT NULL DEFAULT '',
    sent_at timestamptz,
    CONSTRAINT email_campaign_recipients_pkey PRIMARY KEY (uuid),
    CONSTRAINT fk_email_campaign_recipients_campaign FOREIGN KEY (campaign_uuid) REFERENCES email_campaigns (uuid) ON DELETE CASCADE,
    CONSTRAINT fk_email_campaign_recipients_user FOREIGN KEY (user_uuid) REFERENCES users (uuid)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_email_campaign_recipient
    ON email_campaign_recipients (campaign_uuid, user_uuid);

CREATE INDEX IF NOT EXISTS idx_email_campaign_recipients_status
    ON email_campaign_recipients (campaign_uuid, status);

-- A single campaign may be queued or sending at a time. This is what makes the
-- "send" button idempotent enough: a double click cannot enqueue two mailings.
CREATE UNIQUE INDEX IF NOT EXISTS idx_email_campaigns_active
    ON email_campaigns ((status IN ('queued', 'sending')))
    WHERE status IN ('queued', 'sending');

-- +goose Down
DROP TABLE IF EXISTS email_campaign_recipients;
DROP TABLE IF EXISTS email_campaign_elections;
DROP TABLE IF EXISTS email_campaigns;
