-- +goose Up
-- An election can be deleted after it was announced: the per-recipient bodies
-- are already rendered and stored, so the campaign remains a valid audit trail.
-- Only the "which elections were selected" link is informational, so it must go
-- with the election instead of blocking its deletion.
ALTER TABLE email_campaign_elections
    DROP CONSTRAINT IF EXISTS fk_email_campaign_elections_election;

ALTER TABLE email_campaign_elections
    ADD CONSTRAINT fk_email_campaign_elections_election
    FOREIGN KEY (election_uuid) REFERENCES elections (uuid) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE email_campaign_elections
    DROP CONSTRAINT IF EXISTS fk_email_campaign_elections_election;

ALTER TABLE email_campaign_elections
    ADD CONSTRAINT fk_email_campaign_elections_election
    FOREIGN KEY (election_uuid) REFERENCES elections (uuid);
