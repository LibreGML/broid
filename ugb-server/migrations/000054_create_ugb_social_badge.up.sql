CREATE TABLE IF NOT EXISTS `ugb_profile_visit` (
  `host_id` BIGINT NOT NULL COMMENT '被访问用户',
  `visitor_id` BIGINT NOT NULL COMMENT '访客',
  `visit_count` INT NOT NULL DEFAULT 1,
  `last_visited_at` DATETIME(3) NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`host_id`, `visitor_id`),
  KEY `ugb_profile_visit_host_time_idx` (`host_id`, `last_visited_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ugb_social_read_cursor` (
  `user_id` BIGINT NOT NULL,
  `visitors_read_at` DATETIME(3) NOT NULL DEFAULT '1970-01-01 00:00:00.000',
  `fans_read_at` DATETIME(3) NOT NULL DEFAULT '1970-01-01 00:00:00.000',
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
