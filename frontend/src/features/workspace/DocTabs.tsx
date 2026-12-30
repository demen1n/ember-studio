import { useEffect, useRef, useState } from 'react';

import { ContextMenu } from '../../shared/ContextMenu';
import { menuAt, type MenuPlace } from '../../shared/menuAt';
import { Icon } from '../../shared/Icon';
import { docIcon } from './docIcon';
import { type Loss, lossText } from './tabState';
import { docTitle, type Doc } from './useDocs';
import { useOverflow } from './useOverflow';

interface DocTabsProps {
  docs: Doc[];
  activeId?: string;
  prod: boolean;
  losses: (d: Doc) => Loss[]; // what closing the tab would lose
  // The active SQL editor draws its query tabs into this element: a group of
  // tabs in the strip is one transaction.
  onQuerySlot: (el: HTMLElement | null) => void;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
  onCloseMany: (docs: Doc[]) => void;
  onReopen: () => void;
  onNewSql: () => void;
  onNewScript: () => void;
  onOpenScript: () => void;
  onImport: () => void;
  onList: () => void; // of the open tabs
}

const named = (text: string) => ({ title: text, 'aria-label': text });

export function DocTabs(props: DocTabsProps) {
  const { docs, activeId, prod, losses, onQuerySlot, onSelect, onClose } = props;
  const [menu, setMenu] = useState<MenuPlace>();
  const [tabMenu, setTabMenu] = useState<MenuPlace & { doc: Doc }>();
  const strip = useRef<HTMLDivElement>(null);
  const hidden = useOverflow(strip);
  const count = docs.reduce((n, d) => n + (d.type === 'sql' ? d.tabs.length : 1), 0);
  const scroll = (by: -1 | 1) => {
    const el = strip.current;
    el?.scrollBy({ left: by * el.clientWidth * 0.8, behavior: 'smooth' });
  };

  // A tab opened from the tree may be outside of the scrolled strip.
  useEffect(() => {
    strip.current
      ?.querySelector('.doc-group.active')
      ?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }, [activeId, docs.length]);

  // The strip has no scrollbar: the wheel and the arrows move it. React listens to the wheel
  // passively, and the query tabs in the strip are drawn by another component.
  useEffect(() => {
    const el = strip.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      if (el.scrollWidth <= el.clientWidth || e.deltaX !== 0 || e.ctrlKey) return;
      e.preventDefault();
      el.scrollLeft += e.deltaY;
    };
    // A middle click closes a tab and does not start the scrolling mode.
    const onMouseDown = (e: MouseEvent) => {
      if (e.button === 1) e.preventDefault();
    };
    el.addEventListener('wheel', onWheel, { passive: false });
    el.addEventListener('mousedown', onMouseDown);
    return () => {
      el.removeEventListener('wheel', onWheel);
      el.removeEventListener('mousedown', onMouseDown);
    };
  }, []);

  return (
    <div className="flat doc-tabs">
      {prod && (
        <span
          className="doc-prod"
          title="Любые изменения данных и метаданных требуют подтверждения"
        >
          PROD
        </span>
      )}
      <div className="doc-strip-frame">
        {hidden.left && (
          <button
            type="button"
            className="doc-scroll left"
            title="Вкладки слева"
            onClick={() => {
              scroll(-1);
            }}
          >
            <Icon name="left" />
          </button>
        )}
        <div className="doc-strip" role="tablist" ref={strip}>
          {docs.map((d) => {
            const active = d.id === activeId;
            const lost = losses(d);
            const state = `${active ? ' active' : ''}${lost.includes('tx') ? ' uncommitted' : ''}`;
            return (
              <div key={d.id} className={`doc-group${state}`}>
                <div
                  role="tab"
                  aria-selected={active}
                  className={`doc-tab${active ? ' active' : ''}`}
                  onClick={() => {
                    onSelect(d.id);
                  }}
                  onAuxClick={(e) => {
                    if (e.button === 1) {
                      onClose(d.id);
                    }
                  }}
                  onContextMenu={(e) => {
                    e.preventDefault();
                    setTabMenu({ x: e.clientX, y: e.clientY, doc: d });
                  }}
                  title={docTitle(d)}
                >
                  <Icon name={docIcon(d)} />
                  <span className="doc-title">{docTitle(d)}</span>
                  {lost.map((l) => (
                    // Shapes differ, not only colours.
                    <span key={l} className={`doc-mark ${l}`} role="img" {...named(lossText[l])} />
                  ))}
                  <button
                    type="button"
                    title="Закрыть"
                    onClick={(e) => {
                      e.stopPropagation();
                      onClose(d.id);
                    }}
                  >
                    <Icon name="close" size={14} />
                  </button>
                </div>
                {active && d.type === 'sql' && <div className="query-slot" ref={onQuerySlot} />}
              </div>
            );
          })}
        </div>
        {hidden.right && (
          <button
            type="button"
            className="doc-scroll right"
            title="Вкладки справа"
            onClick={() => {
              scroll(1);
            }}
          >
            <Icon name="right" />
          </button>
        )}
      </div>
      <button
        type="button"
        className="doc-new"
        title="Новый SQL-редактор со своей транзакцией"
        onClick={props.onNewSql}
      >
        <Icon name="plus" />
      </button>
      <button
        type="button"
        className="doc-new"
        title="Новый скрипт, скрипт из файла, импорт данных"
        onClick={(e) => {
          setMenu(menuAt(e.currentTarget));
        }}
      >
        <Icon name="down" />
      </button>
      {count > 0 && (
        <button
          type="button"
          className="doc-new doc-list"
          title="Открытые вкладки (Ctrl+E)"
          onClick={props.onList}
        >
          <Icon name="logs" />
          <span>{count}</span>
        </button>
      )}
      {tabMenu && (
        <ContextMenu
          {...tabMenu}
          items={[
            {
              label: 'Закрыть',
              hint: 'Ctrl+W',
              onClick: () => {
                onClose(tabMenu.doc.id);
              },
            },
            {
              label: 'Закрыть другие',
              disabled: docs.length < 2,
              onClick: () => {
                props.onCloseMany(docs.filter((d) => d.id !== tabMenu.doc.id));
              },
            },
            {
              label: 'Закрыть все',
              onClick: () => {
                props.onCloseMany(docs);
              },
            },
            {
              label: 'Вернуть закрытую',
              hint: 'Ctrl+Shift+T',
              divider: true,
              onClick: props.onReopen,
            },
          ]}
          onClose={() => {
            setTabMenu(undefined);
          }}
        />
      )}
      {menu && (
        <ContextMenu
          {...menu}
          items={[
            { label: 'Новый SQL-редактор', onClick: props.onNewSql },
            { label: 'Новый скрипт', onClick: props.onNewScript },
            { label: 'Открыть скрипт из файла…', onClick: props.onOpenScript },
            { label: 'Импорт данных в таблицу…', divider: true, onClick: props.onImport },
          ]}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
    </div>
  );
}
