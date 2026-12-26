-- Self-hosted CryptoPay (Mode 1 HD EOA / Mode 2 Shared Address / Mode 3 CREATE2 Forwarder)
-- Consolidated, idempotent schema migration. All tables are additive.
SET LOCAL lock_timeout = '5s';

-- 1. HD / CREATE2 forwarder address pool (lazily assigned to users)
CREATE TABLE IF NOT EXISTS crypto_address_pool (
    id                       BIGSERIAL PRIMARY KEY,
    chain_family             TEXT NOT NULL,
    derivation_index         INT  NOT NULL,
    address                  TEXT NOT NULL,
    status                   TEXT NOT NULL DEFAULT 'free',
    assigned_user_id         BIGINT,
    assigned_at              TIMESTAMPTZ,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    address_kind             TEXT NOT NULL DEFAULT 'hd_eoa',
    forwarder_salt           TEXT,
    forwarder_hub            TEXT,
    forwarder_init_code_hash TEXT,
    CONSTRAINT crypto_address_pool_family_check CHECK (chain_family IN ('evm', 'solana')),
    CONSTRAINT crypto_address_pool_status_check CHECK (status IN ('free', 'assigned', 'retired')),
    CONSTRAINT crypto_address_pool_address_kind_check CHECK (address_kind IN ('hd_eoa', 'create2_forwarder')),
    CONSTRAINT crypto_address_pool_forwarder_fields_check CHECK (
        (address_kind = 'hd_eoa' AND forwarder_salt IS NULL AND forwarder_hub IS NULL AND forwarder_init_code_hash IS NULL)
        OR (address_kind = 'create2_forwarder' AND chain_family = 'evm' AND forwarder_salt IS NOT NULL AND forwarder_hub IS NOT NULL AND forwarder_init_code_hash IS NOT NULL)
    )
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_crypto_pool_family_index
    ON crypto_address_pool (chain_family, derivation_index);
CREATE INDEX IF NOT EXISTS idx_crypto_pool_status
    ON crypto_address_pool (chain_family, status);
CREATE INDEX IF NOT EXISTS idx_crypto_pool_user
    ON crypto_address_pool (assigned_user_id);

-- 2. Per-user deposit addresses (supports active / legacy / disabled rotation & Mode 3 upgrade)
CREATE TABLE IF NOT EXISTS deposit_addresses (
    id               BIGSERIAL PRIMARY KEY,
    user_id          BIGINT NOT NULL,
    chain            TEXT NOT NULL,
    address          TEXT NOT NULL,
    derivation_index INT  NOT NULL,
    status           TEXT NOT NULL DEFAULT 'active',
    last_seen_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT deposit_addresses_status_check CHECK (status IN ('active', 'legacy', 'disabled'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_deposit_addr_chain_address
    ON deposit_addresses (chain, address);
CREATE UNIQUE INDEX IF NOT EXISTS uq_deposit_addr_user_chain_active
    ON deposit_addresses (user_id, chain)
    WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_deposit_addr_user
    ON deposit_addresses (user_id);

-- 3. On-chain deposits observed by the scanners (with instant-credit provisional tracking & native coin pricing)
CREATE TABLE IF NOT EXISTS deposit_transactions (
    id                  BIGSERIAL PRIMARY KEY,
    chain               TEXT NOT NULL,
    tx_hash             TEXT NOT NULL,
    log_index           INT  NOT NULL DEFAULT 0,
    from_address        TEXT NOT NULL,
    to_address          TEXT NOT NULL,
    token               TEXT NOT NULL,
    amount              NUMERIC(38,18) NOT NULL,
    block_number        BIGINT NOT NULL,
    block_hash          TEXT NOT NULL DEFAULT '',
    confirmations       INT  NOT NULL DEFAULT 0,
    status              TEXT NOT NULL DEFAULT 'pending',
    order_id            BIGINT,
    reason              TEXT NOT NULL DEFAULT '',
    last_attempt_at     TIMESTAMPTZ,
    native_price_usd    NUMERIC(38,18),
    native_price_at     TIMESTAMPTZ,
    native_price_source TEXT NOT NULL DEFAULT '',
    provisional         BOOLEAN NOT NULL DEFAULT FALSE,
    credited_at         TIMESTAMPTZ,
    revoked_at          TIMESTAMPTZ,
    revoke_reason       TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT deposit_transactions_status_check
        CHECK (status IN ('pending', 'credited', 'ignored', 'reverted', 'dead_letter'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_deposit_tx_chain_hash_log
    ON deposit_transactions (chain, tx_hash, log_index);
CREATE INDEX IF NOT EXISTS idx_deposit_tx_to
    ON deposit_transactions (to_address, chain);
CREATE INDEX IF NOT EXISTS idx_deposit_tx_status
    ON deposit_transactions (status, chain);
CREATE INDEX IF NOT EXISTS idx_deposit_pending_retry
    ON deposit_transactions (status, last_attempt_at);
CREATE INDEX IF NOT EXISTS idx_deposit_transactions_provisional
    ON deposit_transactions (chain, last_attempt_at)
    WHERE provisional;

-- 4. Durable sweep jobs (supports Mode 1 EOA gas top-up + sweep and Mode 3 CREATE2 forwarder operator sweeps)
CREATE TABLE IF NOT EXISTS sweep_records (
    id                     BIGSERIAL PRIMARY KEY,
    chain                  TEXT NOT NULL,
    from_address           TEXT NOT NULL,
    to_address             TEXT NOT NULL,
    token                  TEXT NOT NULL,
    amount                 NUMERIC(38,18) NOT NULL,
    gas_tx_hash            TEXT NOT NULL DEFAULT '',
    sweep_tx_hash          TEXT NOT NULL DEFAULT '',
    status                 TEXT NOT NULL DEFAULT 'planned',
    error                  TEXT NOT NULL DEFAULT '',
    job_version            INTEGER NOT NULL DEFAULT 0,
    revision               BIGINT NOT NULL DEFAULT 0,
    raw_amount             TEXT NOT NULL DEFAULT '',
    token_decimals         INTEGER NOT NULL DEFAULT 0,
    derivation_index       BIGINT NOT NULL DEFAULT 0,
    confirmations_required NUMERIC(20,0) NOT NULL DEFAULT 0,
    gas_payer              TEXT NOT NULL DEFAULT '',
    gas_amount             TEXT NOT NULL DEFAULT '',
    gas_nonce              TEXT NOT NULL DEFAULT '',
    gas_raw_tx             TEXT NOT NULL DEFAULT '',
    gas_confirmed          BOOLEAN NOT NULL DEFAULT FALSE,
    sweep_nonce            TEXT NOT NULL DEFAULT '',
    sweep_raw_tx           TEXT NOT NULL DEFAULT '',
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT sweep_records_status_check
        CHECK (status IN ('planned','gas_sent','gas_pending','gas_confirmed','sweep_pending','swept','failed','manual_review')),
    CONSTRAINT sweep_job_amount_check
        CHECK (job_version = 0 OR (raw_amount ~ '^[1-9][0-9]*$'
          AND token_decimals BETWEEN 0 AND 18 AND derivation_index BETWEEN 0 AND 4294967295
          AND confirmations_required > 0)),
    CONSTRAINT sweep_job_payload_check
        CHECK (job_version = 0 OR (
          ((gas_raw_tx = '' AND gas_nonce = '' AND gas_tx_hash = '' AND gas_amount = ''
            AND NOT gas_confirmed AND (gas_payer = '' OR sweep_raw_tx <> ''))
           OR (gas_raw_tx <> '' AND gas_tx_hash <> '' AND gas_nonce ~ '^[0-9]+$'
               AND gas_payer <> '' AND gas_amount ~ '^[1-9][0-9]*$'))
          AND ((sweep_raw_tx = '' AND sweep_nonce = '' AND sweep_tx_hash = '')
           OR (sweep_raw_tx <> '' AND sweep_tx_hash <> '' AND sweep_nonce ~ '^[0-9]+$'))
          AND (status IN ('manual_review', 'failed')
           OR (status = 'planned' AND gas_raw_tx = '' AND sweep_raw_tx = '')
           OR (status = 'gas_pending' AND gas_raw_tx <> '' AND NOT gas_confirmed AND sweep_raw_tx = '')
           OR (status = 'gas_confirmed' AND gas_confirmed AND gas_raw_tx <> '' AND sweep_raw_tx = '')
           OR (status IN ('sweep_pending', 'swept') AND sweep_raw_tx <> ''))))
);
CREATE INDEX IF NOT EXISTS idx_sweep_status
    ON sweep_records (status, chain);
CREATE INDEX IF NOT EXISTS idx_sweep_from
    ON sweep_records (from_address, chain);
CREATE UNIQUE INDEX IF NOT EXISTS uq_sweep_active_job
    ON sweep_records (chain, lower(from_address), lower(token))
    WHERE job_version = 1 AND status NOT IN ('swept', 'failed');

-- 5. Per-chain scan cursors
CREATE TABLE IF NOT EXISTS crypto_scan_cursors (
    chain          TEXT PRIMARY KEY,
    last_block     BIGINT NOT NULL DEFAULT 0,
    last_signature TEXT NOT NULL DEFAULT '',
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. Signer audit trail (with operator attribution)
CREATE TABLE IF NOT EXISTS crypto_signer_audit (
    id               BIGSERIAL PRIMARY KEY,
    occurred_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    op               TEXT NOT NULL,
    kind             TEXT NOT NULL DEFAULT '',
    derivation_index INTEGER NOT NULL DEFAULT 0,
    chain_id         BIGINT NOT NULL DEFAULT 0,
    to_address       TEXT NOT NULL DEFAULT '',
    token            TEXT NOT NULL DEFAULT '',
    amount           TEXT NOT NULL DEFAULT '',
    result           TEXT NOT NULL,
    reason           TEXT NOT NULL DEFAULT '',
    actor_user_id    BIGINT,
    actor_email      TEXT,
    client_ip        TEXT,
    user_agent       TEXT,
    request_id       TEXT,
    auth_method      TEXT
);
CREATE INDEX IF NOT EXISTS idx_signer_audit_time ON crypto_signer_audit (occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_signer_audit_result ON crypto_signer_audit (result, occurred_at DESC);

-- 7. Mode 2 shared-address unique-amount deposit orders
CREATE TABLE IF NOT EXISTS crypto_shared_orders (
    id                     BIGSERIAL PRIMARY KEY,
    order_no               TEXT NOT NULL,
    user_id                BIGINT NOT NULL,
    subsite_id             BIGINT,
    chain                  TEXT NOT NULL,
    token_symbol           TEXT NOT NULL,
    token_contract         TEXT NOT NULL,
    token_decimals         INT NOT NULL,
    receive_address        TEXT NOT NULL,
    base_amount            NUMERIC(38,18) NOT NULL,
    payable_amount         NUMERIC(38,18) NOT NULL,
    payable_raw_units      NUMERIC(78,0) NOT NULL,
    credit_rate            NUMERIC(20,8) NOT NULL,
    credit_base_rate       NUMERIC(20,8) NOT NULL,
    credit_bonus_percent   NUMERIC(10,4) NOT NULL DEFAULT 0,
    credit_rate_source     TEXT NOT NULL DEFAULT 'custom',
    credit_rate_at         TIMESTAMPTZ NOT NULL,
    expected_credit        NUMERIC(20,6) NOT NULL,
    status                 TEXT NOT NULL DEFAULT 'pending',
    tx_hash                TEXT NOT NULL DEFAULT '',
    log_index              INT NOT NULL DEFAULT -1,
    from_address           TEXT NOT NULL DEFAULT '',
    block_number           BIGINT NOT NULL DEFAULT 0,
    block_hash             TEXT NOT NULL DEFAULT '',
    block_timestamp        TIMESTAMPTZ,
    confirmations          INT NOT NULL DEFAULT 0,
    required_confirmations INT NOT NULL DEFAULT 0,
    payment_order_id       BIGINT,
    deposit_tx_id          BIGINT,
    manual_confirmed_by    BIGINT,
    manual_confirm_note    TEXT NOT NULL DEFAULT '',
    expires_at             TIMESTAMPTZ NOT NULL,
    cooldown_until         TIMESTAMPTZ NOT NULL,
    cancelled_at           TIMESTAMPTZ,
    paid_at                TIMESTAMPTZ,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT crypto_shared_orders_status_check
        CHECK (status IN ('pending', 'confirming', 'paid', 'expired', 'cancelled'))
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_crypto_shared_orders_order_no
    ON crypto_shared_orders (order_no);
CREATE UNIQUE INDEX IF NOT EXISTS uq_crypto_shared_orders_active_slot
    ON crypto_shared_orders (chain, lower(receive_address), lower(token_contract), payable_raw_units)
    WHERE status IN ('pending', 'confirming');
CREATE UNIQUE INDEX IF NOT EXISTS uq_crypto_shared_orders_tx_log
    ON crypto_shared_orders (chain, lower(tx_hash), log_index)
    WHERE tx_hash <> '' AND log_index >= 0;
CREATE INDEX IF NOT EXISTS idx_crypto_shared_orders_user_created
    ON crypto_shared_orders (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_crypto_shared_orders_user_active
    ON crypto_shared_orders (user_id, created_at DESC)
    WHERE status IN ('pending', 'confirming');
CREATE INDEX IF NOT EXISTS idx_crypto_shared_orders_status_expires
    ON crypto_shared_orders (status, expires_at)
    WHERE status IN ('pending', 'confirming');
CREATE INDEX IF NOT EXISTS idx_crypto_shared_orders_slot_cooldown
    ON crypto_shared_orders (chain, lower(receive_address), lower(token_contract), cooldown_until DESC)
    INCLUDE (payable_raw_units);
CREATE INDEX IF NOT EXISTS idx_crypto_shared_orders_chain_expires
    ON crypto_shared_orders (chain, expires_at DESC)
    INCLUDE (receive_address, token_contract, cooldown_until);

-- 8. Synthetic ledger pointer on redeem_codes for provisional deposit claw-back reconciliation
ALTER TABLE redeem_codes ADD COLUMN IF NOT EXISTS source_ref VARCHAR(160);
CREATE UNIQUE INDEX IF NOT EXISTS uq_redeem_codes_crypto_revoke_source
    ON redeem_codes (source_ref)
    WHERE type = 'crypto_revoke' AND source_ref IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_redeem_codes_crypto_revoke_user
    ON redeem_codes (used_by, used_at DESC)
    WHERE type = 'crypto_revoke';
