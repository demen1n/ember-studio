import { useEffect, useRef, useState } from 'react';

import type { QueryTab } from './queryTabs';
import { ContextMenu } from '../../shared/ContextMenu';
import type { MenuPlace } from '../../shared/menuAt';
import { Icon } from '../../shared/Icon';

interface QueryTabStripProps {
  tabs: QueryTab[];
  activeTab: string;
  running: (id: string) => boolean;
  onSelect: (id: string) => void;
  onAdd: () => void;
  onClose: (id: string) => void;
  onCloseOthers: (id: string) => void;
  onRename: (id: string, title: string) => void;
  onMove: (id: string, to: string) => void;
}

const dragType = 'application/x-ember-query-tab';

// QueryTabStrip shows the query tabs of an SQL editor: a double click
// renames a tab, dragging moves it, a middle click closes it.
export function QueryTabStrip(p: QueryTabStripProps) {
  const [editing, setEditing] = useState<string>();
  const [menu, setMenu] = useState<MenuPlace & { id: string }>();
  const cancelled = useRef(false); // Escape: blur without renaming
  const single = p.tabs.length === 1;
  const root = useRef<HTMLDivElement>(null);

  // A new tab may be outside of the scrolled strip.
  useEffect(() => {
    root.current
      ?.querySelector('.query-tab.active')
      ?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }, [p.activeTab]);

  return (
    <div className="flat query-tabs" role="tablist" aria-label="Запросы" ref={root}>
      {p.tabs.map((t) => (
        <div
          key={t.id}
          role="tab"
          aria-selected={t.id === p.activeTab}
          className={`query-tab${t.id === p.activeTab ? ' active' : ''}`}
          draggable={editing !== t.id}
          onDragStart={(e) => {
            e.dataTransfer.setData(dragType, t.id);
            e.dataTransfer.effectAllowed = 'move';
          }}
          onDragOver={(e) => {
            if (e.dataTransfer.types.includes(dragType)) e.preventDefault();
          }}
          onDrop={(e) => {
            const id = e.dataTransfer.getData(dragType);
            if (id) p.onMove(id, t.id);
          }}
          onClick={() => {
            p.onSelect(t.id);
          }}
          onDoubleClick={() => {
            setEditing(t.id);
          }}
          onAuxClick={(e) => {
            if (e.button === 1 && !single && !p.running(t.id)) p.onClose(t.id);
          }}
          onContextMenu={(e) => {
            e.preventDefault();
            setMenu({ x: e.clientX, y: e.clientY, id: t.id });
          }}
          title={`${t.title} — двойной щелчок: переименовать`}
        >
          {editing === t.id ? (
            <input
              className="query-tab-title"
              defaultValue={t.title}
              autoFocus
              onFocus={(e) => {
                e.currentTarget.select();
              }}
              onKeyDown={(e) => {
                if (e.key === 'Enter') e.currentTarget.blur();
                if (e.key === 'Escape') {
                  cancelled.current = true;
                  e.currentTarget.blur();
                }
              }}
              onBlur={(e) => {
                if (!cancelled.current) p.onRename(t.id, e.currentTarget.value);
                cancelled.current = false;
                setEditing(undefined);
              }}
            />
          ) : (
            <span className="query-tab-text">
              {p.running(t.id) && <span className="tab-running" title="Выполняется" />}
              {t.title}
            </span>
          )}
          {!single && (
            <button
              type="button"
              title={p.running(t.id) ? 'Сначала прервите запрос' : 'Закрыть вкладку (Ctrl+W)'}
              disabled={p.running(t.id)}
              onClick={(e) => {
                e.stopPropagation();
                p.onClose(t.id);
              }}
            >
              <Icon name="close" size={14} />
            </button>
          )}
        </div>
      ))}
      <button
        type="button"
        className="doc-new"
        title="Ещё один запрос в этой же транзакции (Ctrl+T)"
        onClick={p.onAdd}
      >
        <Icon name="plus" size={14} />
        <span>Запрос</span>
      </button>
      {menu && (
        <ContextMenu
          {...menu}
          items={[
            {
              label: 'Закрыть запрос',
              hint: 'Ctrl+W',
              disabled: single || p.running(menu.id),
              onClick: () => {
                p.onClose(menu.id);
              },
            },
            {
              label: 'Закрыть другие запросы',
              disabled: single,
              onClick: () => {
                p.onCloseOthers(menu.id);
              },
            },
            {
              label: 'Переименовать',
              divider: true,
              onClick: () => {
                setEditing(menu.id);
              },
            },
          ]}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
    </div>
  );
}
