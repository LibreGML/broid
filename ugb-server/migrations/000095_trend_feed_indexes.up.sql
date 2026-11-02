-- Feed hot path: status+id cursor scans; optional city filter on normalized city.
ALTER TABLE `ugb_trend`
  ADD KEY `ugb_trend_status_id_idx` (`status`, `id`),
  ADD KEY `ugb_trend_status_city_id_idx` (`status`, `city`, `id`);
