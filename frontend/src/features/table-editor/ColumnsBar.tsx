import { useState } from 'react';

import { ContextMenu } from '../../shared/ContextMenu';
import { Icon } from '../../shared/Icon';
import { menuAt, type MenuPlace } from '../../shared/menuAt';
import { columnDefinition } from './columnView';
import { type ExtraColumns, extraTitles } from './extraColumns';
import type { Column } from './model';

interface ColumnsBarProps {
  current: Column | undefined;
  filter: string | undefined; // undefined: no search
  onFilter: (f: string | undefined) => void;
  shown: number;
  total: number;
  removed: Column[];
  onRestore: (c: Column) => void;
  extra: ExtraColumns['all'];
  propsOpen: boolean;
  onProps: () => void;
}

// ColumnsBar is the line over the columns: the definition of the selected
// column, or the search, then the columns to be dropped and the panel
// switch.
export function ColumnsBar(p: ColumnsBarProps) {
  const [menu, setMenu] = useState<MenuPlace>();
  return (
    <div className="toolbar te-def">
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
        title="Какие колонки показывать"
        aria-haspopup="menu"
        onClick={(e) => {
          setMenu(menuAt(e.currentTarget));
        }}
      >
        Колонки
        <Icon name="down" size={14} />
      </button>
      {menu && (
        <ContextMenu
          {...menu}
          items={p.extra.map((c) => ({
            label: extraTitles[c.id],
            hint: c.on ? '✓' : '',
            onClick: c.toggle,
          }))}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
      <button
        type="button"
        className="te-props-toggle"
        title={p.propsOpen ? 'Скрыть свойства столбца' : 'Показать свойства столбца'}
        onClick={p.onProps}
      >
        Свойства
        <Icon name={p.propsOpen ? 'down' : 'up'} />
      </button>
    </div>
  );
}
