-- +goose Up

CREATE INDEX idx_policies_category ON policies (category);

ALTER TABLE user_policies DROP CONSTRAINT user_policies_pkey;

ALTER TABLE user_policies DROP COLUMN id;

ALTER TABLE user_policies DROP CONSTRAINT user_policies_user_id_policy_id_key;

ALTER TABLE user_policies ADD PRIMARY KEY (user_id, policy_id);

CREATE INDEX idx_user_policies_policy_id ON user_policies (policy_id);

CREATE INDEX idx_invoice_users ON invoice (user_id);

CREATE INDEX idx_invoice_item_invoice ON invoice_item(invoice_id);

CREATE INDEX idx_receipt_users ON receipt (user_id);

CREATE INDEX idx_receipt_invoice ON receipt(invoice_id);

CREATE INDEX idx_users_email ON users (email);