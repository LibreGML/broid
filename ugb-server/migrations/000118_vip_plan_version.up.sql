-- 会员定价管控（#73）：给套餐加乐观锁版本列。
-- 为什么需要：updateVipPlan 原来是「先读再整行写」，
-- 两个运营同时编辑时后提交的一方会把前一方刚改的价格/赠币整行覆盖回去，
-- 而改价是资金参数，静默覆盖等于一次无人知晓的改价。加 version 后，
-- 提交时带 version 条件，冲突方拿到 409 并重读，不会再互相覆盖。
ALTER TABLE `ugb_vip_plan`
  ADD COLUMN `version` BIGINT NOT NULL DEFAULT 0 COMMENT '乐观锁版本，每次保存 +1',
  ADD COLUMN `updated_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '最后一次修改人（管理端用户名）';
