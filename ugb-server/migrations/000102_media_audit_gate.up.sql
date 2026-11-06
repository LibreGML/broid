-- Media audit gate: store COS object key + display URL after PASS.
ALTER TABLE `ugb_media`
  ADD COLUMN `object_key` VARCHAR(512) NOT NULL DEFAULT '' AFTER `path`,
  ADD COLUMN `public_url` VARCHAR(1024) NOT NULL DEFAULT '' AFTER `object_key`;

ALTER TABLE `ugb_media`
  ADD KEY `ugb_media_object_key` (`object_key`(191));
