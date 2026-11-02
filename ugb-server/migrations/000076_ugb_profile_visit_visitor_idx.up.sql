-- outbound「我看过谁」按 visitor_id 时间序检索
ALTER TABLE `ugb_profile_visit`
  ADD INDEX `ugb_profile_visit_visitor_time_idx` (`visitor_id`, `last_visited_at`);
