import { useState } from 'react';

import { Icon } from '../../shared/Icon';
import { PickBox } from '../palette/PickBox';
import { best } from '../palette/rank';
import { type Loss, lossText } from './tabState';
import type { TabEntry } from './tabEntries';
import type { Doc } from './useDocs';

interface TabListProps {
  list: { tabs: TabEntry[]; activeKey?: string; close: () => void };
  losses: (d: Doc) => Loss[];
  onCloseTab: (id: string) => void;
}

// TabList finds an open tab by its name or, a query, by its text. The tab
// shown before is chosen at once: Enter goes back to it.
export function TabList({ list, losses, onCloseTab }: TabListProps) {
  const { tabs: entries, activeKey, close } = list;
  const [text, setText] = useState('');
  const tail = ({ doc }: TabEntry) => {
    const lost = losses(doc);
    return (
      <>
        {lost.map((l) => (
          <span
            key={l}
            className={`doc-mark ${l}`}
            role="img"
            title={lossText[l]}
            aria-label={lossText[l]}
          />
        ))}
        {/* One of several queries closes in its editor: they share a transaction. */}
        {!(doc.type === 'sql' && doc.tabs.length > 1) && (
          <button
            type="button"
            className="palette-close"
            title="Закрыть вкладку"
            onClick={(e) => {
              e.stopPropagation();
              if (lost.length > 0) close(); // a question comes
              onCloseTab(doc.id);
            }}
          >
            <Icon name="close" size={14} />
          </button>
        )}
      </>
    );
  };
  return (
    <PickBox
      label="Открытые вкладки"
      placeholder="Имя вкладки или текст запроса"
      text={text}
      onText={setText}
      entries={best(entries, text, entries.length)}
      empty={entries.length === 0 ? 'Открытых вкладок нет' : 'Ничего не найдено'}
      first={entries[0]?.key === activeKey ? 1 : 0}
      tail={tail}
      onClose={close}
    />
  );
}
