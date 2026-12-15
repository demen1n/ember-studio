import { DiffEditor } from '@monaco-editor/react';
import { useState } from 'react';

import { OpenScriptFile } from '../../wailsjs/go/api/App';
import type { api, compare } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { useMonacoTheme } from '../../app/theme';
import { formatMs } from '../import/model';
import { CompareOptionsBar } from './CompareOptionsBar';
import {
  type CompareOptions,
  defaultCompareOptions,
  type ScriptSource,
  type Status,
  statusTitles,
  useCompare,
} from './useCompare';

interface CompareViewProps {
  connId: string; // the source
  connections: api.Connection[]; // open ones, the choice of target
  onOpenScript: (connId: string, title: string, text: string) => void; // in the target
}

const statuses: Status[] = ['source', 'target', 'differs', 'same'];

const itemKey = (it: compare.Item) => `${it.kind}\u0000${it.name}`;

// CompareView compares the structure of this database (the source) with
// another open one (the target): a report by object and the DDL of both. A
// script file can be the source instead; then this database can be the target.
export function CompareView({ connId, connections, onOpenScript }: CompareViewProps) {
  const monacoTheme = useMonacoTheme();
  const [file, setFile] = useState<ScriptSource>();
  const targets = file ? connections : connections.filter((c) => c.id !== connId);
  const [targetId, setTargetId] = useState('');
  const target =
    targets.find((c) => c.id === targetId) ?? targets.find((c) => c.id === connId) ?? targets[0];
  const [options, setOptions] = useState<CompareOptions>(defaultCompareOptions);
  const [shown, setShown] = useState<Set<Status>>(new Set(['source', 'target', 'differs']));
  const [selected, setSelected] = useState('');
  const c = useCompare(connId, file);
  const source = connections.find((x) => x.id === connId);
  const sourceName = file?.name ?? source?.name ?? '';
  const [made, setMade] = useState<api.SyncScript>();

  const chooseSource = (f?: ScriptSource) => {
    setFile(f);
    setMade(undefined);
    setSelected('');
    c.reset();
  };
  const openFile = () => {
    OpenScriptFile().then(
      (f: api.ScriptFile | null) => {
        if (f) chooseSource({ name: f.name, text: f.text });
      },
      (e: unknown) => {
        c.setError(errorText(e));
      },
    );
  };

  const makeScript = async () => {
    if (!target) return;
    const s = await c.script(target.id, options);
    setMade(s);
    if (s && s.statements > 0) onOpenScript(target.id, `синхронизация из ${sourceName}`, s.text);
  };

  const items = c.report?.items ?? [];
  const counts = new Map<string, number>();
  for (const it of items) counts.set(it.status, (counts.get(it.status) ?? 0) + 1);
  const visible = items.filter((it) => shown.has(it.status as Status));
  const current = items.find((it) => itemKey(it) === selected);

  const toggle = (s: Status) => {
    setShown((prev) => {
      const next = new Set(prev);
      if (!next.delete(s)) next.add(s);
      return next;
    });
  };

  return (
    <div className="compare-view">
      <div className="import-step">
        <span>
          Источник: <strong>{sourceName}</strong>
        </span>
        <button
          type="button"
          disabled={c.running}
          title="Сравнить со скриптом, который создаёт базу"
          onClick={openFile}
        >
          Скрипт из файла…
        </button>
        {file && (
          <button
            type="button"
            disabled={c.running}
            onClick={() => {
              chooseSource();
            }}
          >
            Вернуть {source?.name}
          </button>
        )}
        <label>
          цель{' '}
          <select
            value={target?.id ?? ''}
            onChange={(e) => {
              setTargetId(e.target.value);
            }}
          >
            {targets.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name}
              </option>
            ))}
          </select>
        </label>
        {c.running ? (
          <button type="button" onClick={c.cancel}>
            Прервать
          </button>
        ) : (
          <button
            type="button"
            className="primary"
            disabled={!target || options.kinds.length === 0}
            onClick={() => {
              if (target) c.run(target.id, options);
            }}
          >
            Сравнить
          </button>
        )}
        {!c.running && (
          <button
            type="button"
            disabled={!target || options.kinds.length === 0}
            title="Скрипт, который приводит цель к источнику, откроется во вкладке цели; сам он не выполняется"
            onClick={() => {
              void makeScript();
            }}
          >
            Скрипт синхронизации
          </button>
        )}
        {c.running && (
          <span className="muted">
            {file ? 'выполняю скрипт во временной базе…' : 'читаю метаданные обеих баз…'}
          </span>
        )}
        {!c.running && c.report && (
          <span className="muted">
            объектов: {items.length}, {formatMs(c.took)}
          </span>
        )}
      </div>
      {file && target && (
        <div className={target.env === 'prod' ? 'warn-banner' : 'info-banner'}>
          Скрипт выполнится во временной базе: она создаётся на сервере {target.name} рядом с его
          базой и удаляется после чтения метаданных. Сама база {target.name} не меняется.
          {target.env === 'prod' && ' Это рабочий сервер.'}
        </div>
      )}
      {c.report && c.report.skipped > 0 && (
        <div className="info-banner">
          Операторов скрипта пропущено: {c.report.skipped} — данные, пользователи и другое, что не
          относится к структуре базы.
        </div>
      )}
      {c.report && c.report.warning !== '' && <div className="warn-banner">{c.report.warning}</div>}
      {made && made.warning !== '' && <div className="warn-banner">{made.warning}</div>}
      {targets.length === 0 && (
        <div className="warn-banner">Откройте второе подключение: с ним и будет сравнение.</div>
      )}
      <CompareOptionsBar options={options} onChange={setOptions} />
      {c.error !== '' && <div className="error-banner">{c.error}</div>}
      {made && !c.running && <ScriptSummary s={made} target={target?.name ?? ''} />}
      {c.report && (
        <div className="import-step">
          {statuses.map((s) => (
            <label key={s} className={`compare-status status-${s}`}>
              <input
                type="checkbox"
                checked={shown.has(s)}
                onChange={() => {
                  toggle(s);
                }}
              />{' '}
              {statusTitles[s]}: {counts.get(s) ?? 0}
            </label>
          ))}
        </div>
      )}
      <div className="compare-body">
        <div className="compare-list">
          {visible.map((it) => (
            <div
              key={itemKey(it)}
              className={`compare-item${itemKey(it) === selected ? ' active' : ''}`}
              onClick={() => {
                setSelected(itemKey(it));
              }}
            >
              <span
                className={`compare-mark status-${it.status}`}
                title={statusTitles[it.status as Status]}
              >
                {{ source: '+', target: '−', differs: '≠', same: '=' }[it.status as Status]}
              </span>
              <span className="doc-icon">{it.kind}</span>
              {it.name}
              {it.details.length > 0 && (
                <div className="compare-details muted">{it.details.join(', ')}</div>
              )}
            </div>
          ))}
          {c.report && visible.length === 0 && <div className="empty muted">Нет объектов</div>}
        </div>
        <div className="compare-diff">
          {current && current.status !== 'same' ? (
            <>
              <div className="diff-labels muted">
                <span>Цель — {target?.name}</span>
                <span>Источник — {sourceName}</span>
              </div>
              <div className="compare-editor">
                <DiffEditor
                  language="sql"
                  theme={monacoTheme}
                  original={current.target}
                  modified={current.source}
                  options={{
                    readOnly: true,
                    renderSideBySide: true,
                    minimap: { enabled: false },
                    automaticLayout: true,
                  }}
                />
              </div>
            </>
          ) : (
            <div className="empty muted">
              {current ? 'Объект в обеих базах одинаковый' : 'Выберите объект из списка'}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

// ScriptSummary tells what the last sync script holds and leaves out.
function ScriptSummary({ s, target }: { s: api.SyncScript; target: string }) {
  return (
    <div className={s.blocked.length > 0 ? 'warn-banner' : 'info-banner'}>
      {s.statements === 0
        ? 'Скрипт пуст: по выбранным видам объектов цель уже совпадает с источником.'
        : `Скрипт открыт в подключении ${target}: операторов ${String(s.statements)}, опасных ${String(s.dangerous)}.`}
      {s.blocked.length > 0
        ? ` Не выполняется: ${String(s.blocked.length)} — причины в начале скрипта.`
        : ''}
    </div>
  );
}
