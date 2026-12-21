import type { api } from '../../wailsjs/go/models';
import type { TypeSpec } from './model';

interface TypeEditorProps {
  info: api.TableEditorInfo;
  value: TypeSpec;
  disabled?: boolean;
  onChange: (t: TypeSpec) => void;
}

const num = (s: string) => (s === '' ? 0 : Number.parseInt(s, 10) || 0);

// TypeEditor edits a column type: the name and the sizes it takes.
export function TypeEditor({ info, value, disabled, onChange }: TypeEditorProps) {
  const ti = info.types.find((t) => t.name === value.name);
  const set = (patch: Partial<TypeSpec>) => {
    onChange({ ...value, ...patch });
  };
  const setName = (name: string) => {
    const next = info.types.find((t) => t.name === name);
    set({
      name,
      length: next?.length ? value.length || 50 : 0,
      precision: next?.precision ? value.precision || (name === 'DECFLOAT' ? 16 : 18) : 0,
      scale: next?.precision && name !== 'DECFLOAT' ? value.scale : 0,
      subType: name === 'BLOB' ? value.subType || 'TEXT' : '',
      segment: 0,
      charset: next?.text ? value.charset : '',
    });
  };
  const text = ti?.text && (value.name !== 'BLOB' || value.subType === 'TEXT');
  return (
    <>
      <label>
        Тип
        <select
          value={value.name}
          disabled={disabled}
          onChange={(e) => {
            setName(e.target.value);
          }}
        >
          {!ti && <option value={value.name}>{value.name}</option>}
          {info.types.map((t) => (
            <option key={t.name} value={t.name}>
              {t.name}
            </option>
          ))}
        </select>
      </label>
      {ti?.length && (
        <label>
          Длина
          <input
            type="number"
            min={1}
            className="num"
            value={value.length}
            disabled={disabled}
            onChange={(e) => {
              set({ length: num(e.target.value) });
            }}
          />
        </label>
      )}
      {ti?.precision && value.name === 'DECFLOAT' && (
        <label>
          Точность
          <select
            value={value.precision}
            disabled={disabled}
            onChange={(e) => {
              set({ precision: num(e.target.value) });
            }}
          >
            <option value={16}>16</option>
            <option value={34}>34</option>
          </select>
        </label>
      )}
      {ti?.precision && value.name !== 'DECFLOAT' && (
        <>
          <label>
            Точность
            <input
              type="number"
              min={1}
              className="num"
              value={value.precision}
              disabled={disabled}
              onChange={(e) => {
                set({ precision: num(e.target.value) });
              }}
            />
          </label>
          <label>
            Масштаб
            <input
              type="number"
              min={0}
              className="num"
              value={value.scale}
              disabled={disabled}
              onChange={(e) => {
                set({ scale: num(e.target.value) });
              }}
            />
          </label>
        </>
      )}
      {value.name === 'BLOB' && (
        <label>
          Подтип
          <select
            value={value.subType}
            disabled={disabled}
            onChange={(e) => {
              set({ subType: e.target.value, charset: '' });
            }}
          >
            <option value="TEXT">TEXT</option>
            <option value="BINARY">BINARY</option>
            {!['TEXT', 'BINARY'].includes(value.subType) && (
              <option value={value.subType}>{value.subType}</option>
            )}
          </select>
        </label>
      )}
      {text && (
        <label>
          Кодировка
          <select
            value={value.charset}
            disabled={disabled}
            onChange={(e) => {
              set({ charset: e.target.value });
            }}
          >
            <option value="">По умолчанию ({info.charset})</option>
            {info.charsets.map((c) => (
              <option key={c.name} value={c.name}>
                {c.name}
              </option>
            ))}
          </select>
        </label>
      )}
    </>
  );
}
