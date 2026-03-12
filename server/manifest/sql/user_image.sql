CREATE TABLE IF NOT EXISTS `user_image` (
  `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `image_no`     CHAR(36)        NOT NULL COMMENT '图片编号（UUID）',
  `user_id`      VARCHAR(36)     NOT NULL DEFAULT '' COMMENT '上传用户 UUID',
  `image_type`   VARCHAR(32)     NOT NULL DEFAULT '' COMMENT '图片类型：model/garment',
  `title`        VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '图片标题',
  `description`  VARCHAR(500)    NOT NULL DEFAULT '' COMMENT '图片描述',
  `file_name`    VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '文件名',
  `file_url`     VARCHAR(500)    NOT NULL DEFAULT '' COMMENT '文件访问地址',
  `is_public`    TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '是否公开供他人使用：0否/1是',
  `use_count`    INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '被使用次数',
  `created_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at`   DATETIME        DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_image_no` (`image_no`),
  KEY `idx_user_type` (`user_id`, `image_type`),
  KEY `idx_is_public` (`is_public`, `image_type`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户上传图片库';
