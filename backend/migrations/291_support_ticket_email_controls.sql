-- Track when ticket owners and staff last viewed a ticket so delayed email
-- reminders can be skipped while the recipient is actively reading the thread.
ALTER TABLE support_tickets
    ADD COLUMN IF NOT EXISTS user_last_read_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS staff_last_read_at TIMESTAMPTZ;

-- Support fast per-ticket cooldown and turn-based delivery history lookups.
CREATE INDEX IF NOT EXISTS support_ticket_email_outbox_finished_idx
    ON support_ticket_email_outbox (finished_at DESC, message_id)
    WHERE finished_at IS NOT NULL AND last_error = '';
