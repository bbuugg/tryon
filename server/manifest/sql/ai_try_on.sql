CREATE TABLE IF NOT EXISTS `ai_try_on_task` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `task_no` VARCHAR(32) NOT NULL COMMENT '任务编号',
  `user_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户ID',
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT '任务状态：pending/processing/succeeded/failed',
  `prompt` TEXT NOT NULL COMMENT '试衣提示词',
  `provider_key` VARCHAR(64) NOT NULL DEFAULT 'openai' COMMENT '服务商标识',
  `model_key` VARCHAR(64) NOT NULL DEFAULT 'v3' COMMENT '模型标识',
  `garment_type` VARCHAR(32) NOT NULL COMMENT '服装类型',
  `fit_priority` VARCHAR(32) NOT NULL COMMENT '试衣优先策略',
  `strength` TINYINT UNSIGNED NOT NULL DEFAULT 70 COMMENT '服装保留强度，范围0-100',
  `model_image_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '模特图文件名',
  `model_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '模特图地址',
  `garment_image_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '服饰图文件名',
  `garment_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '服饰图地址',
  `result_image_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '结果图文件名',
  `result_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '结果图地址',
  `result_summary` VARCHAR(1000) NOT NULL DEFAULT '' COMMENT '结果摘要',
  `fail_reason` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '失败原因',
  `finished_at` DATETIME DEFAULT NULL COMMENT '完成时间',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_no` (`task_no`),
  KEY `idx_provider_model` (`provider_key`, `model_key`),
  KEY `idx_user_status` (`user_id`, `status`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI试衣任务表';

CREATE TABLE IF NOT EXISTS `ai_try_on_asset` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `task_id` BIGINT UNSIGNED NOT NULL COMMENT '任务ID',
  `asset_type` VARCHAR(16) NOT NULL COMMENT '素材类型：model/garment/result',
  `file_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '文件名',
  `file_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '文件地址',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序值',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_task_id` (`task_id`),
  KEY `idx_task_asset_type` (`task_id`, `asset_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI试衣素材表';

CREATE TABLE IF NOT EXISTS `ai_provider` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `provider_key` VARCHAR(64) NOT NULL COMMENT '服务商标识，如 openai',
  `provider_name` VARCHAR(128) NOT NULL COMMENT '服务商名称',
  `description` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '服务商描述',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：0禁用/1启用',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序值，越小越靠前',
  `config_json` TEXT DEFAULT NULL COMMENT '扩展配置JSON',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_provider_key` (`provider_key`),
  KEY `idx_status_sort` (`status`, `sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI服务商表';

CREATE TABLE IF NOT EXISTS `ai_model` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `provider_id` BIGINT UNSIGNED NOT NULL COMMENT '服务商ID',
  `model_key` VARCHAR(64) NOT NULL COMMENT '模型标识，如 v3',
  `model_name` VARCHAR(128) NOT NULL COMMENT '模型名称',
  `description` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '模型描述',
  `capability` VARCHAR(64) NOT NULL DEFAULT 'image-edit' COMMENT '能力类型，如 image-edit/image-generate',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：0禁用/1启用',
  `is_default` TINYINT NOT NULL DEFAULT 0 COMMENT '是否默认模型：0否/1是',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序值，越小越靠前',
  `config_json` TEXT DEFAULT NULL COMMENT '扩展配置JSON',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_provider_model` (`provider_id`, `model_key`),
  KEY `idx_provider_status_sort` (`provider_id`, `status`, `sort`),
  KEY `idx_capability` (`capability`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI模型表';

INSERT INTO `ai_provider` (
  `provider_key`,
  `provider_name`,
  `description`,
  `status`,
  `sort`,
  `config_json`
) VALUES (
  'openai',
  'OpenAI',
  '默认内置 AI 服务商',
  1,
  0,
  NULL
) ON DUPLICATE KEY UPDATE
  `provider_name` = VALUES(`provider_name`),
  `description` = VALUES(`description`),
  `status` = VALUES(`status`),
  `sort` = VALUES(`sort`),
  `config_json` = VALUES(`config_json`),
  `deleted_at` = NULL;

INSERT INTO `ai_provider` (
  `provider_key`,
  `provider_name`,
  `description`,
  `status`,
  `sort`,
  `config_json`
) VALUES (
  'volcengine',
  'Volcengine',
  '默认内置火山引擎服务商',
  1,
  10,
  NULL
) ON DUPLICATE KEY UPDATE
  `provider_name` = VALUES(`provider_name`),
  `description` = VALUES(`description`),
  `status` = VALUES(`status`),
  `sort` = VALUES(`sort`),
  `config_json` = VALUES(`config_json`),
  `deleted_at` = NULL;

INSERT INTO `ai_model` (
  `provider_id`,
  `model_key`,
  `model_name`,
  `description`,
  `capability`,
  `status`,
  `is_default`,
  `sort`,
  `config_json`
)
SELECT
  p.`id`,
  'v3',
  'V3',
  '默认内置模型接入点',
  'image-edit',
  1,
  1,
  0,
  NULL
FROM `ai_provider` p
WHERE p.`provider_key` = 'openai'
ON DUPLICATE KEY UPDATE
  `model_name` = VALUES(`model_name`),
  `description` = VALUES(`description`),
  `capability` = VALUES(`capability`),
  `status` = VALUES(`status`),
  `is_default` = VALUES(`is_default`),
  `sort` = VALUES(`sort`),
  `config_json` = VALUES(`config_json`),
  `deleted_at` = NULL;

INSERT INTO `ai_model` (
  `provider_id`,
  `model_key`,
  `model_name`,
  `description`,
  `capability`,
  `status`,
  `is_default`,
  `sort`,
  `config_json`
)
SELECT
  p.`id`,
  'seedream-4-5',
  'Doubao Seedream 4.5',
  '火山引擎默认图像编辑模型',
  'image-edit',
  1,
  1,
  0,
  '{"model":"doubao-seedream-4-5-251128","size":"2K","outputFormat":"png","responseFormat":"b64_json","watermark":false}'
FROM `ai_provider` p
WHERE p.`provider_key` = 'volcengine'
ON DUPLICATE KEY UPDATE
  `model_name` = VALUES(`model_name`),
  `description` = VALUES(`description`),
  `capability` = VALUES(`capability`),
  `status` = VALUES(`status`),
  `is_default` = VALUES(`is_default`),
  `sort` = VALUES(`sort`),
  `config_json` = VALUES(`config_json`),
  `deleted_at` = NULL;