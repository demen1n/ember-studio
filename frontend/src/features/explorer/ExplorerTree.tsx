import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { ContextMenu, type MenuItem } from './ContextMenu';
import { RelationChildren } from './RelationChildren';
import type { VisibleGroup } from './useExplorer';

export interface ExplorerActions {
  open: (kind: string, name: string) => void;
  openData: (kind: string, name: string) => void;
  createScript: (kind: string, name: string) => void;
  dropScript: (kind: string, name: string) => void;
  copyName: (name: string) => void;
  refresh: () => void;
}

interface ExplorerTreeProps {
  connId: string;
  revision: number;
  groups: VisibleGroup[];
  filtering: boolean;
  actions: ExplorerActions;
}

interface Menu {
  x: number;
  y: number;
  kind: string;
  item: api.ExplorerItem;
}

const relationKinds = new Set(['table', 'view']);

export function ExplorerTree({ connId, revision, groups, filtering, actions }: ExplorerTreeProps) {
  const [openGroups, setOpenGroups] = useState<Set<string>>(() => new Set(['table']));
  const [openItems, setOpenItems] = useState<Set<string>>(() => new Set());
  const [menu, setMenu] = useState<Menu>();

  const toggle = (set: Set<string>, key: string) => {
    const next = new Set(set);
    if (!next.delete(key)) next.add(key);
    return next;
  };

  const menuItems = (m: Menu): MenuItem[] => [
    {
      label: 'Открыть данные',
      onClick: () => {
        actions.openData(m.kind, m.item.name);
      },
      disabled: !relationKinds.has(m.kind),
    },
    {
      label: 'Скрипт CREATE',
      onClick: () => {
        actions.createScript(m.kind, m.item.name);
      },
    },
    {
      label: 'Скрипт DROP',
      onClick: () => {
        actions.dropScript(m.kind, m.item.name);
      },
    },
    {
      label: 'Скопировать имя',
      onClick: () => {
        actions.copyName(m.item.name);
      },
    },
    { label: 'Обновить', onClick: actions.refresh },
  ];

  return (
    <div className="tree">
      {groups.map((g) => {
        const groupOpen = filtering ? g.items.length > 0 : openGroups.has(g.kind);
        return (
          <div key={g.kind}>
            <div
              className="tree-node tree-group"
              onClick={() => {
                setOpenGroups((s) => toggle(s, g.kind));
              }}
            >
              <span className="twisty">{groupOpen ? '▾' : '▸'}</span>
              {g.title} <span className="muted">({g.items.length})</span>
            </div>
            {groupOpen && (
              <div className="tree-children">
                {g.items.map((it) => {
                  const key = `${g.kind}:${it.name}`;
                  const expandable = relationKinds.has(g.kind);
                  const expanded = openItems.has(key);
                  return (
                    <div key={key}>
                      <div
                        className={`tree-node${it.inactive ? ' inactive' : ''}${it.system ? ' system' : ''}`}
                        onClick={() => {
                          if (expandable) setOpenItems((s) => toggle(s, key));
                        }}
                        onDoubleClick={() => {
                          actions.open(g.kind, it.name);
                        }}
                        onContextMenu={(e) => {
                          e.preventDefault();
                          setMenu({ x: e.clientX, y: e.clientY, kind: g.kind, item: it });
                        }}
                      >
                        <span className="twisty">{expandable ? (expanded ? '▾' : '▸') : ' '}</span>
                        {it.name}
                        {it.detail && <span className="muted"> {it.detail}</span>}
                      </div>
                      {expanded && (
                        <RelationChildren
                          connId={connId}
                          revision={revision}
                          kind={g.kind}
                          name={it.name}
                          onOpen={actions.open}
                        />
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        );
      })}
      {menu && (
        <ContextMenu
          x={menu.x}
          y={menu.y}
          items={menuItems(menu)}
          onClose={() => {
            setMenu(undefined);
          }}
        />
      )}
    </div>
  );
}
