recreate package body billing
as
begin
  function rate(kind integer) returns numeric(9, 2);

  procedure recalc(id integer) returns (total numeric(9, 2))
  as
  begin
    total = rate(id);
    suspend;
  end

  function rate(kind integer) returns numeric(9, 2)
  as
  begin
    return iif(kind = 1, 1.5, 2);
  end

  procedure outside(id integer) external name 'mod!proc' engine udr;
end
