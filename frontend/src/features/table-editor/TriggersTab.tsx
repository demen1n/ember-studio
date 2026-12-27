import { useState } from 'react';

import { Splitter } from '../../shared/Splitter';
import { useStoredSize } from '../../shared/useStoredSize';
import type { api } from '../../wailsjs/go/models';
import { DdlView } from '../object-editor/DdlView';
import { switchObject } from '../object-actions/actions';
import { useObjectActions } from '../object-actions/context';
import { EditorGrid } from './EditorGrid';
import { TriggerGroup } from './TriggerGroup';
import { Icon } from '../../shared/Icon';

interface TriggersTabProps {
  connId: string;
  list: api.TriggerRow[];
  onOpen: (kind: string, name: string) => void;
}

const gridColumns = [
  { title: 'Триггеры' },
  { title: 'Активный', width: 78 },
  { title: 'Порядок', width: 72 },
  { title: 'Описание', width: 300 },
];

const groups = [
  { title: 'Перед вставкой', phase: 'BEFORE', event: 'INSERT' },
  { title: 'После вставки', phase: 'AFTER', event: 'INSERT' },
  { title: 'Перед обновлением', phase: 'BEFORE', event: 'UPDATE' },
  { title: 'После обновления', phase: 'AFTER', event: 'UPDATE' },
  { title: 'Перед удалением', phase: 'BEFORE', event: 'DELETE' },
  { title: 'После удаления', phase: 'AFTER', event: 'DELETE' },
];

// TriggersTab lists the triggers of a table or view by the moment they fire,
// in the order they fire; a trigger on several events is in several groups.
// The source of the selected one is below, editing is in the routine editor.
export function TriggersTab({ connId, list, onOpen }: TriggersTabProps) {
  const ask = useObjectActions();
  const [selected, setSelected] = useState('');
  const [height, setHeight] = useStoredSize('te.trigger', 260, 80, 1200);
  const current = list.find((t) => t.name === selected);
  const open = (name: string) => {
    onOpen('trigger', name);
  };
  return (
    <div className="te-triggers">
      <div className="toolbar te-actions">
        <button
          type="button"
          onClick={() => {
            open('');
          }}
        >
          <Icon name="plus" />
          Триггер
        </button>
        <span className="muted">Двойной щелчок — открыть в редакторе</span>
      </div>
      <div className="te-scroll">
        <EditorGrid columns={gridColumns}>
          {groups.map((g) => (
            <TriggerGroup
              key={g.title}
              title={g.title}
              list={list
                .filter((t) => t.phase === g.phase && t.events.includes(g.event))
                .sort((a, b) => a.position - b.position || (a.name < b.name ? -1 : 1))}
              selected={selected}
              onSelect={setSelected}
              onOpen={open}
            />
          ))}
        </EditorGrid>
      </div>
      {current && (
        <>
          <Splitter size={height} onResize={setHeight} after horizontal />
          <div className="te-trigger-source" style={{ height, maxHeight: '70%' }}>
            <div className="toolbar te-actions">
              <strong>{current.name}</strong>
              <span className="muted">{current.type}</span>
              <button
                type="button"
                onClick={() => {
                  open(current.name);
                }}
              >
                Открыть в редакторе
              </button>
              <button
                type="button"
                onClick={() => {
                  ask(switchObject(connId, 'trigger', current.name, !current.active));
                }}
              >
                {current.active ? 'Отключить…' : 'Включить…'}
              </button>
            </div>
            <div className="ddl">
              <DdlView connId={connId} kind="trigger" name={current.name} />
            </div>
          </div>
        </>
      )}
    </div>
  );
}
