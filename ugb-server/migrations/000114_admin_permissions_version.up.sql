-- Schema 114: 管理员权限版本（权限变更立即生效）
-- 动机：JWT 7 天有效，角色/状态变更后旧 token 仍能访问到过期；中间件原先只在
-- token 无角色时才读库，降权后 token 里的旧角色继续生效。每请求查库并比对版本，
-- 版本不一致即 401；patch/改密/关 MFA 时版本 +1。
ALTER TABLE `ugb_admin_user`
  ADD COLUMN `permissions_version` BIGINT NOT NULL DEFAULT 1 AFTER `roles`;
