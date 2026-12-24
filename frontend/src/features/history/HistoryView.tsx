import { EmptyState } from '../../shared/EmptyState';
import { useState } from 'react';

import { Splitter } from '../../shared/Splitter';
import { LoadError } from '../../shared/LoadError';
import { useStoredSize } from '../../shared/useStoredSize';
import { useHistory } from './useHistory';
import type { history } from '../../wailsjs/go/models';
import { VersionText } from './VersionText';

interface HistoryViewProps {
  connId: string;
  kind: string;
  name: string; // '' for a new object
  revision: string; // reload when it changes, e.g. after a compile
  partTitles: string[]; // a package has two parts, with versions of their own
  readOnly: boolean; // versions cannot be taken
  partDirty: (part: number) => boolean; // taking a version would lose edits
  onTake: (part: number, v: history.Source) => void;
}

// HistoryView lists the versions of an object kept in the database and on
// this computer, shows or compares them and gives one to the editor.
export function HistoryView(props: HistoryViewProps) {
  const { connId, kind, name, revision, partTitles, readOnly, partDirty, onTake } = props;
  const { value, error, busy, retry } = useHistory(connId, kind, name, revision);
  const [selectedId, setSelectedId] = useState<number>();
  const [width, setWidth] = useStoredSize('history.list', 420, 200, 900);

  if (!name) return <EmptyState>Объект ещё не создан</EmptyState>;
  if (error) return <LoadError error={error} busy={busy} onRetry={retry} />;
  if (!value) return <EmptyState />;
  if (!value.available && value.versions.length === 0) {
    return (
      <EmptyState>
        В базе пока нет истории версий: таблица IBE$VERSION_HISTORY появится при первой компиляции
      </EmptyState>
    );
  }
  if (value.error && value.versions.length === 0) {
    return <div className="tree-error">{value.error}</div>;
  }
  if (value.versions.length === 0) {
    return (
      <EmptyState>
        Версий нет. История привязана к имени: версии под прежним именем объекта сюда не попадают
      </EmptyState>
    );
  }

  const selected = value.versions.find((v) => v.id === selectedId) ?? value.versions[0];
  const manyParts = partTitles.length > 1;
  return (
    <div className="version-history">
      <div className="version-list" style={{ width }}>
        {value.error && (
          <div className="tree-error">
            История из базы не прочиталась, показаны версии этого компьютера: {value.error}
          </div>
        )}
        <table className="te-grid">
          <thead>
            <tr>
              <th style={{ width: 140 }}>Время</th>
              {manyParts && <th style={{ width: 80 }}>Часть</th>}
              <th>Кто</th>
              <th>Адрес</th>
              <th style={{ width: 70 }}>Байт</th>
            </tr>
          </thead>
          <tbody>
            {value.versions.map((v) => (
              <tr
                key={v.id}
                className={v === selected ? 'selected' : ''}
                onClick={() => {
                  setSelectedId(v.id);
                }}
              >
                <td className="text">{v.time}</td>
                {manyParts && <td className="text">{partTitles[v.part]}</td>}
                <td className="text" title={v.user}>
                  {v.user}
                </td>
                <td
                  className="text"
                  title={v.local ? 'В базу эта версия не записалась' : v.address}
                >
                  {v.local ? 'этот компьютер' : v.address}
                </td>
                <td className="num">{v.size}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Splitter size={width} onResize={setWidth} />
      {selected && (
        <VersionText
          connId={connId}
          kind={kind}
          name={name}
          version={selected}
          versions={value.versions.filter((v) => v.part === selected.part)}
          current={value.current[selected.part] ?? ''}
          readOnly={readOnly}
          dirty={partDirty(selected.part)}
          onTake={onTake}
        />
      )}
    </div>
  );
}
