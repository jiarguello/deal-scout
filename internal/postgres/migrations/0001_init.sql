CREATE TABLE products (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    marketplace text NOT NULL,
    external_id text NOT NULL,
    title       text NOT NULL,
    url         text NOT NULL,
    first_seen  timestamptz NOT NULL,
    last_seen   timestamptz NOT NULL,
    UNIQUE (marketplace, external_id)
);

-- One row per capture. Prices are never updated, only added.
CREATE TABLE price_points (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id      bigint NOT NULL REFERENCES products (id),
    price_cents     bigint NOT NULL CHECK (price_cents > 0),
    original_cents  bigint CHECK (original_cents > 0),
    shipping_cents  bigint CHECK (shipping_cents >= 0),
    effective_cents bigint NOT NULL CHECK (effective_cents = price_cents + coalesce(shipping_cents, 0)),
    captured_at     timestamptz NOT NULL
);
CREATE INDEX price_points_history ON price_points (product_id, captured_at);

CREATE TABLE deals (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id     bigint NOT NULL REFERENCES products (id),
    price_point_id bigint NOT NULL REFERENCES price_points (id),
    verdict        text NOT NULL,
    reason         text NOT NULL, -- for the person who approves
    highlight      text NOT NULL, -- for the channel; empty without history
    status         text NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending', 'approved', 'rejected', 'published', 'expired')),
    affiliate_url  text,
    created_at     timestamptz NOT NULL,
    expires_at     timestamptz NOT NULL,
    decided_at     timestamptz,
    published_at   timestamptz,
    -- The database itself refuses an approved deal without a link or a date.
    CHECK (status NOT IN ('approved', 'published') OR (affiliate_url IS NOT NULL AND decided_at IS NOT NULL)),
    CHECK (status <> 'published' OR published_at IS NOT NULL)
);
CREATE UNIQUE INDEX deals_one_pending ON deals (product_id) WHERE status = 'pending';
CREATE INDEX deals_recent ON deals (product_id, created_at);
