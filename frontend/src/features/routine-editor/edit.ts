import type { TriggerView } from '../../app/settings';
import { meta } from '../../wailsjs/go/models';
import type { RoutineEdit } from '../workspace/useDocs';
import type { Source } from './source';

export function toEdit(base: meta.Routine, { parts, form }: Source): RoutineEdit {
  return { stamp: base.stamp, parts, form: form && JSON.stringify(form) };
}

export interface Restored {
  base: meta.Routine;
  view?: TriggerView; // the one the source was edited in
  source: Source;
  note: string;
}

// restored puts an edited source over the version r the server has now. The
// base keeps the stamp of the version it was edited from, so that a compile
// tells about the changes made meanwhile.
export function restored(r: meta.Routine, edit: RoutineEdit): Restored {
  const changed = r.stamp !== edit.stamp;
  const form = edit.form
    ? meta.TriggerForm.createFrom(JSON.parse(edit.form) as unknown)
    : undefined;
  const base = meta.Routine.createFrom(r);
  base.stamp = edit.stamp;
  return {
    base,
    view: r.trigger && (form ? 'form' : 'text'),
    source: { parts: r.parts.map((p, i) => edit.parts[i] ?? p.sql), form },
    note: changed
      ? 'Это ваши правки, ещё не скомпилированные. Объект с тех пор изменили на сервере'
      : 'Это ваши правки, ещё не скомпилированные',
  };
}
