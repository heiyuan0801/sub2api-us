-- Track each user's remaining unspent trial credit separately from users.balance so
-- admins can restrict free trial credits to designated groups without blocking paid balance.
CREATE TABLE IF NOT EXISTS user_trial_credit_balances (
    user_id            BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    remaining_balance  DECIMAL(20, 8) NOT NULL DEFAULT 0.00000000,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Backfill existing trial credit recipients conservatively:
-- remaining trial credit cannot exceed either total granted trial credits or current positive balance.
INSERT INTO user_trial_credit_balances (user_id, remaining_balance, updated_at)
SELECT u.id,
       GREATEST(0, LEAST(COALESCE(SUM(g.amount), 0), GREATEST(u.balance, 0))),
       NOW()
FROM trial_credit_grants g
JOIN users u ON u.id = g.user_id
GROUP BY u.id, u.balance
HAVING GREATEST(0, LEAST(COALESCE(SUM(g.amount), 0), GREATEST(u.balance, 0))) > 0
ON CONFLICT (user_id) DO NOTHING;
