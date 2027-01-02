-- Add optional display metadata overrides for video models on channel pricing entries.
-- Empty/NULL means the Model Plaza automatically inherits built-in specs for known video models.
ALTER TABLE channel_model_pricing
    ADD COLUMN IF NOT EXISTS video_metadata JSONB DEFAULT NULL;

COMMENT ON COLUMN channel_model_pricing.video_metadata IS
    'Optional display metadata overrides for video models (duration range, resolutions, multimodal reference limits, first/last frame, edit/extend)';
