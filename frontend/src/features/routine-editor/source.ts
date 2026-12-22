import type { TriggerView } from '../../app/settings';
import { meta } from '../../wailsjs/go/models';
import { summary } from './trigger';

// Source is what the editor holds: the text of each part and, for a trigger
// shown in the form, its header.
export interface Source {
  parts: string[];
  form?: meta.TriggerForm;
}

// viewOf returns the source of a routine as the editor shows it. Only a
// trigger has two views; one of an unknown type has no header to show.
export function viewOf(r: meta.Routine, view: TriggerView): Source {
  if (view === 'text' && r.trigger && r.text) return { parts: [r.text] };
  return {
    parts: r.parts.map((p) => p.sql),
    form: r.trigger && meta.TriggerForm.createFrom(r.trigger),
  };
}

// isDirty compares the edited source with the saved one in the same view.
export function isDirty(saved: Source, now: Source): boolean {
  return (
    saved.parts.some((p, i) => p !== now.parts[i]) ||
    JSON.stringify(saved.form ?? null) !== JSON.stringify(now.form ?? null)
  );
}

// routineText renders a source for the diff view.
export function routineText({ parts, form }: Source): string {
  const body = parts.join('\n\n');
  return form ? `${summary(form)}\n${body}` : body;
}
