-- 回滚只删配置表：会员资格、订单、赠币领取记录都在其它表，不受影响。
DROP TABLE IF EXISTS `ugb_vip_plan`;
