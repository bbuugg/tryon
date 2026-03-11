CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `uuid` varchar(36) NOT NULL COMMENT '用户 UUID（来自 Passport）',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '用户姓名',
  `email` varchar(128) NOT NULL DEFAULT '' COMMENT '邮箱',
  `avatar` varchar(500) NOT NULL DEFAULT '' COMMENT '头像地址',
  `invite_code` varchar(64) DEFAULT NULL COMMENT '用户邀请码',
  `invited_by` varchar(36) DEFAULT NULL COMMENT '邀请人用户 UUID',
  `is_disabled` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否禁用：0否/1是',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `uuid` (`uuid`) USING BTREE,
  UNIQUE KEY `uk_invite_code` (`invite_code`) USING BTREE,
  KEY `idx_email` (`email`),
  KEY `idx_invited_by` (`invited_by`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

CREATE TABLE IF NOT EXISTS `wallet_accounts` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT     COMMENT '主键ID',
  `user_id`    VARCHAR(36)     NOT NULL                    COMMENT '用户 UUID',
  `balance`    BIGINT          NOT NULL DEFAULT 0          COMMENT '当前余额（积分）',
  `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户钱包账户表';

CREATE TABLE IF NOT EXISTS `wallet_ledger` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `order_no`       VARCHAR(64)     NOT NULL                COMMENT '流水单号',
  `user_id`        VARCHAR(36)     NOT NULL                COMMENT '用户 UUID',
  `change_type`    VARCHAR(32)     NOT NULL                COMMENT '变动类型：register_bonus/invite_reward/task_deduct/task_refund',
  `direction`      VARCHAR(8)      NOT NULL                COMMENT '方向：credit 收入 / debit 支出',
  `amount`         BIGINT          NOT NULL DEFAULT 0      COMMENT '变动金额（绝对值）',
  `balance_before` BIGINT          NOT NULL DEFAULT 0      COMMENT '变动前余额',
  `balance_after`  BIGINT          NOT NULL DEFAULT 0      COMMENT '变动后余额',
  `biz_type`       VARCHAR(32)     NOT NULL DEFAULT ''     COMMENT '业务类型：register_bonus/invite_reward/try_on_task/admin_adjust',
  `biz_id`         VARCHAR(64)     NOT NULL DEFAULT ''     COMMENT '业务 ID',
  `created_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_order_no` (`order_no`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_user_change_type` (`user_id`, `change_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='钱包流水账本表';

