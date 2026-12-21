import { Icon } from '../../shared/Icon';
import { columnDefinition } from './columnView';
import type { Column } from './model';

interface ColumnsBarProps {
  current: Column | undefined;
  filter: string | undefined; // undefined: no search
  onFilter: (f: string | undefined) => void;
  shown: number;
  total: number;
  removed: Column[];
  onRestore: (c: Column) => void;
  sideOpen: boolean;
  onSide: () => void;
}

// ColumnsBar is the line over the columns: the definition of the selected
// column, or the search, then the columns to be dropped and the panel
// switch.
export function ColumnsBar(p: ColumnsBarProps) {
  return (
    <div className="te-def">
      {p.filter === undefined ? (
        <code className="te-def-text" title={p.current && columnDefinition(p.current)}>
          {p.current && (
            <>
              <b>{p.current.name}</b>
              {columnDefinition(p.current).slice(p.current.name.length)}
            </>
          )}
        </code>
      ) : (
        <>
          <input
            className="te-filter"
            autoFocus
            placeholder="Поиск столбца"
            value={p.filter}
            onChange={(e) => {
              p.onFilter(e.target.value);
            }}
            onKeyDown={(e) => {
              if (e.key !== 'Escape') return;
              e.stopPropagation();
              p.onFilter(undefined);
            }}
          />
          <span className="muted">
            {String(p.shown)} из {String(p.total)}
          </span>
          <span className="grow" />
        </>
      )}
      {p.removed.length > 0 && (
        <span className="te-removed">
          Удаляются:{' '}
          {p.removed.map((o) => (
            <button
              key={o.name}
              type="button"
              className="link"
              title="Вернуть столбец"
              onClick={() => {
                p.onRestore(o);
              }}
            >
              {o.name}
              <Icon name="rollback" size={14} />
            </button>
          ))}
        </span>
      )}
      <button
        type="button"
        className="icon"
        title={p.filter === undefined ? 'Поиск столбца (Ctrl+F)' : 'Закрыть поиск (Esc)'}
        onClick={() => {
          p.onFilter(p.filter === undefined ? '' : undefined);
        }}
      >
        <Icon name={p.filter === undefined ? 'search' : 'close'} />
      </button>
      <button
        type="button"
        className="te-side-toggle"
        title={p.sideOpen ? 'Скрыть свойства столбца' : 'Показать свойства столбца'}
        onClick={p.onSide}
      >
        {!p.sideOpen && <Icon name="left" />}
        Свойства
        {p.sideOpen && <Icon name="right" />}
      </button>
    </div>
  );
}
