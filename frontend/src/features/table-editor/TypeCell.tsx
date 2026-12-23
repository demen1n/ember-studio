import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import { type Column, typeText } from './model';
import { typedType } from './typeInput';

interface TypeCellProps {
  c: Column;
  info: api.TableEditorInfo;
  onChange: (p: Partial<Column>) => void;
}

// TypeCell edits a type as text. What is typed becomes the type when the
// cell is left; what is not a type is marked and then forgotten.
export function TypeCell({ c, info, onChange }: TypeCellProps) {
  const [typed, setTyped] = useState<string>();
  const shown = typeText(c);
  const next = typed === undefined ? undefined : typedType(typed, c, info);
  const bad = typed !== undefined && typed.trim() !== '' && !next;
  const commit = () => {
    // The text left as it was would take the column off its domain.
    if (next && typed !== shown) onChange(next);
    setTyped(undefined);
  };
  return (
    <input
      className={bad ? 'bad' : ''}
      value={typed ?? shown}
      disabled={c.computed !== ''}
      spellCheck={false}
      title={bad ? 'Нет такого типа и домена: останется прежний' : shown}
      onChange={(e) => {
        setTyped(e.target.value);
      }}
      onBlur={commit}
      onKeyDown={(e) => {
        if (e.key === 'Enter') commit();
        if (e.key === 'Escape' && typed !== undefined) {
          e.stopPropagation();
          setTyped(undefined);
        }
      }}
    />
  );
}
