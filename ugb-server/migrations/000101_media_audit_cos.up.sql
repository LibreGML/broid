-- COS CI image audit: object key + machine-audit fields for ReviewImage callbacks.
ALTER TABLE `ugb_media_audit`
  ADD COLUMN `object_key` VARCHAR(512) NOT NULL DEFAULT '' AFTER `url`,
  ADD COLUMN `job_id` VARCHAR(128) NOT NULL DEFAULT '' AFTER `object_key`,
  ADD COLUMN `label` VARCHAR(64) NOT NULL DEFAULT '' AFTER `job_id`,
  ADD COLUMN `score` INT NULL AFTER `label`,
  ADD COLUMN `callback_raw` MEDIUMTEXT NULL AFTER `score`;

ALTER TABLE `ugb_media_audit`
  ADD KEY `ugb_media_audit_object_key` (`object_key`(191), `id`);
