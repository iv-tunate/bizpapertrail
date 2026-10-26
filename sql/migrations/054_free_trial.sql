-- +goose Up

-- One free trial per person. The row stays even if the account is deleted, so deleting and
-- re-registering with the same email (or a gmail +tag / dot variant of it) cannot start a second trial.
CREATE TABLE trial_claims (
    email      TEXT PRIMARY KEY,
    user_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE trial_claims;
