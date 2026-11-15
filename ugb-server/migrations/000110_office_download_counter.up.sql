-- 官网 Android 下载按钮点击计数（持久化；公开读写）。
CREATE TABLE IF NOT EXISTS `ugb_office_counter` (
  `counter_key` VARCHAR(64) NOT NULL,
  `value` BIGINT NOT NULL DEFAULT 0,
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`counter_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `ugb_office_counter` (`counter_key`, `value`, `updated_at`)
VALUES ('android_apk_download', 0, NOW(3))
ON DUPLICATE KEY UPDATE `counter_key` = `counter_key`;
