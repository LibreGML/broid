-- VIP privacy extras: hide popularity level + allow others to view following/fans lists.
ALTER TABLE `ugb_vip_privacy`
  ADD COLUMN `hide_popularity` TINYINT(1) NOT NULL DEFAULT 0 AFTER `hide_online`,
  ADD COLUMN `allow_view_fans` TINYINT(1) NOT NULL DEFAULT 0 AFTER `hide_popularity`;
