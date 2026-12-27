create trigger orders_biu for orders active before insert or update position 10
as
begin
  if (new.id is null) then new.id = next value for g_orders;
  :new.total = coalesce(new.total, old.total, 0);
end
