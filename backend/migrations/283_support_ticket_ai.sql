-- Migration 283: Support ticket AI assistant replies and triage metadata.
-- Allows 'assistant' role in support_ticket_messages and stores structured
-- AI triage/diagnostic metadata on support_tickets (admin-visible).

ALTER TABLE support_ticket_messages
    DROP CONSTRAINT IF EXISTS support_ticket_messages_role_check;

ALTER TABLE support_ticket_messages
    ADD CONSTRAINT support_ticket_messages_role_check
    CHECK (role IN ('user', 'staff', 'assistant'));

ALTER TABLE support_tickets
    ADD COLUMN IF NOT EXISTS ai_triage JSONB;
