-- +goose Up
-- +goose StatementBegin

ALTER TABLE business_manager
    ADD COLUMN verified BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN must_reset_password BOOLEAN NOT NULL DEFAULT TRUE;

INSERT INTO business_account_manager (business_id, business_manager_id)
SELECT business_id, id FROM business_manager WHERE business_id IS NOT NULL
ON CONFLICT (business_id, business_manager_id) DO NOTHING;

ALTER TABLE business_manager DROP COLUMN business_id;
ALTER TABLE business_manager ALTER COLUMN role SET DEFAULT 'manager';
ALTER TABLE business_manager ADD CONSTRAINT business_manager_email_lower CHECK (email = lower(email));

CREATE UNIQUE INDEX business_manager_email_key ON business_manager (email);
CREATE INDEX business_manager_owner_idx ON business_manager (owner_id);
CREATE INDEX business_account_manager_manager_idx ON business_account_manager (business_manager_id);
CREATE INDEX business_account_manager_business_idx ON business_account_manager (business_id);

-- An email can belong to ONE identity: either an owner (users) or a manager (business_manager).
-- The advisory lock serialises two concurrent inserts of the same email across the two tables.
CREATE FUNCTION enforce_unique_identity_email() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.email IS NOT DISTINCT FROM OLD.email THEN
        RETURN NEW;
    END IF;

    PERFORM pg_advisory_xact_lock(hashtext(lower(NEW.email)));

    IF TG_TABLE_NAME = 'users' THEN
        IF EXISTS (SELECT 1 FROM business_manager WHERE email = lower(NEW.email)) THEN
            RAISE EXCEPTION 'email already in use' USING ERRCODE = '23505';
        END IF;
    ELSE
        IF EXISTS (SELECT 1 FROM users WHERE lower(email) = lower(NEW.email)) THEN
            RAISE EXCEPTION 'email already in use' USING ERRCODE = '23505';
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_identity_email
    BEFORE INSERT OR UPDATE OF email ON users
    FOR EACH ROW EXECUTE FUNCTION enforce_unique_identity_email();

CREATE TRIGGER business_manager_identity_email
    BEFORE INSERT OR UPDATE OF email ON business_manager
    FOR EACH ROW EXECUTE FUNCTION enforce_unique_identity_email();

-- Safety net behind the handler checks:
--   * a manager can only be attached to a business owned by the same owner
--   * a business can never have more than 3 team members (row lock stops two parallel adds racing past 3)
CREATE FUNCTION enforce_team_membership() RETURNS trigger AS $$
DECLARE
    biz_owner UUID;
    mgr_owner UUID;
    members   INT;
BEGIN
    SELECT user_id INTO biz_owner FROM business_account WHERE id = NEW.business_id FOR UPDATE;
    SELECT owner_id INTO mgr_owner FROM business_manager WHERE id = NEW.business_manager_id;

    IF biz_owner IS NULL OR mgr_owner IS NULL OR biz_owner <> mgr_owner THEN
        RAISE EXCEPTION 'a manager can only join a business of the same owner' USING ERRCODE = '23514';
    END IF;

    SELECT count(*) INTO members FROM business_account_manager WHERE business_id = NEW.business_id;
    IF members >= 3 THEN
        RAISE EXCEPTION 'a business can have at most 3 team members' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER business_account_manager_rules
    BEFORE INSERT ON business_account_manager
    FOR EACH ROW EXECUTE FUNCTION enforce_team_membership();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS business_account_manager_rules ON business_account_manager;
DROP TRIGGER IF EXISTS business_manager_identity_email ON business_manager;
DROP TRIGGER IF EXISTS users_identity_email ON users;
DROP FUNCTION IF EXISTS enforce_team_membership();
DROP FUNCTION IF EXISTS enforce_unique_identity_email();
-- +goose StatementEnd
