import type { api } from '../../wailsjs/go/models';
import { ColumnList } from './ColumnList';
import { sortTitle } from './constraintIndex';
import { NameCell, RemoveCell } from './EditorGrid';
import type { Index } from './model';

// The selectivity of an index: 1 / number of distinct keys.
const statText = (v: number | undefined) =>
  v === undefined ? '' : v.toLocaleString('ru-RU', { maximumFractionDigits: 10 });

const statHint = 'Селективность на момент последнего подсчёта (SET STATISTICS): меньше — лучше';

interface IndexRowProps {
  ix: Index;
  columns: string[]; // of the table
  partial: boolean; // the server has partial indices
  statistics?: number;
  onChange: (ix: Index) => void;
  onRemove: () => void;
}

// IndexRow edits an index: it is either on columns or on an expression, so
// one of the two cells is closed while the other is filled.
export function IndexRow(props: IndexRowProps) {
  const { ix, columns, partial, statistics, onChange, onRemove } = props;
  const onColumns = (ix.columns ?? []).length > 0;
  const flag = (key: 'unique' | 'active') => (
    <td className="center">
      <input
        type="checkbox"
        checked={ix[key]}
        onChange={(e) => {
          onChange({ ...ix, [key]: e.target.checked });
        }}
      />
    </td>
  );
  return (
    <tr>
      <td />
      <NameCell
        value={ix.name}
        placeholder="Имя"
        onChange={(name) => {
          onChange({ ...ix, name });
        }}
      />
      <td>
        {ix.expression === '' && (
          <ColumnList
            value={ix.columns}
            options={columns}
            onChange={(cols) => {
              onChange({ ...ix, columns: cols });
            }}
          />
        )}
      </td>
      <td>
        <input
          className="mono"
          value={ix.expression}
          title={onColumns ? 'Индекс по выражению — без полей: сначала уберите их' : ix.expression}
          disabled={onColumns}
          onChange={(e) => {
            onChange({ ...ix, expression: e.target.value });
          }}
        />
      </td>
      <td>
        <input
          className="mono"
          value={ix.condition}
          title={partial ? ix.condition : 'Частичные индексы — с Firebird 5'}
          disabled={!partial && ix.condition === ''}
          onChange={(e) => {
            onChange({ ...ix, condition: e.target.value });
          }}
        />
      </td>
      {flag('unique')}
      {flag('active')}
      <td>
        <select
          value={ix.descending ? 'desc' : 'asc'}
          onChange={(e) => {
            onChange({ ...ix, descending: e.target.value === 'desc' });
          }}
        >
          <option value="asc">{sortTitle(false)}</option>
          <option value="desc">{sortTitle(true)}</option>
        </select>
      </td>
      <td className="num muted" title={statHint}>
        {statText(statistics)}
      </td>
      <td>
        <input
          value={ix.description}
          title={ix.description}
          onChange={(e) => {
            onChange({ ...ix, description: e.target.value });
          }}
        />
      </td>
      <RemoveCell title="Удалить индекс" onRemove={onRemove} />
    </tr>
  );
}

const marks: Record<string, string> = { 'PRIMARY KEY': 'PK', 'FOREIGN KEY': 'FK', UNIQUE: 'UQ' };

interface ConstraintIndexRowProps {
  ix: api.IndexRow;
  kind: string; // of the constraint
}

// ConstraintIndexRow shows an index that the server keeps for a key.
export function ConstraintIndexRow({ ix, kind }: ConstraintIndexRowProps) {
  return (
    <tr
      className="locked"
      title={`Индекс ограничения ${ix.constraint}: меняется на вкладке «Ограничения»`}
    >
      <td className="center">
        <span className="key-mark">{marks[kind] ?? kind}</span>
      </td>
      <td className="text">{ix.name}</td>
      <td className="text">{ix.fields}</td>
      <td />
      <td />
      <td className="center">
        <input type="checkbox" checked={ix.unique} disabled />
      </td>
      <td className="center">
        <input type="checkbox" checked={ix.active} disabled />
      </td>
      <td>{sortTitle(ix.descending)}</td>
      <td className="num" title={statHint}>
        {statText(ix.statistics)}
      </td>
      <td className="text">{ix.description}</td>
      <td />
    </tr>
  );
}
