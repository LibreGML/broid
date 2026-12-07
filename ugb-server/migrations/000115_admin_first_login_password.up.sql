-- Schema 115: 新建管理员强制首登改密
-- 动机：建号时运营设的初始密码会经聊天/工单流转，等同长期共享口令。
-- 新建管理员必须首次登录后改密；改密成功清零，并使旧 token 失效（版本 +1）。
ALTER TABLE `ugb_admin_user`
  ADD COLUMN `must_change_password` TINYINT NOT NULL DEFAULT 0 AFTER `permissions_version`;
