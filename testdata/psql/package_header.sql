recreate package billing
as
begin
  function rate(kind integer = 1) returns numeric(9, 2) not deterministic;
  procedure recalc(id integer) returns (total numeric(9, 2));
end
