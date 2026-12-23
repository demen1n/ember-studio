import type { api } from '../../wailsjs/go/models';
import { EditorGrid } from './EditorGrid';
import { ConstraintIndexRow, IndexRow } from './IndexRows';
import { type Index, type Table, uniqueName } from './model';
import { Icon } from '../../shared/Icon';

interface IndicesTabProps {
  info: api.TableEditorInfo;
  table: Table;
  details?: api.RelationDetails; // what the server has; none for a new table
  onChange: (t: Table) => void;
}

const gridColumns = [
  { title: '', width: 32 },
  { title: 'Индекс', width: 240 },
  { title: 'На поле' },
  { title: 'Выражение', width: 170 },
  { title: 'Условие', width: 170 },
  { title: 'Уникальный', width: 94 },
  { title: 'Активный', width: 78 },
  { title: 'Сортировка', width: 150 },
  { title: 'Статистика', width: 100 },
  { title: 'Описание', width: 160 },
  { title: '', width: 28 },
];

const newIndex = (name: string): Index => ({
  name,
  unique: false,
  descending: false,
  active: true,
  columns: [],
  expression: '',
  condition: '',
  description: '',
});

// IndicesTab edits the indices of the table. The ones that belong to
// constraints are listed after them, for reading only.
export function IndicesTab({ info, table, details, onChange }: IndicesTabProps) {
  const list = table.indices ?? [];
  const columns = table.columns.map((c) => c.name);
  const server = details?.indices ?? [];
  const kinds = new Map(details?.keys.map((k) => [k.name, k.kind]));
  const setList = (indices: Index[]) => {
    onChange({ ...table, indices });
  };
  const add = () => {
    const taken = [...list, ...server].map((x) => x.name);
    setList([...list, newIndex(uniqueName(`IX_${table.name}_`, taken))]);
  };

  return (
    <div className="te-list">
      <div className="toolbar te-actions">
        <button type="button" onClick={add}>
          <Icon name="plus" />
          Индекс
        </button>
      </div>
      <div className="te-scroll">
        <EditorGrid columns={gridColumns}>
          {list.map((ix, i) => (
            <IndexRow
              key={i}
              ix={ix}
              columns={columns}
              partial={info.major >= 5}
              statistics={server.find((s) => s.name === ix.name)?.statistics}
              onChange={(next) => {
                setList(list.map((o, j) => (j === i ? next : o)));
              }}
              onRemove={() => {
                setList(list.filter((_, j) => j !== i));
              }}
            />
          ))}
          {server
            .filter((ix) => ix.constraint !== '')
            .map((ix) => (
              <ConstraintIndexRow key={ix.name} ix={ix} kind={kinds.get(ix.constraint) ?? ''} />
            ))}
        </EditorGrid>
      </div>
    </div>
  );
}
