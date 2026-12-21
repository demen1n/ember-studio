import type { importer } from '../../wailsjs/go/models';
import { type FieldMap, mapWarnings } from './model';

interface MapStepProps {
  fields: importer.Field[];
  generators: string[];
  columns: string[];
  map: FieldMap[];
  onChange: (map: FieldMap[]) => void;
  byName: boolean;
  onByName: (on: boolean) => void;
}

// sourceKey encodes the source of a field for one select.
function sourceKey(m: FieldMap): string {
  return m.source === 'column' ? `column:${String(m.column)}` : m.source;
}

// MapStep says where each field of the table takes its value.
export function MapStep(props: MapStepProps) {
  const { fields, generators, columns, map, onChange, byName, onByName } = props;
  const byField = new Map(map.map((m) => [m.field, m]));
  const set = (field: string, patch: Partial<FieldMap>) => {
    const base: FieldMap = byField.get(field) ?? {
      field,
      source: 'skip',
      column: 0,
      value: '',
      generator: '',
    };
    const next = { ...base, ...patch };
    onChange(byField.has(field) ? map.map((m) => (m.field === field ? next : m)) : [...map, next]);
  };
  const choose = (field: string, key: string) => {
    if (key.startsWith('column:')) {
      set(field, { source: 'column', column: Number(key.slice(7)) });
      return;
    }
    const patch: Partial<FieldMap> = { source: key };
    if (key === 'generator' && !byField.get(field)?.generator) {
      patch.generator = generators[0] ?? '';
    }
    set(field, patch);
  };
  const warnings = mapWarnings(fields, map);

  return (
    <div className="te-columns">
      <div className="import-step">
        <label title="Поля таблицы получают столбцы файла с тем же именем (без учёта регистра, пробелов и _)">
          <input
            type="checkbox"
            checked={byName}
            onChange={(e) => {
              onByName(e.target.checked);
            }}
          />{' '}
          Связать по именам
        </label>
        {byName && (
          <button
            type="button"
            onClick={() => {
              onByName(true);
            }}
          >
            Сопоставить заново
          </button>
        )}
        <span className="muted">Столбцов в файле: {columns.length}</span>
      </div>
      {warnings.length > 0 && (
        <div className="warn-banner">
          {warnings.map((w) => (
            <div key={w}>{w}</div>
          ))}
        </div>
      )}
      <div className="te-scroll">
        <table className="te-grid">
          <thead>
            <tr>
              <th>Поле</th>
              <th>Тип</th>
              <th>Источник</th>
              <th>Значение</th>
            </tr>
          </thead>
          <tbody>
            {fields.map((f) => {
              const m = byField.get(f.name);
              const key = m ? sourceKey(m) : 'skip';
              return (
                <tr key={f.name}>
                  <td>
                    {f.name}
                    {f.notNull && !f.generated && <span className="muted"> *</span>}
                  </td>
                  <td className="type">{f.type}</td>
                  <td>
                    <select
                      value={key}
                      disabled={f.readOnly}
                      onChange={(e) => {
                        choose(f.name, e.target.value);
                      }}
                    >
                      <option value="skip">
                        {f.readOnly
                          ? '— вычисляемое'
                          : f.generated
                            ? '— по умолчанию'
                            : '— пропустить'}
                      </option>
                      {columns.map((c, i) => (
                        <option key={i} value={`column:${String(i)}`}>
                          столбец {c}
                        </option>
                      ))}
                      <option value="const">Константа</option>
                      <option value="generator" disabled={generators.length === 0}>
                        Генератор
                      </option>
                    </select>
                  </td>
                  <td>
                    {m?.source === 'const' && (
                      <input
                        value={m.value}
                        placeholder="Значение для всех строк"
                        onChange={(e) => {
                          set(f.name, { value: e.target.value });
                        }}
                      />
                    )}
                    {m?.source === 'generator' && (
                      <select
                        value={m.generator}
                        onChange={(e) => {
                          set(f.name, { generator: e.target.value });
                        }}
                      >
                        {generators.map((g) => (
                          <option key={g} value={g}>
                            NEXT VALUE FOR {g}
                          </option>
                        ))}
                      </select>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}
