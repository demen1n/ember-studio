import { useState, type SubmitEvent } from 'react';

import type { api } from '../../wailsjs/go/models';
import { paramLabel, paramNote, startValues } from './params';
import type { ParamValues } from './useSqlRunner';

interface ParamsDialogProps {
  names: string[];
  initial: ParamValues;
  hints: api.ParamHint[];
  submit?: string; // the button
  onSubmit: (values: ParamValues) => void;
  onCancel: () => void;
}

// ParamsDialog asks for :name and ? values; NULL is a separate switch.
export function ParamsDialog({
  names,
  initial,
  hints,
  submit: action = 'Выполнить',
  onSubmit,
  onCancel,
}: ParamsDialogProps) {
  const [values, setValues] = useState<ParamValues>(() => startValues(names, initial, hints));

  const set = (name: string, v: string | null) => {
    setValues((old) => ({ ...old, [name]: v }));
  };

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    onSubmit(values);
  }

  return (
    <div className="modal-backdrop">
      <form className="modal params-dialog" onSubmit={submit}>
        <h2>Параметры</h2>
        {names.map((n, i) => {
          const v = values[n] ?? null;
          const hint = hints.find((h) => h.param === n);
          return (
            <div key={n} className="param-row">
              <label htmlFor={`param-${n}`}>{paramLabel(n, hint)}</label>
              <input
                id={`param-${n}`}
                value={v ?? ''}
                disabled={v === null}
                autoFocus={i === 0}
                onChange={(e) => {
                  set(n, e.target.value);
                }}
              />
              <label className="null-switch">
                <input
                  type="checkbox"
                  checked={v === null}
                  onChange={(e) => {
                    set(n, e.target.checked ? null : '');
                  }}
                />
                NULL
              </label>
              {hint && <span className="param-type muted">{paramNote(hint)}</span>}
            </div>
          );
        })}
        <div className="actions">
          <span className="grow" />
          <button type="button" onClick={onCancel}>
            Отмена
          </button>
          <button type="submit" className="primary">
            {action}
          </button>
        </div>
      </form>
    </div>
  );
}
