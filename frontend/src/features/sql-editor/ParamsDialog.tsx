import { useState, type SubmitEvent } from 'react';

import type { ParamValues } from './useSqlRunner';

interface ParamsDialogProps {
  names: string[];
  initial: ParamValues;
  onSubmit: (values: ParamValues) => void;
  onCancel: () => void;
}

// ParamsDialog asks for :name and ? values; NULL is a separate switch.
export function ParamsDialog({ names, initial, onSubmit, onCancel }: ParamsDialogProps) {
  const [values, setValues] = useState<ParamValues>(() =>
    Object.fromEntries(names.map((n) => [n, n in initial ? (initial[n] ?? null) : ''])),
  );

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
          return (
            <div key={n} className="param-row">
              <label htmlFor={`param-${n}`}>{/^\d+$/.test(n) ? `? №${n}` : `:${n}`}</label>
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
            </div>
          );
        })}
        <div className="actions">
          <span className="grow" />
          <button type="button" onClick={onCancel}>
            Отмена
          </button>
          <button type="submit" className="primary">
            Выполнить
          </button>
        </div>
      </form>
    </div>
  );
}
