-- 现金 VIP 下单快照（#72）：把履约要用的参数在下单时就固化到订单上。
--
-- 为什么必须落快照：履约原来按「付款时」的在售行读取套餐，
-- 下单到回调之间一旦下架、改天数或改赠币，就会出现两种错：
--   - 下架 → PLAN_NOT_FOUND，MarkPaid 整体回滚，回调回 FAIL，
--            用户已付款却没有会员，而且系统里没有补单路径；
--   - 改天数/赠币 → 按新值履约，用户付的是旧价、拿到的是新权益。
-- 订单本来就记了 diamond（赠币快照），这里补齐天数与钻级，
-- 让「按下单快照履约」有完整依据。
ALTER TABLE `ugb_recharge_order`
  ADD COLUMN `vip_tier_snapshot` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '下单时钻级快照',
  ADD COLUMN `vip_days_snapshot` INT NOT NULL DEFAULT 0 COMMENT '下单时会期天数快照',
  -- 退款需要知道这单实际成交价，改价后不能按新价退。
  ADD COLUMN `refund_state` VARCHAR(16) NOT NULL DEFAULT '' COMMENT '退款状态：REFUND_REQUIRED / REFUNDED',
  ADD KEY `ugb_recharge_order_refund_idx` (`refund_state`, `paid_at`);
