import { EmptyState } from '../../shared/EmptyState';
import Editor from '@monaco-editor/react';
import { useState } from 'react';

import { useCodeFontOptions } from '../../app/fonts';
import { useMonacoTheme } from '../../app/theme';
import { useObjectMarks } from '../../monaco/useObjectMarks';
import { LoadError } from '../../shared/LoadError';
import { DiffView } from '../../shared/DiffView';
import type { history } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { TakeVersion } from '../../wailsjs/go/api/App';
import { useVersionText } from './useHistory';

interface VersionTextProps {
  connId: string;
  kind: string;
  name: string;
  version: history.Version;
  versions: history.Version[]; // of the same part, the newest first
  current: string; // the source on the server
  readOnly: boolean;
  dirty: boolean; // the editor has changes that taking a version would lose
  onTake: (part: number, v: history.Source) => void;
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
// older text is on the left. The order is that of the list: IDs of the
// database and of this computer do not compare.
export function VersionText(props: VersionTextProps) {
  const { connId, kind, name, version, versions, current, readOnly, dirty, onTake } = props;
  const theme = useMonacoTheme();
  const font = useCodeFontOptions();
  const [against, setAgainst] = useState<Against>('server');

  const [confirming, setConfirming] = useState<number>(); // the version to take over edits
  const [takeError, setTakeError] = useState<{ id: number; text: string }>();

  const others = versions.filter((v) => v !== version);
  const place = versions.indexOf(version);
  const previous = versions[place + 1];
  const other = against === 'previous' ? previous : others.find((v) => v.id === against);
  // The chosen version may be the one selected in the list now, or missing.
  const mode = against === 'none' || against === 'server' ? against : other ? 'version' : 'none';
  const mark = useObjectMarks(connId);
  const text = useVersionText(connId, version.id);
  const otherText = useVersionText(connId, mode === 'version' ? other?.id : undefined);

  const error = text.error || otherText.error;
  const ready = !!text.value && (mode !== 'version' || !!otherText.value);
  const own = text.value?.sql ?? '';
  const title = `Версия от ${version.time}`;
  const otherFirst = !!other && versions.indexOf(other) > place;
  const otherSide = {
    title: mode === 'server' ? 'На сервере' : `Версия от ${other?.time ?? ''}`,
    sql: mode === 'server' ? current : (otherText.value?.sql ?? ''),
  };
  const ownSide = { title, sql: own };
  const [left, right] =
    otherFirst && mode === 'version' ? [otherSide, ownSide] : [ownSide, otherSide];

  const take = () => {
    setConfirming(undefined);
    setTakeError(undefined);
    TakeVersion(connId, kind, name, version.part, version.id).then(
      (v) => {
        onTake(version.part, v);
      },
      (e: unknown) => {
        setTakeError({ id: version.id, text: errorText(e) });
      },
    );
  };

  return (
    <div className="version-text">
      <div className="toolbar te-actions">
        <label>
          Сравнить{' '}
          <select
            value={mode === 'version' || against === 'previous' ? String(against) : mode}
            onChange={(e) => {
              const v = e.target.value;
              setAgainst(v === 'none' || v === 'server' || v === 'previous' ? v : Number(v));
            }}
          >
            <option value="none">Не сравнивать</option>
            <option value="server">С текущей на сервере</option>
            <option value="previous">С предыдущей версией</option>
            {others.map((v) => (
              <option key={v.id} value={v.id}>
                с версией от {v.time}
              </option>
            ))}
          </select>
        </label>
        {against === 'previous' && !previous && (
          <span className="muted">Это самая ранняя версия</span>
        )}
        {text.value?.charset && <span className="muted">{text.value.charset}</span>}
        {ready && own === '' && <span className="muted">Текст пуст</span>}
        {!readOnly && (
          <button
            type="button"
            disabled={!ready || own === ''}
            title="Текст версии — в редактор, дальше обычная компиляция"
            onClick={() => {
              if (dirty) setConfirming(version.id);
              else take();
            }}
          >
            Взять эту версию
          </button>
        )}
      </div>
      {confirming === version.id && (
        <div className="warn-banner">
          В редакторе есть нескомпилированные изменения, текст версии их заменит.{' '}
          <button type="button" onClick={take}>
            Заменить
          </button>{' '}
          <button
            type="button"
            onClick={() => {
              setConfirming(undefined);
            }}
          >
            Отмена
          </button>
        </div>
      )}
      {takeError?.id === version.id && <div className="tree-error">{takeError.text}</div>}
      {error && (
        <LoadError
          error={error}
          busy={text.busy || otherText.busy}
          onRetry={() => {
            if (text.error) text.retry();
            if (otherText.error) otherText.retry();
          }}
        />
      )}
      {!error && !ready && <EmptyState />}
      {!error && ready && mode === 'none' && (
        <div className="text">
          <Editor
            language="sql"
            theme={theme}
            value={own}
            onMount={mark}
            options={{ ...options, ...font }}
          />
        </div>
      )}
      {!error && ready && mode !== 'none' && (
        <>
          <div className="diff-labels muted">
            <span>{left.title}</span>
            <span>{right.title}</span>
          </div>
          <div className="text">
            <DiffView original={left.sql} modified={right.sql} connId={connId} />
          </div>
        </>
      )}
    </div>
  );
}
