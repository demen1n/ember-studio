-- no SET TERM: PSQL bodies are found by BEGIN ... END
CREATE OR ALTER PROCEDURE p_nested (n INTEGER)
RETURNS (r VARCHAR(20))
AS
DECLARE VARIABLE i INTEGER = 0;
DECLARE c CURSOR FOR (SELECT 1 FROM rdb$database);
BEGIN
  WHILE (i < n) DO
  BEGIN
    i = i + 1;
    IF (MOD(i, 2) = 0) THEN
    BEGIN
      r = CASE WHEN i > 5 THEN 'big;' ELSE 'small' END;
      SUSPEND;
    END
    ELSE
      r = NULL;
  END
END;

EXECUTE BLOCK AS
DECLARE x INTEGER;
BEGIN
  BEGIN
    x = 1;
  END
  WHEN ANY DO x = 0;
END;

SELECT CASE WHEN 1 = 1 THEN 'a' END FROM rdb$database;
UPDATE orders SET total = 0 WHERE id = 1
