-- Marketing email opt-outs for direct Resend Batch campaigns (independent of Resend Contacts quota).
CREATE TABLE IF NOT EXISTS email_marketing_unsubscribes (
    email TEXT PRIMARY KEY,
    reason TEXT NOT NULL DEFAULT '',
    unsubscribed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_email_marketing_unsubscribes_at
    ON email_marketing_unsubscribes(unsubscribed_at DESC);
