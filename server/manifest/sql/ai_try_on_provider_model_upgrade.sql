ALTER TABLE `ai_try_on_task`
  ADD COLUMN `provider_key` VARCHAR(64) NOT NULL DEFAULT 'openai' COMMENT '服务商标识' AFTER `prompt`,
  ADD COLUMN `model_key` VARCHAR(64) NOT NULL DEFAULT 'v3' COMMENT '模型标识' AFTER `provider_key`,
  ADD KEY `idx_provider_model` (`provider_key`, `model_key`);