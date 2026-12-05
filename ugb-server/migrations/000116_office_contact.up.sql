-- 官网联系表单落表：公开提交、按 IP 限流由网关/服务端中间件负责。
-- 为什么要独立表而不是只发邮件：邮件链路不可查证，运营需要在库内核对「谁在什么时候提交了什么」。
-- fingerprint 为 10 分钟内的重复提交去重键（同 IP + 邮箱 + 主题 + 正文），
-- 唯一索引保证同一份内容的并发重复提交只有一行落库。
CREATE TABLE IF NOT EXISTS `ugb_office_contact` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL,
  `email` VARCHAR(190) NOT NULL,
  `subject` VARCHAR(190) NOT NULL DEFAULT '',
  `message` VARCHAR(2000) NOT NULL,
  `client_ip` VARCHAR(64) NOT NULL DEFAULT '',
  `fingerprint` CHAR(64) NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_office_contact_fingerprint_uq` (`fingerprint`),
  KEY `ugb_office_contact_created_idx` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
