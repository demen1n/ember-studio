import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { ContextMenu, type MenuItem } from '../../shared/ContextMenu';
import { RelationChildren } from './RelationChildren';
import { favoriteGroup, isFavorite, type ObjectRef, type VisibleGroup } from './favorites';
import { Icon } from '../../shared/Icon';
import { kindIcon } from '../../shared/kindIcon';
import { memberGoto, type OpenObject } from '../workspace/goto';

export interface ExplorerActions {
  open: OpenObject;
  create: (kind: string) => void; // a new object from a template
  openData: (kind: string, name: string) => void;
  importData: (kind: string, name: string) => void; // load a file into a table
  runProcedure: (name: string) => void; // opens its call
  debug: (kind: string, name: string, pack?: string) => void; // a procedure or a function
  switchObject: (kind: string, name: string, on: boolean) => void; // a trigger, an index
  statistics: (kind: 'index' | 'table', name: string) => void; // '' for the database
  createScript: (kind: string, name: string) => void;
  dropScript: (kind: string, name: string) => void;
  copyName: (name: string) => void;
  refresh: () => void;
}

interface ExplorerTreeProps {
  connId: string;
  revision: number;
  groups: VisibleGroup[];
  favorites: ObjectRef[];
  onFavorite: (kind: string, name: string) => void; // adds or takes away
  filtering: boolean;
  actions: ExplorerActions;
}

interface Menu {
  x: number;
  y: number;
  kind: string;
  item?: api.ExplorerItem; // undefined for a group
  member?: api.ExplorerMember; // of the package item
}

const relationKinds = new Set(['table', 'view']);

// creatable are the kinds with a template, and the menu label.
const creatable: Record<string, string> = {
  table: 'Создать таблицу',
  view: 'Создать представление',
  procedure: 'Создать процедуру',
  function: 'Создать функцию',
  package: 'Создать пакет',
  trigger: 'Создать триггер',
  generator: 'Создать генератор',
  exception: 'Создать исключение',
  domain: 'Создать домен',
  role: 'Создать роль',
  index: 'Создать индекс',
};

export function ExplorerTree(props: ExplorerTreeProps) {
  const { connId, revision, groups, favorites, onFavorite, filtering, actions } = props;
  const [openGroups, setOpenGroups] = useState<Set<string>>(
    () => new Set([favoriteGroup, 'table']),
  );
  const [openItems, setOpenItems] = useState<Set<string>>(() => new Set());
  const [menu, setMenu] = useState<Menu>();
  const [current, setCurrent] = useState('');

  const toggle = (set: Set<string>, key: string) => {
    const next = new Set(set);
    if (!next.delete(key)) next.add(key);
    return next;
  };

  const createItem = (kind: string): MenuItem[] =>
    creatable[kind]
      ? [
          {
            label: creatable[kind],
            onClick: () => {
              actions.create(kind);
            },
          },
        ]
      : [];

  const statisticsItem = (kind: 'index' | 'table', name: string): MenuItem[] => [
    {
      label: name ? 'Пересчитать статистику…' : 'Пересчитать статистику всех…',
      onClick: () => {
        actions.statistics(kind, name);
      },
    },
  ];
  const switchItem = (kind: string, it: api.ExplorerItem): MenuItem[] =>
    it.system
      ? []
      : [
          {
            label: it.inactive ? 'Включить…' : 'Отключить…',
            onClick: () => {
              actions.switchObject(kind, it.name, it.inactive);
            },
          },
        ];

  const debugItem = (
    it: api.ExplorerItem,
    kind: string,
    name: string,
    pack?: string,
  ): MenuItem[] =>
    it.system
      ? []
      : [
          {
            label: 'Отладить',
            onClick: () => {
              actions.debug(kind, name, pack);
            },
          },
        ];

  const menuItems = (m: Menu): MenuItem[] => {
    const it = m.item;
    if (!it) {
      return [
        ...createItem(m.kind),
        ...(m.kind === 'index' ? statisticsItem('index', '') : []),
        { label: 'Обновить', onClick: actions.refresh },
      ];
    }
    const { member } = m;
    if (member) {
      return [
        ...debugItem(it, member.kind, member.name, it.name),
        {
          label: 'Открыть в пакете',
          onClick: () => {
            actions.open(m.kind, it.name, memberGoto(member.kind, member.name));
          },
        },
        {
          label: 'Скопировать имя',
          onClick: () => {
            actions.copyName(member.name);
          },
        },
      ];
    }
    return [
      ...(m.kind === 'procedure'
        ? [
            {
              label: 'Выполнить…',
              onClick: () => {
                actions.runProcedure(it.name);
              },
            },
          ]
        : []),
      ...(m.kind === 'procedure' || m.kind === 'function' ? debugItem(it, m.kind, it.name) : []),
      {
        label: 'Открыть данные',
        onClick: () => {
          actions.openData(m.kind, it.name);
        },
        disabled: !relationKinds.has(m.kind),
      },
      ...(m.kind === 'table'
        ? [
            {
              label: 'Импорт данных…',
              onClick: () => {
                actions.importData(m.kind, it.name);
              },
            },
          ]
        : []),
      ...(m.kind === 'trigger' || m.kind === 'index' ? switchItem(m.kind, it) : []),
      ...((m.kind === 'index' || m.kind === 'table') && !it.system
        ? statisticsItem(m.kind, it.name)
        : []),
      {
        label: 'Скрипт CREATE',
        onClick: () => {
          actions.createScript(m.kind, it.name);
        },
      },
      {
        label: 'Скрипт DROP',
        onClick: () => {
          actions.dropScript(m.kind, it.name);
        },
      },
      {
        label: 'Скопировать имя',
        onClick: () => {
          actions.copyName(it.name);
        },
      },
      {
        label: isFavorite(favorites, { kind: m.kind, name: it.name })
          ? 'Убрать из избранного'
          : 'Добавить в избранное',
        divider: true,
        onClick: () => {
          onFavorite(m.kind, it.name);
        },
      },
      ...createItem(m.kind),
      { label: 'Обновить', onClick: actions.refresh },
    ];
  };

  return (
    <div className="tree">
      {groups.map((g) => {
        const icon = g.kind === favoriteGroup ? 'star' : kindIcon(g.kind);
        const groupOpen = filtering ? g.items.length > 0 : openGroups.has(g.kind);
        return (
          <div key={g.kind}>
            <div
              className="tree-node tree-group"
              onClick={() => {
                setOpenGroups((s) => toggle(s, g.kind));
              }}
              onContextMenu={(e) => {
                e.preventDefault();
                setMenu({ x: e.clientX, y: e.clientY, kind: g.kind });
              }}
            >
              <span className="twisty">
                <Icon name={groupOpen ? 'down' : 'right'} size={14} />
              </span>
              {icon && <Icon name={icon} size={14} />}
              {g.title}
              <span className="tree-count">{g.items.length}</span>
            </div>
            {groupOpen && (
              <div className="tree-children">
                {g.items.map(({ kind, item: it }) => {
                  const key = `${g.kind}:${kind}:${it.name}`;
                  const members = it.members ?? [];
                  const own = g.kind === favoriteGroup ? kindIcon(kind) : undefined;
                  const expandable = relationKinds.has(kind) || members.length > 0;
                  const expanded = openItems.has(key);
                  return (
                    <div key={key}>
                      <div
                        className={`tree-node${it.inactive ? ' inactive' : ''}${it.system ? ' system' : ''}${key === current ? ' current' : ''}`}
                        onClick={() => {
                          setCurrent(key);
                          if (expandable) setOpenItems((s) => toggle(s, key));
                        }}
                        onDoubleClick={() => {
                          actions.open(kind, it.name);
                        }}
                        onContextMenu={(e) => {
                          e.preventDefault();
                          setCurrent(key);
                          setMenu({ x: e.clientX, y: e.clientY, kind, item: it });
                        }}
                      >
                        <span className="twisty">
                          {expandable && <Icon name={expanded ? 'down' : 'right'} size={14} />}
                        </span>
                        {own && <Icon name={own} size={14} />}
                        {it.name}
                        {it.detail && <span className="muted"> {it.detail}</span>}
                      </div>
                      {expanded && members.length > 0 && (
                        <div className="tree-children">
                          {members.map((m) => (
                            <div
                              key={`${m.kind}:${m.name}`}
                              className="tree-leaf"
                              title="Открыть в пакете"
                              onContextMenu={(e) => {
                                e.preventDefault();
                                setMenu({ x: e.clientX, y: e.clientY, kind, item: it, member: m });
                              }}
                              onDoubleClick={() => {
                                actions.open(kind, it.name, memberGoto(m.kind, m.name));
                              }}
                            >
                              {m.name}{' '}
                              <span className="muted">
                                {m.kind === 'procedure' ? 'процедура' : 'функция'}
                                {m.private && ', только в теле'}
                              </span>
                            </div>
                          ))}
                        </div>
                      )}
                      {expanded && relationKinds.has(kind) && (
                        <RelationChildren
                          connId={connId}
                          revision={revision}
                          kind={kind}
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
