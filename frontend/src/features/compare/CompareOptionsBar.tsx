import { type CompareOptions, kindTitles } from './useCompare';

interface CompareOptionsBarProps {
  options: CompareOptions;
  onChange: (o: CompareOptions) => void;
}

// CompareOptionsBar picks the kinds to compare and how.
export function CompareOptionsBar({ options: o, onChange }: CompareOptionsBarProps) {
  const toggleKind = (k: string) => {
    onChange({
      ...o,
      kinds: o.kinds.includes(k) ? o.kinds.filter((x) => x !== k) : [...o.kinds, k],
    });
  };
  const all = o.kinds.length === kindTitles.length;
  return (
    <div className="import-step compare-options">
      <div className="chips">
        <label className="chip">
          <input
            type="checkbox"
            checked={all}
            onChange={() => {
              onChange({ ...o, kinds: all ? [] : kindTitles.map(([k]) => k) });
            }}
          />{' '}
          все
        </label>
        {kindTitles.map(([k, title]) => (
          <label key={k} className="chip">
            <input
              type="checkbox"
              checked={o.kinds.includes(k)}
              onChange={() => {
                toggleKind(k);
              }}
            />{' '}
            {title}
          </label>
        ))}
      </div>
      <label>
        <input
          type="checkbox"
          checked={o.ignorePositions}
          onChange={(e) => {
            onChange({ ...o, ignorePositions: e.target.checked });
          }}
        />{' '}
        не учитывать порядок столбцов
      </label>
      <label>
        <input
          type="checkbox"
          checked={o.descriptions}
          onChange={(e) => {
            onChange({ ...o, descriptions: e.target.checked });
          }}
        />{' '}
        сравнивать описания
      </label>
      <label title="Изменения типов, которые могут потерять данные, скрипт перечислит, но не выполнит">
        <input
          type="checkbox"
          checked={o.safeTypes}
          onChange={(e) => {
            onChange({ ...o, safeTypes: e.target.checked });
          }}
        />{' '}
        в скрипте только безопасные изменения типов
      </label>
    </div>
  );
}
