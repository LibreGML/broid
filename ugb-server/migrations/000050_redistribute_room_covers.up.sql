-- 存量语聊房封面按 id 轮询新封面池，消除列表同质化。
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_g01.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 0;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_g02.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 1;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_g03.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 2;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_b01.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 3;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_b02.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 4;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_m01.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 5;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_m02.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 6;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_m03.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 7;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_goddess_01.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 8;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_guys_01.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 9;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_portrait_a.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 10;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_portrait_b.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 11;
UPDATE `PartyRoom` SET `coverUrl` = CONCAT('/api/party/media/room-covers/room_cover_sing_01.png'), `updatedAt` = UTC_TIMESTAMP(3) WHERE MOD(`id`, 13) = 12;
