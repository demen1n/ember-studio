import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { Icon } from '../../shared/Icon';

interface TriggerGroupProps {
  title: string;
  list: api.TriggerRow[];
  selected: string;
  onSelect: (name: string) => void;
  onOpen: (name: string) => void;
}

// TriggerGroup is a header row that folds and the triggers under it.
export function TriggerGroup({ title, list, selected, onSelect, onOpen }: TriggerGroupProps) {
  const [open, setOpen] = useState(true);
  const empty = list.length === 0;
  return (
    <>
      <tr
        className={`group${empty ? ' none' : ''}`}
        onClick={() => {
          setOpen(!open);
        }}
      >
        <td colSpan={4}>
          <span className="twisty">
            {!empty && <Icon name={open ? 'down' : 'right'} size={14} />}
          </span>
          {title}
          {!empty && <span className="muted"> ({list.length})</span>}
        </td>
      </tr>
      {open &&
        list.map((t) => (
          <tr
            key={t.name}
            className={`item${t.name === selected ? ' selected' : ''}`}
            onClick={() => {
              onSelect(t.name);
            }}
            onDoubleClick={() => {
              onOpen(t.name);
            }}
          >
            <td className="text" title={`${t.name}: ${t.type}`}>
              {t.name}
            </td>
            <td className="center">
              <input type="checkbox" checked={t.active} disabled />
            </td>
            <td className="num">{t.position}</td>
            <td className="text" title={t.description}>
              {t.description}
            </td>
          </tr>
        ))}
    </>
  );
}
