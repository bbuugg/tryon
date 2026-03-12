-- 给 user_image 表添加积分价格字段
ALTER TABLE `user_image` ADD COLUMN `points_cost` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '使用所需积分，0=免费' AFTER `use_count`;

-- 给 ai_try_on_task 表添加模特图来源字段
ALTER TABLE `ai_try_on_task` ADD COLUMN `model_image_no` VARCHAR(36) NOT NULL DEFAULT '' COMMENT '使用的他人模特图编号，空=自己上传' AFTER `model_image_url`;
