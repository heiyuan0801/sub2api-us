-- Per-group DeepSeek standalone Tools configuration & pricing controls:
--   1. search_provider_base_url / search_provider_api_key: optional dedicated
--      search/fetch provider credentials independent of the model account.
--   2. ocr_price_per_1k_pages: per-1,000-page OCR unit price override
--      (NULL uses built-in official default 1.5 / 1k pages; 0 = explicit free).
--   3. fetch_price_per_1k: dedicated per-1,000-call price for /v1/tools/fetch
--      (NULL inherits search_price_per_1k then official default 5.0 / 1k calls;
--      0 = explicit free).
--   4. tool_rate_independent / tool_rate_multiplier: align tool endpoints with
--      image/video billing so tool calls follow group/user rate_multiplier
--      (excluding peak) by default, with optional independent override.
--
-- Single hot table (groups) with bounded lock_timeout to prevent blocking or
-- deadlocking live queries during blue-green rollout.
SET LOCAL lock_timeout = '5s';

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS search_provider_base_url TEXT,
    ADD COLUMN IF NOT EXISTS search_provider_api_key TEXT,
    ADD COLUMN IF NOT EXISTS ocr_price_per_1k_pages DECIMAL(20,8),
    ADD COLUMN IF NOT EXISTS fetch_price_per_1k DECIMAL(20,8),
    ADD COLUMN IF NOT EXISTS tool_rate_independent BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS tool_rate_multiplier DECIMAL(10,4) NOT NULL DEFAULT 1.0;

-- Preserve effective customer prices for existing DeepSeek groups that already
-- configured custom tool prices under previous fixed-1x behavior. Groups with
-- all tool prices NULL stay tool_rate_independent=false so they immediately
-- inherit group/user rate_multiplier without overcharging.
UPDATE groups
   SET tool_rate_independent = true,
       tool_rate_multiplier = 1.0
 WHERE platform = 'deepseek'
   AND deleted_at IS NULL
   AND tool_rate_independent = false
   AND (
       search_price_per_1k IS NOT NULL
       OR fetch_price_per_1k IS NOT NULL
       OR ocr_price_per_1k_pages IS NOT NULL
       OR audio_tts_price_per_million_chars IS NOT NULL
       OR audio_stt_price_per_hour IS NOT NULL
   );

COMMENT ON COLUMN groups.search_provider_base_url IS '独立搜索服务 Base URL（DeepSeek /v1/tools/search 与 /v1/tools/fetch）；NULL 回落到账号自带地址';
COMMENT ON COLUMN groups.search_provider_api_key IS '独立搜索服务 API Key（只写不读，管理端响应与审计日志永不回显）';
COMMENT ON COLUMN groups.ocr_price_per_1k_pages IS '文档 OCR 工具价格 per 1,000 pages（DeepSeek /v1/tools/ocr）；NULL 回落默认价 1.5，0 免费';
COMMENT ON COLUMN groups.fetch_price_per_1k IS '网页抓取工具价格 per 1,000 calls（DeepSeek /v1/tools/fetch）；NULL 回落 search_price_per_1k 再回落默认价，0 免费';
COMMENT ON COLUMN groups.tool_rate_independent IS '工具端点是否使用独立倍率；false 表示共享分组/用户有效倍率（不含高峰倍率）';
COMMENT ON COLUMN groups.tool_rate_multiplier IS '工具端点独立倍率，仅 tool_rate_independent=true 时生效';
