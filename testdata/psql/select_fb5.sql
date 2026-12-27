execute block as
declare i integer;
begin
  (select 1 from rdb$database) into i;
end
