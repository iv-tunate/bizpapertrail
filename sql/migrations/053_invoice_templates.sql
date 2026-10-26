-- +goose Up
-- +goose StatementBegin

CREATE TABLE invoice_templates (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key         TEXT UNIQUE NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    tier        TEXT NOT NULL CHECK (tier IN ('free', 'premium', 'premium-pro')),
    sort_order  INT NOT NULL DEFAULT 0,
    config      JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO invoice_templates (key, name, description, tier, sort_order, config) VALUES
    ('classic', 'Classic', 'The clean default every invoice starts with.', 'free', 0, '{"layout": "classic", "accent": "#1e3a8a", "accent2": "#1d4ed8"}'::jsonb),
    ('modern-ink', 'Modern Ink', 'A confident left accent bar and generous spacing.', 'premium', 1, '{"layout": "modern", "accent": "#111827", "accent2": "#4f46e5"}'::jsonb),
    ('minimal-mono', 'Minimal Mono', 'Hairlines, lots of air, zero noise.', 'premium', 2, '{"layout": "minimal", "accent": "#18181b", "accent2": "#52525b"}'::jsonb),
    ('ledger-forest', 'Ledger Forest', 'Table-first layout for item-heavy invoices.', 'premium', 3, '{"layout": "ledger", "accent": "#14532d", "accent2": "#16a34a"}'::jsonb),
    ('ribbon-crimson', 'Crimson Ribbon', 'A bold corner ribbon with the invoice status.', 'premium', 4, '{"layout": "ribbon", "accent": "#9f1239", "accent2": "#e11d48"}'::jsonb),
    ('split-slate', 'Slate Split', 'Business details in a tinted sidebar.', 'premium', 5, '{"layout": "split", "accent": "#334155", "accent2": "#0ea5e9"}'::jsonb),
    ('elegant-gold', 'Gilded Serif', 'Centered serif header with a gold rule.', 'premium', 6, '{"layout": "elegant", "accent": "#78350f", "accent2": "#b45309"}'::jsonb),
    ('stripe-ocean', 'Ocean Stripe', 'Fresh blue stripe header across the page.', 'premium', 7, '{"layout": "stripe", "accent": "#075985", "accent2": "#0284c7"}'::jsonb),
    ('compact-graphite', 'Compact Graphite', 'Dense and efficient, fits long item lists.', 'premium', 8, '{"layout": "compact", "accent": "#27272a", "accent2": "#71717a"}'::jsonb),
    ('bold-sunset', 'Sunset Band', 'A full-width gradient header band.', 'premium', 9, '{"layout": "bold", "accent": "#be123c", "accent2": "#f97316"}'::jsonb),
    ('aurora', 'Aurora', 'Soft gradient header with floating totals card.', 'premium-pro', 10, '{"layout": "aurora", "accent": "#6d28d9", "accent2": "#06b6d4"}'::jsonb),
    ('noir', 'Noir', 'Dark, premium look for high-end services.', 'premium-pro', 11, '{"layout": "noir", "accent": "#0a0a0a", "accent2": "#facc15"}'::jsonb),
    ('blueprint', 'Blueprint', 'Technical grid background, engineer-friendly.', 'premium-pro', 12, '{"layout": "blueprint", "accent": "#1e40af", "accent2": "#38bdf8"}'::jsonb),
    ('terracotta', 'Terracotta', 'Warm earthy tones with rounded cards.', 'premium-pro', 13, '{"layout": "modern", "accent": "#9a3412", "accent2": "#ea580c"}'::jsonb),
    ('emerald-ledger', 'Emerald Ledger', 'Ledger layout with a rich emerald accent.', 'premium-pro', 14, '{"layout": "ledger", "accent": "#065f46", "accent2": "#10b981"}'::jsonb),
    ('royal-elegant', 'Royal Serif', 'Deep purple serif for formal clients.', 'premium-pro', 15, '{"layout": "elegant", "accent": "#4c1d95", "accent2": "#7c3aed"}'::jsonb),
    ('coral-ribbon', 'Coral Ribbon', 'Friendly coral ribbon and soft shadows.', 'premium-pro', 16, '{"layout": "ribbon", "accent": "#c2410c", "accent2": "#fb7185"}'::jsonb),
    ('steel-split', 'Steel Split', 'Cool steel sidebar with crisp typography.', 'premium-pro', 17, '{"layout": "split", "accent": "#1f2937", "accent2": "#6366f1"}'::jsonb),
    ('mint-minimal', 'Mint Minimal', 'Minimal layout with a fresh mint highlight.', 'premium-pro', 18, '{"layout": "minimal", "accent": "#115e59", "accent2": "#2dd4bf"}'::jsonb),
    ('midnight-stripe', 'Midnight Stripe', 'Deep indigo stripe with bright totals.', 'premium-pro', 19, '{"layout": "stripe", "accent": "#312e81", "accent2": "#818cf8"}'::jsonb);

-- Every invoice remembers its template (receipts follow the invoice they were generated from).
ALTER TABLE invoice ADD COLUMN template_key TEXT NOT NULL DEFAULT 'classic' REFERENCES invoice_templates(key);

-- Views: template_key is appended as the last column so CREATE OR REPLACE is allowed.
CREATE OR REPLACE VIEW invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  ba.business_name,
  ba.id as business_id,
  i.customer_name,
  i.customer_email,
  i.customer_phone,
  i.due_date,
  i.discount,
  i.tax,
  i.notes,
  i.delivery_address,
  i.po_number,
  i.status,
  i.archived,
  i.archived_at,
  i.created_at,
  i.updated_at,
  i.receipt_generated,
  COALESCE(
    json_agg(
      json_build_object(
        'id', ii.id,
        'item_name', ii.name,
        'quantity', ii.quantity,
        'unit_price', ii.unit_price,
        'currency', ii.currency,
        'unit', ii.unit,
        'total', ii.total
      )
    ) FILTER (WHERE ii.id IS NOT NULL),
    '[]'::json
  ) AS items,
  i.template_key
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
LEFT JOIN business_account ba ON i.business_id = ba.id
WHERE archived = false
GROUP BY i.id, ba.business_name, ba.id;

CREATE OR REPLACE VIEW archived_invoice_with_items AS
SELECT
  i.id AS invoice_id,
  i.user_id,
  i.invoice_number,
  ba.business_name,
  ba.id as business_id,
  i.customer_name,
  i.customer_email,
  i.customer_phone,
  i.due_date,
  i.discount,
  i.tax,
  i.notes,
  i.delivery_address,
  i.po_number,
  i.status,
  i.archived,
  i.archived_at,
  i.created_at,
  i.updated_at,
  i.receipt_generated,
  COALESCE(
    json_agg(
      json_build_object(
        'id', ii.id,
        'item_name', ii.name,
        'quantity', ii.quantity,
        'unit_price', ii.unit_price,
        'currency', ii.currency,
        'unit', ii.unit,
        'total', ii.total
      )
    ) FILTER (WHERE ii.id IS NOT NULL),
    '[]'::json
  ) AS items,
  i.template_key
FROM invoice i
LEFT JOIN invoice_item ii ON i.id = ii.invoice_id
LEFT JOIN business_account ba ON i.business_id = ba.id
WHERE archived = true
GROUP BY i.id, ba.business_name, ba.id;

CREATE OR REPLACE VIEW receipt_with_items AS
SELECT
    r.id AS receipt_id,
    r.amount_paid,
    r.payment_method,
    r.payment_date,
    r.notes AS receipt_notes,
    r.created_at AS receipt_issued_at,
    i.customer_email,
    i.customer_name,
    i.customer_phone,
    i.user_id,
    i.business_name,
    i.business_id,
    i.discount,
    i.tax,
    i.delivery_address,
    i.po_number,
    i.invoice_number,
    i.notes AS invoice_notes,
    i.items,
    (i.items->0->>'currency')::text AS currency,
    r.archived,
    r.archived_at,
    i.receipt_generated,
    i.template_key
FROM receipt r
INNER JOIN invoice_with_items i ON r.invoice_id = i.invoice_id;

-- +goose StatementEnd

-- +goose Down
SELECT 1;
