ALTER TABLE ai_provider ADD COLUMN adapter_key VARCHAR(64) NULL COMMENT '适配器标识' AFTER provider_key;
UPDATE ai_provider SET adapter_key = CASE
  WHEN provider_key IN ('openai','volcengine','gemini') THEN provider_key
  WHEN provider_key = 'aliyun-bailian' THEN 'openai'
  ELSE provider_key
END
WHERE deleted_at IS NULL;
ALTER TABLE ai_provider MODIFY COLUMN adapter_key VARCHAR(64) NOT NULL COMMENT '适配器标识';