INSERT INTO notes VALUES ('a;b', 'it''s; fine ^');
INSERT INTO notes VALUES (q'{curly; ^ 'quote'}', q'[x;]');
/* a comment; with SET TERM ^ ; inside */
SELECT "semi;colon" FROM "odd^name"; -- trailing comment; here
SET TERM ^ ;
-- in ^ mode ; separates nothing
SELECT 'x^y;' FROM rdb$database WHERE 1 ^= 2^
/* ^ in a comment */ SELECT ';' FROM rdb$database ^
SET TERM ; ^
SELECT 1 FROM rdb$database
