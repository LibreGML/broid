-- Additive security foundation. Wave0 can read this schema only BEFORE new
-- session/asset semantics are enabled; then enforce the newer rollback floor.
CREATE TABLE IF NOT EXISTS ugb_security_operation (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
 actor_user_id BIGINT NOT NULL,
 operation VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 request_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 request_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 status VARCHAR(16) NOT NULL DEFAULT 'STARTED',
 result_json JSON NULL,
 created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
 PRIMARY KEY (id),
 UNIQUE KEY uq_security_operation (actor_user_id, operation, request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ugb_asset_ledger (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
 user_id BIGINT NOT NULL,
 currency VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT 'DIAMOND or SILVER',
 delta BIGINT NOT NULL,
 balance_after BIGINT NOT NULL,
 biz_type VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 biz_id VARCHAR(96) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 operation_id BIGINT UNSIGNED NULL,
 created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 PRIMARY KEY (id),
 UNIQUE KEY uq_asset_ledger_business (user_id, currency, biz_type, biz_id),
 KEY idx_asset_ledger_user (user_id, id),
 KEY idx_asset_ledger_operation (operation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ugb_auth_refresh_retry (
 session_id BIGINT UNSIGNED NOT NULL,
 request_id VARCHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 user_id BIGINT NOT NULL,
 old_token_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT '',
 result_cipher LONGBLOB NULL,
 kind VARCHAR(16) NOT NULL COMMENT 'RETRY=60 second encrypted receipt; SESSION_V2=empty request_id family marker',
 expires_at DATETIME(3) NOT NULL,
 created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 PRIMARY KEY (session_id, request_id),
 KEY idx_auth_refresh_retry_expiry (expires_at),
 KEY idx_auth_refresh_retry_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ugb_user_domain_lock (
 user_id BIGINT NOT NULL,
 domain VARCHAR(48) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 PRIMARY KEY (user_id, domain)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
