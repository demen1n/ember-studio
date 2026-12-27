import { useEffect, useState } from 'react';

import { Explorer } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { complete, everyone, granteeKinds, newForm, toggled, toInput } from './grantForm';

interface GrantDialogProps {
  connId: string;
  kind: string;
  name: string;
  allowed: string[];
  onSubmit: (to: api.GrantInput) => void;
  onCancel: () => void;
}

// GrantDialog asks whom to give which privileges; the script comes next.
export function GrantDialog({ connId, kind, name, allowed, onSubmit, onCancel }: GrantDialogProps) {
  const [form, setForm] = useState(() => newForm(allowed));
  const [groups, setGroups] = useState<api.ExplorerGroup[]>([]);
  useEffect(() => {
    // The names are only a help.
    Explorer(connId).then(
      (x) => {
        setGroups(x.groups);
      },
      () => undefined,
    );
  }, [connId]);
  const known = groups.find((g) => g.kind === form.kind)?.items.filter((i) => !i.system) ?? [];

  return (
    <div className="modal-backdrop">
      <form
        className="modal grant-options"
        onSubmit={(e) => {
          e.preventDefault();
          if (complete(form)) onSubmit(toInput(form));
        }}
      >
        <h2>Выдать права на {name}</h2>
        <div className="grant-form">
          <label htmlFor="grant-kind">Кому</label>
          <select
            id="grant-kind"
            value={form.kind}
            onChange={(e) => {
              setForm({ ...form, kind: e.target.value, grantee: '' });
            }}
          >
            {granteeKinds.map(([id, title]) => (
              <option key={id} value={id}>
                {title}
              </option>
            ))}
          </select>
          {form.kind !== everyone && (
            <>
              <label htmlFor="grant-name">Имя</label>
              <input
                id="grant-name"
                list="grant-names"
                value={form.grantee}
                autoFocus
                title="Как в SQL: ivan — это IVAN, имя с учётом регистра берётся в двойные кавычки"
                onChange={(e) => {
                  setForm({ ...form, grantee: e.target.value });
                }}
              />
              <datalist id="grant-names">
                {known.map((i) => (
                  <option key={i.name} value={i.name} />
                ))}
              </datalist>
            </>
          )}
        </div>
        <div className="grant-privileges">
          {allowed.map((p) => (
            <label key={p} className="check">
              <input
                type="checkbox"
                checked={form.privileges.includes(p)}
                onChange={() => {
                  setForm({ ...form, privileges: toggled(form.privileges, p) });
                }}
              />
              {p === 'MEMBER' ? 'Членство в роли' : p}
            </label>
          ))}
        </div>
        <label className="check">
          <input
            type="checkbox"
            checked={form.option}
            onChange={(e) => {
              setForm({ ...form, option: e.target.checked });
            }}
          />
          Может передать их другим ({kind === 'role' ? 'WITH ADMIN OPTION' : 'WITH GRANT OPTION'})
        </label>
        <div className="actions">
          <span className="grow" />
          <button type="submit" className="primary" disabled={!complete(form)}>
            Показать SQL…
          </button>
          <button type="button" onClick={onCancel}>
            Отмена
          </button>
        </div>
      </form>
    </div>
  );
}
