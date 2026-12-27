-- Offline rollback only for an unused installation. Keep all payment evidence.
BEGIN;
LOCK TABLE bepusdt_local_networks, bepusdt_local_invoices, bepusdt_receipts IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM bepusdt_local_invoices)
        OR EXISTS (SELECT 1 FROM bepusdt_local_networks)
        OR EXISTS (SELECT 1 FROM bepusdt_local_config_log)
        OR EXISTS (SELECT 1 FROM bepusdt_receipts) THEN
        RAISE EXCEPTION 'Keep local USDT configuration, invoices, receipts and audit history. Roll back the application only.';
    END IF;
END $$;
DROP TABLE bepusdt_local_invoices, bepusdt_local_config_log, bepusdt_local_networks, bepusdt_receipts;
COMMIT;
