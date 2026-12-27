execute block (id integer = ?, name varchar(10) = ?) returns (a integer, b integer)
as
declare q varchar(100) = 'select 1, 2 from rdb$database';
declare sql_text varchar(100);
begin
  execute statement q into :a, :b;
  execute statement 'select ' || a || ' from rdb$database' into a;
  execute statement ('delete from t where id = ?') (:id);
  execute statement ('delete from t where id = :id and n = :n') (id := :id, n := a + 1)
    on external data source 'srv:db' as user 'u' password 'p' role 'r'
    with autonomous transaction with caller privileges;
  execute statement ('delete from t') with common transaction;
  for execute statement (:q) into :a, b do
    suspend;
  sql_text = (q);
end;
