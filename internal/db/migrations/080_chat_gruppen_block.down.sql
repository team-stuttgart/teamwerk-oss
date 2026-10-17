-- Rückweg zu 079: der Block `chat_gruppen` entfällt; `mitteilungen` verleiht im
-- Vorgänger-Binary die Gruppen-Sicht wieder selbst.
DELETE FROM club_function_permissions WHERE block = 'chat_gruppen';
