CREATE TABLE IF NOT EXISTS `ugb_user_task` (
  `user_id` BIGINT NOT NULL,
  `task_code` VARCHAR(32) NOT NULL,
  `completed_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`, `task_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
