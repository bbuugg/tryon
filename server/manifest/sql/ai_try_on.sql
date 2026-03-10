CREATE TABLE IF NOT EXISTS `ai_try_on_task` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `task_no` VARCHAR(32) NOT NULL COMMENT '任务编号',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT '用户 UUID',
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
  `is_public` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '是否公开分享：0否/1是',
  `finished_at` DATETIME DEFAULT NULL COMMENT '完成时间',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_task_no` (`task_no`),
  KEY `idx_provider_model` (`provider_key`, `model_key`),
  KEY `idx_user_status` (`user_id`, `status`),
  KEY `idx_is_public` (`is_public`),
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

CREATE TABLE IF NOT EXISTS `ai_workflow_task` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `task_no` VARCHAR(32) NOT NULL COMMENT '工作流任务编号',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT '用户 UUID',
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT '工作流任务状态：pending/processing/succeeded/failed',
  `try_on_task_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '关联试衣任务编号',
  `prompt` TEXT NOT NULL COMMENT '工作流主提示词',
  `provider_key` VARCHAR(64) NOT NULL DEFAULT 'openai' COMMENT '服务商标识',
  `model_key` VARCHAR(64) NOT NULL DEFAULT 'v3' COMMENT '模型标识',
  `garment_type` VARCHAR(32) NOT NULL COMMENT '服装类型',
  `fit_priority` VARCHAR(32) NOT NULL COMMENT '试衣优先策略',
  `strength` TINYINT UNSIGNED NOT NULL DEFAULT 70 COMMENT '服装保留强度，范围0-100',
  `model_image_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '模特图文件名',
  `model_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '模特图地址',
  `garment_image_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '服饰图文件名',
  `garment_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '服饰图地址',
  `workflow_snapshot_json` LONGTEXT NOT NULL COMMENT '工作流快照JSON',
  `compiled_plan_json` LONGTEXT NOT NULL COMMENT '执行计划JSON',
  `is_public` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '是否公开分享：0否/1是',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_workflow_task_no` (`task_no`),
  UNIQUE KEY `uk_workflow_try_on_task_no` (`try_on_task_no`),
  KEY `idx_workflow_user_status` (`user_id`, `status`),
  KEY `idx_workflow_is_public` (`is_public`),
  KEY `idx_workflow_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI工作流任务表';

CREATE TABLE IF NOT EXISTS `ai_provider` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `provider_key` VARCHAR(64) NOT NULL COMMENT '服务商标识，如 openai',
  `adapter_key` VARCHAR(64) NOT NULL COMMENT '适配器标识，如 openai',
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

INSERT INTO `ai_provider` (`id`, `provider_key`, `adapter_key`, `provider_name`, `description`, `status`, `sort`, `config_json`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 'openai', 'openai', 'OpenAI', '默认内置 AI 服务商', 1, 0, NULL, '2026-03-07 18:00:27', '2026-03-07 18:00:27', NULL);
INSERT INTO `ai_provider` (`id`, `provider_key`, `adapter_key`, `provider_name`, `description`, `status`, `sort`, `config_json`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 'volcengine', 'volcengine', '火山方舟', '', 1, 0, '{\n    \"baseURL\": \"https://ark.cn-beijing.volces.com/api/v3\",\n    \"apiKey\": \"bc6da6c3-42f2-454b-870d-f643c505a035\"\n}', '2026-03-07 22:26:56', '2026-03-08 10:44:07', NULL);
INSERT INTO `ai_model` (`id`, `provider_id`, `model_key`, `model_name`, `description`, `capability`, `status`, `is_default`, `sort`, `config_json`, `created_at`, `updated_at`, `deleted_at`) VALUES (1, 2, 'doubao-seedream-4-5-251128', 'Doubao-Seedream-4.5', '', 'image-edit', 1, 1, 0, '{\"outputFormat\": \"jpeg\"}', '2026-03-07 22:27:20', '2026-03-08 10:44:17', NULL);
INSERT INTO `ai_model` (`id`, `provider_id`, `model_key`, `model_name`, `description`, `capability`, `status`, `is_default`, `sort`, `config_json`, `created_at`, `updated_at`, `deleted_at`) VALUES (2, 2, 'doubao-seedream-5-0-260128', 'Doubao-Seedream-5.0-lite', '', 'image-edit', 1, 0, 0, NULL, '2026-03-08 10:06:51', '2026-03-08 10:44:17', NULL);
