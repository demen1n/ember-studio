import { type KeyboardEvent, type ReactNode, useEffect, useRef, useState } from 'react';

import { Icon } from '../../shared/Icon';
import { kindIcon } from '../../shared/kindIcon';
import type { Entry } from './rank';

interface PickBoxProps<T extends Entry> {
  label: string;
  placeholder: string;
  text: string;
  onText: (text: string) => void;
  entries: T[]; // those that fit the text
  empty: string; // in place of entries
  first?: number; // the entry chosen before anything is typed
  tail?: (e: T) => ReactNode; // at the right end of an entry
  onClose: () => void;
}

// PickBox is a field with a list under it: the arrows choose, Enter runs.
export function PickBox<T extends Entry>(props: PickBoxProps<T>) {
  const { label, placeholder, text, onText, entries, empty, first = 0, tail, onClose } = props;
  const [picked, setPicked] = useState(first);
  const chosen = Math.min(picked, Math.max(entries.length - 1, 0)); // the list may get shorter
  const row = useRef<HTMLLIElement>(null);
  useEffect(() => {
    row.current?.scrollIntoView({ block: 'nearest' });
  }, [chosen]);

  const pick = (e: Entry | undefined) => {
    if (!e) return;
    onClose();
    e.run();
  };
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'ArrowDown') setPicked(Math.min(chosen + 1, Math.max(entries.length - 1, 0)));
    else if (e.key === 'ArrowUp') setPicked(Math.max(chosen - 1, 0));
    else if (e.key === 'Enter') pick(entries[chosen]);
    else if (e.key === 'Escape') onClose();
    // The field is all there is to focus: Tab stays in it.
    else if (e.key !== 'Tab') return;
    e.preventDefault();
    e.stopPropagation();
  };

  return (
    <div
      className="modal-backdrop palette-backdrop"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="modal palette" role="dialog" aria-label={label}>
        <input
          autoFocus
          spellCheck={false}
          role="combobox"
          aria-expanded
          aria-controls="palette-list"
          placeholder={placeholder}
          value={text}
          onChange={(e) => {
            onText(e.target.value);
            setPicked(0);
          }}
          onKeyDown={onKeyDown}
        />
        <ul
          id="palette-list"
          role="listbox"
          onMouseDown={(e) => {
            e.preventDefault(); // the focus stays in the field
          }}
        >
          {entries.map((e, i) => {
            const icon = e.glyph ?? (e.icon === undefined ? undefined : kindIcon(e.icon));
            return (
              <li
                key={e.key}
                ref={i === chosen ? row : undefined}
                role="option"
                aria-selected={i === chosen}
                className={i === chosen ? 'selected' : undefined}
                onClick={() => {
                  pick(e);
                }}
              >
                {icon && <Icon name={icon} size={14} />}
                <span className="palette-label">{e.label}</span>
                <span className="muted palette-detail">{e.detail}</span>
                <span className="grow" />
                {e.hint && <span className="muted">{e.hint}</span>}
                {tail?.(e)}
              </li>
            );
          })}
          {entries.length === 0 && <li className="muted">{empty}</li>}
        </ul>
      </div>
    </div>
  );
}
