import type { api, meta } from '../../wailsjs/go/models';

// Tried is what the last run found out about an object.
export interface Tried {
  error: string;
  skipped: boolean;
  check: boolean; // compiled and rolled back
}

export interface Row {
  key: string;
  kind: string;
  name: string;
  bad: boolean; // needs attention
  note: string;
}

export const keyOf = (o: { kind: string; name: string }) => `${o.kind} ${o.name}`;

function noteOf(c: meta.Compiled, t?: Tried): [bad: boolean, note: string] {
  if (c.noBody) return [true, 'У пакета нет тела'];
  if (t?.error) return [true, t.skipped ? `Не проверен: ${t.error}` : t.error];
  if (t && !t.check) return [false, 'Перекомпилирован'];
  if (c.invalid) {
    return [
      true,
      t ? 'Отмечен сервером, но компилируется' : 'Отмечен сервером как недействительный',
    ];
  }
  return [false, t ? 'Компилируется' : ''];
}

// rowsOf joins the marks of the server with what the last runs found out.
export function rowsOf(list: meta.Compiled[], tried: ReadonlyMap<string, Tried>): Row[] {
  return list.map((c) => {
    const key = keyOf(c);
    const [bad, note] = noteOf(c, tried.get(key));
    return { key, kind: c.kind, name: c.name, bad, note };
  });
}

// shown filters the rows. What was just compiled stays among the bad ones,
// for its outcome to be seen.
export function shown(rows: Row[], onlyBad: boolean, filter: string, fresh: ReadonlySet<string>) {
  const text = filter.trim().toUpperCase();
  return rows.filter(
    (r) =>
      (!onlyBad || r.bad || fresh.has(r.key)) && (!text || r.name.toUpperCase().includes(text)),
  );
}

// merged adds the outcomes of a run to those before it.
export function merged(
  tried: ReadonlyMap<string, Tried>,
  outcomes: api.CompileOutcome[],
  check: boolean,
): Map<string, Tried> {
  const out = new Map(tried);
  for (const o of outcomes) out.set(keyOf(o), { error: o.error, skipped: o.skipped, check });
  return out;
}

// summary tells how a run went.
export function summary(rep: api.CompileReport, check: boolean): string {
  const failed = rep.outcomes.filter((o) => o.error && !o.skipped).length;
  const skipped = rep.outcomes.filter((o) => o.skipped).length;
  const parts = [
    `${check ? 'Проверено' : 'Перекомпилировано'}: ${String(rep.outcomes.length - skipped - (check ? 0 : failed))}`,
    `${check ? 'не компилируются' : 'с ошибкой'}: ${String(failed)}`,
  ];
  if (skipped > 0) parts.push(`пропущено: ${String(skipped)}`);
  if (rep.stopped) parts.push(rep.stopped);
  return parts.join(', ');
}
