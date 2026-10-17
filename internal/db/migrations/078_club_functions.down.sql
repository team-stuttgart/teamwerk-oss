-- Rückweg zu 077: Funktionen wieder als CHECK über die sieben Bestandsnamen.
-- Zuweisungen neu angelegter Funktionen gehen dabei verloren (es gibt für sie
-- keinen Wert im alten CHECK).

CREATE TABLE member_club_functions_old (
    member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    function  TEXT    NOT NULL CHECK(function IN ('spieler','trainer','vorstand','vorstand_beisitzer','kassierer','sportliche_leitung','medien')),
    PRIMARY KEY (member_id, function)
);

INSERT INTO member_club_functions_old (member_id, function)
SELECT member_id, function FROM member_club_functions
WHERE function IN ('spieler','trainer','vorstand','vorstand_beisitzer','kassierer','sportliche_leitung','medien');

DROP TABLE member_club_functions;
ALTER TABLE member_club_functions_old RENAME TO member_club_functions;

DROP TABLE club_function_permissions;
DROP TABLE club_functions;
