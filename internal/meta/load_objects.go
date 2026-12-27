package meta

import (
	"context"
	"database/sql"
)

// RDB$SYSTEM_FLAG of identity generators.
const systemFlagIdentity = 6

func (l *loader) loadTriggers(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select trim(rdb$trigger_name), trim(rdb$relation_name), rdb$trigger_type,
       coalesce(rdb$trigger_sequence, 0), coalesce(rdb$trigger_inactive, 0),
       `+l.body("rdb$trigger_source", sourceChars)+`, `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0), `+l.security()+`
  from rdb$triggers`, func(r *sql.Rows) error {
		var (
			t             Trigger
			table         sql.NullString
			src, desc     blobText
			inactive, sys int64
			definer       sql.NullBool
		)
		if err := r.Scan(&t.Name, &table, &t.RawType, &t.Position, &inactive, &src.short, &src.long, &desc.short,
			&desc.long, &sys, &definer); err != nil {
			return err
		}
		if l.checkTrigs[t.Name] {
			return nil
		}
		t.Table = table.String
		t.Type, _ = DecodeTriggerType(t.RawType)
		t.Inactive = inactive == 1
		t.Security = securityOf(definer)
		t.Source = src.trimmed()
		t.Description = desc.String()
		t.System = sys != 0
		s.Triggers = append(s.Triggers, &t)
		return nil
	})
}

func (l *loader) loadGenerators(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select trim(rdb$generator_name), coalesce(rdb$initial_value, 0),
       coalesce(rdb$generator_increment, 1), `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0)
  from rdb$generators`, func(r *sql.Rows) error {
		var (
			g    Generator
			desc blobText
			sys  int64
		)
		if err := r.Scan(&g.Name, &g.Start, &g.Increment, &desc.short, &desc.long, &sys); err != nil {
			return err
		}
		g.Description = desc.String()
		g.Identity = sys == systemFlagIdentity
		g.System = sys != 0
		s.Generators = append(s.Generators, &g)
		return nil
	})
}

func (l *loader) loadExceptions(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select trim(rdb$exception_name), rdb$message, `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0)
  from rdb$exceptions`, func(r *sql.Rows) error {
		var (
			e    Exception
			msg  sql.NullString
			desc blobText
			sys  int64
		)
		if err := r.Scan(&e.Name, &msg, &desc.short, &desc.long, &sys); err != nil {
			return err
		}
		e.Message = msg.String
		e.Description = desc.String()
		e.System = sys != 0
		s.Exceptions = append(s.Exceptions, &e)
		return nil
	})
}

func (l *loader) loadRoles(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select trim(rdb$role_name), trim(rdb$owner_name), `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0)
  from rdb$roles`, func(r *sql.Rows) error {
		var (
			role  Role
			owner sql.NullString
			desc  blobText
			sys   int64
		)
		if err := r.Scan(&role.Name, &owner, &desc.short, &desc.long, &sys); err != nil {
			return err
		}
		role.Owner = owner.String
		role.Description = desc.String()
		role.System = sys != 0
		s.Roles = append(s.Roles, &role)
		return nil
	})
}
