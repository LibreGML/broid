-- 官网下载按唯一 IP 计数：同一 IP 只计 1 次。
CREATE TABLE IF NOT EXISTS `ugb_office_download_ip` (
  `ip` VARCHAR(64) NOT NULL,
  `counter_key` VARCHAR(64) NOT NULL,
  `first_seen_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`counter_key`, `ip`),
  KEY `ugb_office_download_ip_seen_idx` (`counter_key`, `first_seen_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 旧计数未按 IP 去重，重置后以唯一 IP 为准。
UPDATE `ugb_office_counter`
SET `value` = 0, `updated_at` = NOW(3)
WHERE `counter_key` = 'android_apk_download';
