-- Revert to one row per user (keeps newest room_id per user when collapsing).
DELETE t1 FROM `ugb_room_visit` t1
INNER JOIN `ugb_room_visit` t2
  ON t1.user_id = t2.user_id AND t1.visited_at < t2.visited_at;
ALTER TABLE `ugb_room_visit` DROP INDEX `idx_ugb_room_visit_user_time`;
ALTER TABLE `ugb_room_visit` DROP PRIMARY KEY;
ALTER TABLE `ugb_room_visit` ADD PRIMARY KEY (`user_id`);
