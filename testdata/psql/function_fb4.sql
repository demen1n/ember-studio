create function f (x decfloat(34)) returns varchar(10) character set utf8 collate unicode_ci
sql security definer
as
begin
  set time zone local;
  alter session reset;
  execute statement ('delete from t where id = :id') (excess id := 1);
  return x;
end
