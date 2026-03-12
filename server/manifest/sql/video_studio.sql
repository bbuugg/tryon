-- Video Studio Database Schema

-- 视频角色表
CREATE TABLE IF NOT EXISTS `video_character` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `character_no` VARCHAR(32) NOT NULL COMMENT '角色编号',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT '用户 UUID',
  `project_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '所属项目编号',
  `name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '角色名称',
  `description` TEXT COMMENT '角色详细描述',
  `cover_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '封面图地址',
  `prompt` TEXT COMMENT '角色提示词',
  `tags` VARCHAR(255) DEFAULT '' COMMENT '标签，逗号分隔',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_character_no` (`character_no`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频角色表';

-- 视频场景表
CREATE TABLE IF NOT EXISTS `video_scene` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `scene_no` VARCHAR(32) NOT NULL COMMENT '场景编号',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT '用户 UUID',
  `project_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '所属项目编号',
  `name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '场景名称',
  `description` TEXT COMMENT '场景详细描述',
  `cover_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '封面图地址',
  `prompt` TEXT COMMENT '场景提示词',
  `tags` VARCHAR(255) DEFAULT '' COMMENT '标签，逗号分隔',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_scene_no` (`scene_no`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频场景表';

-- 视频项目表
CREATE TABLE IF NOT EXISTS `video_project` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `project_no` VARCHAR(32) NOT NULL COMMENT '项目编号',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT '用户 UUID',
  `name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '项目名称',
  `description` VARCHAR(1000) NOT NULL DEFAULT '' COMMENT '项目描述',
  `aspect_ratio` VARCHAR(16) NOT NULL DEFAULT '16:9' COMMENT '画幅比例: 16:9, 9:16, 1:1',
  `status` VARCHAR(16) NOT NULL DEFAULT 'draft' COMMENT '状态：draft/rendering/completed/failed',
  `total_duration_ms` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '总时长(毫秒)',
  `cover_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '项目封面',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_project_no` (`project_no`),
  KEY `idx_user_status` (`user_id`, `status`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频项目表';

-- 视频镜头(断点)表
CREATE TABLE IF NOT EXISTS `video_shot` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `shot_no` VARCHAR(32) NOT NULL COMMENT '镜头编号',
  `project_no` VARCHAR(32) NOT NULL COMMENT '所属项目编号',
  `name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '镜头名称',
  `frame_ms` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '镜头起始时间(毫秒)',
  `duration_ms` INT UNSIGNED NOT NULL DEFAULT 4000 COMMENT '镜头持续时长(毫秒)',
  `character_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '关联角色编号',
  `scene_no` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '关联场景编号',
  `lens` VARCHAR(32) NOT NULL DEFAULT 'medium' COMMENT '镜头类型: wide, medium, close_up',
  `camera_movement` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '机位运动描述',
  `prompt` TEXT COMMENT '镜头画面提示词',
  `narration` TEXT COMMENT '旁白/文案',
  `snapshot_status` VARCHAR(16) NOT NULL DEFAULT 'idle' COMMENT '快照状态: idle/pending/succeeded/failed',
  `snapshot_image_url` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '生成的快照图片地址',
  `sort_order` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序值',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_shot_no` (`shot_no`),
  KEY `idx_project_no` (`project_no`),
  KEY `idx_project_sort` (`project_no`, `sort_order`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频镜头表';
