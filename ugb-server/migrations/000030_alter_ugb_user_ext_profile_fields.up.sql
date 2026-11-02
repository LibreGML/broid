ALTER TABLE `ugb_user_ext`
  ADD COLUMN `birthday` DATE NULL,
  ADD COLUMN `voice_type` VARCHAR(32) NULL,
  ADD COLUMN `persona_tags` JSON NULL;
