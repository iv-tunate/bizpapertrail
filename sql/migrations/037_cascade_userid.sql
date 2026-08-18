-- +goose Up

ALTER TABLE business_account 
    DROP CONSTRAINT IF EXISTS business_account_user_id_fkey;

ALTER TABLE business_account 
    ADD CONSTRAINT business_account_user_id_fkey 
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
