-- emoji 在 utf8mb4_unicode_ci 下可能被判为相等，导致第二枚不同表情误走 DELETE。
-- 改为 utf8mb4_bin，按字节精确比较。
ALTER TABLE `ugb_message_reaction`
  MODIFY COLUMN `emoji` VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL;
