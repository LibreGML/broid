-- 开发期：废除银币，统一货币为 U币（库内仍用 balance_diamond 存余额）
UPDATE ugb_wallet SET balance_silver = 0;

DELETE FROM ugb_asset_ledger WHERE currency = 'SILVER';

-- 商城不再用银币价；订单若曾标 SILVER 改为 DIAMOND 语义（开发期无真实银币单）
UPDATE ugb_mall_product SET price_silver = 0;
UPDATE ugb_mall_order SET pay_currency = 'DIAMOND' WHERE pay_currency = 'SILVER';

-- credited_silver 语义改为收款方入账 U币数量（列名保留，代码映射为 creditedU）
