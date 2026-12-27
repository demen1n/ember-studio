create trigger watch_ddl after create table or alter procedure as
begin
  in autonomous transaction do
    execute procedure log_ddl(rdb$get_context('DDL_TRIGGER', 'SQL_TEXT'));
end
