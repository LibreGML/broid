-- Recreate empty shells only; historical rows are not restored.
CREATE TABLE IF NOT EXISTS `ugb_signin_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL,
  `sign_date` DATE NOT NULL,
  `streak` INT NOT NULL DEFAULT 1,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_ugb_signin_user_date` (`user_id`, `sign_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `ugb_user_task` (
  `user_id` BIGINT NOT NULL,
  `task_code` VARCHAR(64) NOT NULL,
  `completed_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`, `task_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
