-- Parameters, declarations and every control statement.
create or alter procedure calc_order (
    order_id integer not null,
    rate numeric(9, 2) = 1.5,
    note varchar(40) character set utf8 collate unicode_ci default 'a, b) c',
    kind type of column orders.kind,
    price type of d_money)
returns (total double precision, "Итог" blob sub_type text)
sql security invoker
as
declare function twice(x integer) returns integer;
declare variable i integer = 0;
declare s varchar(20) not null default 'x;y';
declare variable stamp timestamp with time zone;
declare c scroll cursor for (select id, qty from order_lines where order_id = :order_id);
declare n no scroll cursor for (select 1 as id from rdb$database);
declare procedure log_it(msg varchar(100)) as
declare k integer;
begin
  k = 1;
  insert into log (id, msg) values (:k, :msg);
end
declare function twice(x integer) returns integer deterministic as
begin
  return x * 2;
end
begin
  /* begin */
  if (:rate > 1 and (order_id is not null)) then
    i = case when rate = 2 then 1 else 0 end;
  else if (rate in (1, 2)) then
  begin
    i = i + 1;
  end
  else
    :i = twice(:i);

  outer_loop:
  while (i < 10) do
  begin
    i = i + 1;
    if (i = 5) then continue;
    if (i = 6) then continue outer_loop;
    if (i = 7) then break;
    if (i = 8) then leave outer_loop;
  end

  for select id, sum(qty) from order_lines group by id into :i, total do
    suspend;

  rows_loop:for with t as (select 1 as id from rdb$database) select id from t as cursor t_cur do
    i = t_cur.id;

  open c;
  fetch c into :i, :total;
  fetch next from c into i, total;
  fetch absolute 1 + 1 from c into i, total;
  close c;

  select count(*), max(case when id > 1 then id end) from orders where id = :order_id into :i, :total;
  (select 1 from rdb$database) into i;
  update orders set total = :total where id = :order_id returning total into :total;
  update or insert into orders (id, total) values (:order_id, :total) matching (id);
  insert into orders (id) select id from orders;
  delete from orders where id = 0;
  merge into orders o using (select 1 as id from rdb$database) x on x.id = o.id
    when matched then update set total = 1
    when not matched then insert (id) values (x.id)
    returning o.total into :total;

  execute procedure log_it('text');
  execute procedure log_it (s) || 'tail';
  execute procedure log_it s;
  execute procedure other_calc (:i, 1 + 2) returning_values (:i, total);
  execute procedure pkg.calc returning_values :i;

  rdb$set_context('USER_SESSION', 'k', :i);
  post_event 'done_' || :i;
  "Итог" = null;
  suspend;
  exit;

  when sqlcode -803, gdscode lock_conflict, sqlstate '23000' do
    exception;
  when exception e_order do
  begin
    exception e_order 'order ' || :order_id;
    exception e_order using (:order_id, 'text');
    exception e_order;
  end
  when any do
    in autonomous transaction do
      insert into log (id) values (gdscode);
end
