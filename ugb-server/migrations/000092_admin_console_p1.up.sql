-- Admin console P1: system dictionary (banners use existing ugb_home_banner).

CREATE TABLE IF NOT EXISTS `ugb_sys_dict` (
  `dict_key` VARCHAR(128) NOT NULL,
  `dict_value` TEXT NOT NULL,
  `remark` VARCHAR(255) NOT NULL DEFAULT '',
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`dict_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
