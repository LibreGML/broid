-- Restore previous seeded admin password hash from 000091.
UPDATE `ugb_admin_user`
SET `password_hash` = '$2a$10$Lw4RzNiTvd9bEbrmDH7Lne6e4xIf84w/AaZBmS.847scFGda21Oce',
    `updated_at` = CURRENT_TIMESTAMP(3)
WHERE `username` = 'admin';
