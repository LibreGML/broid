ALTER TABLE `ugb_treehole`
  ADD COLUMN `voice_url` VARCHAR(512) NULL AFTER `mood`,
  ADD COLUMN `voice_duration_ms` BIGINT NOT NULL DEFAULT 0 AFTER `voice_url`;

UPDATE `ugb_treehole` AS t
JOIN (SELECT MIN(id) AS id FROM `ugb_treehole`) AS m ON t.id = m.id
SET t.voice_duration_ms = 12000
WHERE t.voice_duration_ms = 0;
