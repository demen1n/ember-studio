import Editor from '@monaco-editor/react';
import { useState } from 'react';

import { useCodeFontOptions } from '../../app/fonts';
import { useMonacoTheme } from '../../app/theme';
import { DiffView } from '../../shared/DiffView';
import type { history } from '../../wailsjs/go/models';
import { useVersionText } from './useHistory';

interface VersionTextProps {
  connId: string;
  version: history.Version;
  others: history.Version[]; // of the same part, the newest first
  current: string; // the source on the server
}

const options = {
  readOnly: true,
  minimap: { enabled: false },
  automaticLayout: true,
};

// What to compare a version with: nothing, the server, the version before
// it, or the one with this id.
type Against = 'none' | 'server' | 'previous' | number;

// VersionText shows a version, or its difference from another one: the
// older text is on the left.
export function VersionText({ connId, version, others, current }: VersionTextProps) {
  const theme = useMonacoTheme();
  const font = useCodeFontOptions();
  const [against, setAgainst] = useState<Against>('server');

  const previous = others.find((v) => v.id < version.id);
  const other = against === 'previous' ? previous : others.find((v) => v.id === against);
  // The chosen version may be the one selected in the list now, or missing.
  const mode = against === 'none' || against === 'server' ? against : other ? 'version' : 'none';
  const text = useVersionText(connId, version.id);
  const otherText = useVersionText(connId, mode === 'version' ? other?.id : undefined);

  const error = text.error || otherText.error;
  const ready = !!text.value && (mode !== 'version' || !!otherText.value);
  const own = text.value?.sql ?? '';
  const title = `Версия от ${version.time}`;
  const otherFirst = !!other && other.id < version.id;
  const otherSide = {
    title: mode === 'server' ? 'На сервере' : `Версия от ${other?.time ?? ''}`,
    sql: mode === 'server' ? current : (otherText.value?.sql ?? ''),
  };
  const ownSide = { title, sql: own };
  const [left, right] =
    otherFirst && mode === 'version' ? [otherSide, ownSide] : [ownSide, otherSide];

  return (
    <div className="version-text">
      <div className="te-actions">
        <label>
          Сравнить{' '}
          <select
            value={mode === 'version' || against === 'previous' ? String(against) : mode}
            onChange={(e) => {
              const v = e.target.value;
              setAgainst(v === 'none' || v === 'server' || v === 'previous' ? v : Number(v));
            }}
          >
            <option value="none">не сравнивать</option>
            <option value="server">с текущей на сервере</option>
            <option value="previous">с предыдущей версией</option>
            {others.map((v) => (
              <option key={v.id} value={v.id}>
                с версией от {v.time}
              </option>
            ))}
          </select>
        </label>
        {against === 'previous' && !previous && (
          <span className="muted">это самая ранняя версия</span>
        )}
        {text.value?.charset && <span className="muted">{text.value.charset}</span>}
        {ready && own === '' && <span className="muted">текст пуст</span>}
      </div>
      {error && <div className="tree-error">{error}</div>}
      {!error && !ready && <div className="empty muted">загрузка…</div>}
      {!error && ready && mode === 'none' && (
        <div className="text">
          <Editor language="sql" theme={theme} value={own} options={{ ...options, ...font }} />
        </div>
      )}
      {!error && ready && mode !== 'none' && (
        <>
          <div className="diff-labels muted">
            <span>{left.title}</span>
            <span>{right.title}</span>
          </div>
          <div className="text">
            <DiffView original={left.sql} modified={right.sql} />
          </div>
        </>
      )}
    </div>
  );
}
