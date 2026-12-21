import type { api } from '../../wailsjs/go/models';
import { collations, type Column, type Identity, type TypeSpec } from './model';
import { TypeEditor } from './TypeEditor';

interface ColumnDetailsProps {
  info: api.TableEditorInfo;
  column: Column;
  existing: boolean; // the column is on the server
  onChange: (c: Column) => void;
}

const num = (s: string) => (s === '' ? 0 : Number(s) || 0);

// ColumnDetails edits every property of the selected column.
export function ColumnDetails({ info, column: c, existing, onChange }: ColumnDetailsProps) {
  const set = (patch: Partial<Column>) => {
    onChange({ ...c, ...patch });
  };
  const setIdentity = (patch: Partial<Identity> | null) => {
    if (patch === null) {
      set({ identity: undefined });
      return;
    }
    set({ identity: { always: false, start: 1, increment: 1, ...c.identity, ...patch } });
  };
  // A column on a domain takes the domain's type: the grid shows it, and
  // the same domain chosen again changes nothing.
  const setDomain = (name: string) => {
    const d = info.domains.find((x) => x.name === name);
    set({ computed: '', domain: name, ...(d && { type: structuredClone<TypeSpec>(d.type) }) });
  };
  const computed = c.computed !== '';
  const textType =
    !c.domain && (['CHAR', 'VARCHAR'].includes(c.type.name) || c.type.subType === 'TEXT');
  const colls = textType ? collations(info, c.type) : [];
  return (
    <fieldset className="te-details">
      <label>
        Вид
        <select
          value={computed ? 'computed' : c.domain ? 'domain' : 'type'}
          onChange={(e) => {
            const v = e.target.value;
            if (v === 'computed')
              set({ computed: c.computed || '1', domain: '', identity: undefined });
            else if (v === 'domain') setDomain(info.domains[0]?.name ?? '');
            else set({ computed: '', domain: '' });
          }}
        >
          <option value="type">Тип</option>
          <option value="domain" disabled={info.domains.length === 0}>
            Домен
          </option>
          <option value="computed">Вычисляемый</option>
        </select>
      </label>
      {c.domain !== '' && (
        <label>
          Домен
          <select
            value={c.domain}
            onChange={(e) => {
              setDomain(e.target.value);
            }}
          >
            {!info.domains.some((d) => d.name === c.domain) && (
              <option value={c.domain}>{c.domain}</option>
            )}
            {info.domains.map((d) => (
              <option key={d.name} value={d.name}>
                {d.name}
              </option>
            ))}
          </select>
        </label>
      )}
      {!c.domain && !computed && (
        <TypeEditor
          info={info}
          value={c.type}
          onChange={(type) => {
            set({ type });
          }}
        />
      )}
      {computed && (
        <label className="wide">
          COMPUTED BY
          <input
            value={c.computed}
            onChange={(e) => {
              set({ computed: e.target.value });
            }}
          />
        </label>
      )}
      {colls.length > 0 && (
        <label>
          COLLATE
          <select
            value={c.collation}
            onChange={(e) => {
              set({ collation: e.target.value });
            }}
          >
            <option value="">По умолчанию</option>
            {colls.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </label>
      )}
      {!computed && (
        <label className="check">
          <input
            type="checkbox"
            checked={!!c.identity}
            disabled={existing && !c.identity}
            onChange={(e) => {
              setIdentity(e.target.checked ? {} : null);
            }}
          />
          IDENTITY
        </label>
      )}
      {c.identity && (
        <>
          <label>
            Генерация
            <select
              value={c.identity.always ? 'always' : 'default'}
              onChange={(e) => {
                setIdentity({ always: e.target.value === 'always' });
              }}
            >
              <option value="default">BY DEFAULT</option>
              <option value="always" disabled={info.major < 4}>
                ALWAYS
              </option>
            </select>
          </label>
          <label title="Задаётся при создании столбца">
            Начало
            <input
              type="number"
              className="num"
              value={c.identity.start}
              disabled={existing}
              onChange={(e) => {
                setIdentity({ start: num(e.target.value) });
              }}
            />
          </label>
          <label>
            Шаг
            <input
              type="number"
              className="num"
              value={c.identity.increment || 1}
              disabled={info.major < 4}
              onChange={(e) => {
                setIdentity({ increment: num(e.target.value) });
              }}
            />
          </label>
          {existing && (
            <label title="Перезапустить последовательность при применении">
              Перезапустить с
              <input
                type="number"
                className="num"
                value={c.identity.restart ?? ''}
                onChange={(e) => {
                  setIdentity({
                    restart: e.target.value === '' ? undefined : num(e.target.value),
                  });
                }}
              />
            </label>
          )}
        </>
      )}
      <label className="wide">
        Описание
        <input
          value={c.description}
          onChange={(e) => {
            set({ description: e.target.value });
          }}
        />
      </label>
    </fieldset>
  );
}
