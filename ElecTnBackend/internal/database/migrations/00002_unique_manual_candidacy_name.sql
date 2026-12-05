-- +goose Up
-- Manual candidacies (user_uuid IS NULL) are keyed by their display name, but
-- only the application enforced it with a COUNT check. The existing partial
-- unique index on (user_uuid, election_uuid) does not help: Postgres treats
-- NULL users as distinct, so two concurrent inserts with the same name were
-- both accepted. This index makes the rule a database invariant.
--
-- Existing databases may already hold duplicates (that is the bug being
-- fixed), and a failing migration would prevent the application from starting.
-- Duplicates are therefore renamed once, with a suffix derived from their UUID
-- so the generated names cannot collide either.

WITH duplicates AS (
    SELECT uuid,
           ROW_NUMBER() OVER (
               PARTITION BY election_uuid, LOWER(name)
               ORDER BY created_at, uuid
           ) AS position
    FROM candidacies
    WHERE user_uuid IS NULL
      AND deleted_at IS NULL
)
UPDATE candidacies AS c
SET name = LEFT(c.name, 200) || ' [' || LEFT(c.uuid::text, 8) || ']'
FROM duplicates AS d
WHERE c.uuid = d.uuid
  AND d.position > 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_candidacy_election_manual_name
    ON candidacies (election_uuid, LOWER(name))
    WHERE user_uuid IS NULL
      AND deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_candidacy_election_manual_name;
