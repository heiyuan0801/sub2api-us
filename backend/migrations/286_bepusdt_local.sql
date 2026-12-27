-- Watch-only USDT checkout. No signing or custody material. One mainnet per row.
CREATE TABLE IF NOT EXISTS bepusdt_receipts (
    order_id bigint PRIMARY KEY REFERENCES payment_orders(id) ON DELETE CASCADE,
    tx_id text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS bepusdt_local_networks (
    chain text PRIMARY KEY,
    enabled boolean NOT NULL DEFAULT false,
    address text NOT NULL,
    node_secret text NOT NULL,
    revision bigint NOT NULL DEFAULT 1,
    updated_by bigint NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    last_height bigint NOT NULL DEFAULT 0,
    checked_at timestamptz,
    healthy boolean NOT NULL DEFAULT false
);
CREATE TABLE IF NOT EXISTS bepusdt_local_config_log (
    id bigserial PRIMARY KEY,
    chain text NOT NULL,
    revision bigint NOT NULL,
    enabled boolean NOT NULL,
    address text NOT NULL,
    node_changed boolean NOT NULL,
    operator_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (chain,revision)
);
-- One existing payment order owns one unique transfer amount during its lifetime.
-- Cursor and receipt survive restarts, expiry, and a switch to another worker.
CREATE TABLE IF NOT EXISTS bepusdt_local_invoices (
    order_id bigint PRIMARY KEY REFERENCES payment_orders(id) ON DELETE RESTRICT,
    chain text NOT NULL REFERENCES bepusdt_local_networks(chain),
    address text NOT NULL,
    micros bigint NOT NULL CHECK (micros > 0),
    next_block bigint NOT NULL CHECK (next_block > 0),
    hold_until timestamptz NOT NULL,
    watching boolean NOT NULL DEFAULT true,
    block_number bigint,
    block_time timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_bepusdt_local_active ON bepusdt_local_invoices(chain,address,micros) WHERE watching;
CREATE INDEX IF NOT EXISTS idx_bepusdt_local_cooldown ON bepusdt_local_invoices(chain,address,micros,hold_until);
CREATE INDEX IF NOT EXISTS idx_bepusdt_local_scan ON bepusdt_local_invoices(chain,next_block) WHERE watching;
