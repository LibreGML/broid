-- Reset default admin login password (username=admin).
UPDATE `ugb_admin_user`
SET `password_hash` = '$2a$10$1gwsRK1NlvUVm8kRxn8ztebhm7mXLTOeow7pP.4BbSBq6zDOlG3c2',
    `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `username` = 'admin';
