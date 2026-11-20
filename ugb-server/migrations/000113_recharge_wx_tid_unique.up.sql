-- Schema 113: ugb_recharge_order.wx_transaction_id 唯一索引
-- 动机：MarkPaid 的交易号去重原先只靠单订单行锁 + COUNT，两个不同订单并发携带
-- 相同 transactionID 时互不阻塞，可能双双入账（同一笔支付重复 credited）。
-- DB 唯一键兜底：MySQL 唯一索引对 NULL 不生效，未支付订单（wx_transaction_id IS NULL）不受影响。
-- 上线前置：已核对生产无重复 wx_transaction_id（COUNT 拦截多年，预计存量干净）。
ALTER TABLE `ugb_recharge_order`
  ADD UNIQUE KEY `uk_ugb_recharge_wx_tid` (`wx_transaction_id`);
