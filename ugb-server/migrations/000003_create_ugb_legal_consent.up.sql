CREATE TABLE IF NOT EXISTS `ugb_legal_consent` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL,
  `agreement_type` VARCHAR(32) NOT NULL,
  `agreement_version` VARCHAR(64) NOT NULL,
  `client_version` VARCHAR(64) NULL,
  `source` VARCHAR(32) NOT NULL,
  `accepted_at` DATETIME(3) NOT NULL,
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `ugb_legal_consent_user_agreement_uq` (`user_id`, `agreement_type`, `agreement_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
