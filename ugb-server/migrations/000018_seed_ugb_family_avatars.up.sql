UPDATE `ugb_family` SET `avatar_url` = ELT(`id`, 'avatar-03.png', 'avatar-05.png', 'avatar-08.png', 'avatar-02.png') WHERE `id` IN (1, 2, 3, 4);
