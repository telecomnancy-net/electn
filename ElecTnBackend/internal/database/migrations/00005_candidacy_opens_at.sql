-- +goose Up
-- The candidacy period now has an optional start date. It has no end date of
-- its own: the first opening of the vote still ends candidacies, and the
-- derived phase is computed from this date instead of a scheduler transition.
ALTER TABLE elections ADD COLUMN IF NOT EXISTS candidacy_opens_at timestamptz;

-- +goose Down
ALTER TABLE elections DROP COLUMN IF EXISTS candidacy_opens_at;
