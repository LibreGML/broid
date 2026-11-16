// Package wallet — 钻石钱包加扣币与流水。
//
// 【Java对照】WalletService。
// 【路由】（被 pay/gift/admin 调用，少直接暴露）
// 【入口】wallet.go / pool.go
// 【表】钱包余额表 + AssetLedger
// 【排查】余额不对：对流水 ledger；是否经 securityops 闸门。
package wallet
// LOC: ugb-server/internal/wallet/doc.go
// 搜: 钱包 钻石 余额 扣款 入账 ledger Credit Debit FOR UPDATE Spend todayLeft 福利池 welfare INSUFFICIENT WALLET_INVARIANT
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
