# ADR 0004 · 真机 adb，不用模拟器

> **STATUS**: Accepted  
> **FACT_CHECK**: 2026-10-23

## 决定

客户端验收以真机 adb 为准；默认不使用模拟器。

## 后果

设备脚本在 `scripts/`；禁随意 `pm clear`（ai-manual S10）。
