-- Per-group DeepSeek standalone Tools enablement allowlist.
-- Allows each DeepSeek group to choose which of the 5 standalone tool
-- endpoints (deepseek-tools-search/fetch/ocr/tts/asr) are exposed in
-- Model Plaza and callable via POST /v1/tools/*.
--   - NULL: legacy / unrestricted default (all 5 DeepSeek tools enabled)
--   - [] (empty JSON array): all DeepSeek tools disabled for this group
--   - ["deepseek-tools-search", ...]: only the listed tools are enabled
--
-- Metadata-only nullable column addition on groups with bounded lock_timeout.
SET LOCAL lock_timeout = '5s';

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS enabled_deepseek_tools JSONB;

COMMENT ON COLUMN groups.enabled_deepseek_tools IS 'DeepSeek 分组启用的独立工具列表（deepseek-tools-search/fetch/ocr/tts/asr）；NULL 表示默认全部启用，空数组 [] 表示全部关闭';
