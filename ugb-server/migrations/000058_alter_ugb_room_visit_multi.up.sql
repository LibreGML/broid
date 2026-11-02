-- Allow multiple recent rooms per user (composite PK).
ALTER TABLE `ugb_room_visit` DROP PRIMARY KEY;
ALTER TABLE `ugb_room_visit` ADD PRIMARY KEY (`user_id`, `room_id`);
ALTER TABLE `ugb_room_visit` ADD INDEX `idx_ugb_room_visit_user_time` (`user_id`, `visited_at`);
