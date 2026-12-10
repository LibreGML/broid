-- 回滚只删本次新增的两列：价格本身仍在表里，不受影响。
ALTER TABLE `ugb_vip_plan`
  DROP COLUMN `updated_by`,
  DROP COLUMN `version`;
