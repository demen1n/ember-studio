import type { api } from '../../wailsjs/go/models';
import type { ParamValues } from './useSqlRunner';

// startValues are what the dialog opens with: the value of the last run,
// else the default of the procedure, else an empty text.
export function startValues(
  names: string[],
  last: ParamValues,
  hints: api.ParamHint[],
): ParamValues {
  const value = (name: string) => {
    if (name in last) return last[name] ?? null;
    const h = hints.find((x) => x.param === name);
    return h?.hasValue ? (h.value ?? null) : '';
  };
  return Object.fromEntries(names.map((n) => [n, value(n)]));
}

// paramLabel names a parameter: ? have numbers, and a procedure parameter
// passed under another name shows its own.
export function paramLabel(name: string, hint?: api.ParamHint): string {
  const shown = /^\d+$/.test(name) ? `? №${name}` : `:${name}`;
  return hint && hint.name !== name ? `${shown} ${hint.name}` : shown;
}

export function paramNote(hint: api.ParamHint): string {
  return hint.default ? `${hint.type}, по умолчанию ${hint.default}` : hint.type;
}
