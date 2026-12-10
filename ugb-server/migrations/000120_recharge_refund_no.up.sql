-- 120: 现金会员单补退款流水号（#72）。
-- 为什么加列：refund_state=REFUNDED 只能说「已退」，财务还需要一个可对账的
-- 微信/银行退款流水号；只写日志无法回查，也无法发现「同一流水号退了两单」。
ALTER TABLE ugb_recharge_order
    ADD COLUMN refund_no VARCHAR(64) NULL COMMENT '退款流水号（财务标记已退款时填写）' AFTER refund_state;
