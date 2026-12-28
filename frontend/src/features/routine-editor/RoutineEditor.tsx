import { LoadError } from '../../shared/LoadError';
import { Tabs } from '../../shared/Tabs';
import { EmptyState } from '../../shared/EmptyState';
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';

import { clearMarkers, markError } from '../sql-editor/markers';
import { type CodeEditor, SqlEditor } from '../sql-editor/SqlEditor';
import { useRunKeys } from '../sql-editor/useRunKeys';
import type { Goto, RoutineEdit } from '../workspace/useDocs';
import { CompileDialog } from './CompileDialog';
import { GrantsView } from '../object-editor/GrantsView';
import { ViewDetails } from '../object-editor/ViewDetails';
import { DepsView } from '../object-editor/DepsView';
import { HistoryView } from '../history/HistoryView';
import { TriggerFormView } from './TriggerFormView';
import { routineText } from './source';
import { TriggerViewSwitch } from './TriggerViewSwitch';
import { type RoutineEvents, useRoutine } from './useRoutine';

interface RoutineEditorProps {
  connId: string;
  docId: string;
  kind: string;
  name: string; // '' for a new object
  goto?: Goto; // a place to show, e.g. a search hit
  onOpenObject: (kind: string, name: string) => void;
  onRunProcedure: (name: string) => void;
  onDebug: (kind: string, name: string) => void;
  edit?: RoutineEdit; // to start with, not compiled yet
  onEdit: (docId: string, edit: RoutineEdit | undefined) => void;
  onRenamed: (name: string) => void;
  onDirty: (dirty: boolean) => void;
}

const noop = () => undefined;
const depsTab = -1;
const grantsTab = -3;
const historyTab = -2;
const fieldsTab = -4; // of a view
const triggersTab = -5;

// RoutineEditor edits and compiles a procedure, function, package, view or trigger.
export function RoutineEditor(props: RoutineEditorProps) {
  const { connId, docId, kind, name, goto, onOpenObject, onRunProcedure, onRenamed, onDirty } =
    props;
  const [tab, setTab] = useState(0);
  const root = useRef<HTMLDivElement>(null);
  const editors = useRef<CodeEditor[]>([]);
  const events = useMemo<RoutineEvents>(
    () => ({
      onRenamed,
      onCompiled: () => {
        editors.current.forEach(clearMarkers);
      },
      // Put a compile error on its line, in its part.
      onError: (e) => {
        editors.current.forEach(clearMarkers);
        setTab(e.part);
        const ed = editors.current[e.part];
        if (ed && e.offset >= 0) {
          markError(ed, e.offset, e.message);
          requestAnimationFrame(() => {
            ed.focus();
          });
        }
      },
    }),
    [onRenamed],
  );
  const [edit] = useState(props.edit); // later ones come from here
  const r = useRoutine(connId, kind, name, events, edit);

  // Layout effects: they change the workspace on every key, and what an
  // ordinary effect changes waits for a pause in typing. React takes 50 keys
  // without one for an endless loop and stops the editor.
  useLayoutEffect(() => {
    onDirty(r.dirty);
  }, [r.dirty, onDirty]);
  const { onEdit } = props;
  const { edited } = r;
  useLayoutEffect(() => {
    if (edited !== 'loading') onEdit(docId, edited);
  }, [docId, edited, onEdit]);

  // Show the place asked for once the part is loaded and its editor mounted.
  const loaded = !!r.base;
  useEffect(() => {
    if (!goto || !loaded) return;
    let tries = 0;
    const show = () => {
      if (tries === 0) setTab(goto.part);
      const ed = editors.current[goto.part];
      if (!ed) {
        if (++tries < 20) frame = requestAnimationFrame(show);
        return;
      }
      revealHit(ed, goto);
    };
    let frame = requestAnimationFrame(show);
    return () => {
      cancelAnimationFrame(frame);
    };
  }, [goto, loaded]);

  // The server runs its own version, not the text on the screen.
  const { base: saved, dirty, warn } = r;
  const runnable = kind === 'procedure';
  const onServer = useCallback(
    (run: (name: string) => void) => {
      if (!saved) return;
      if (dirty || !saved.name) {
        warn('Сначала скомпилируйте: на сервере ещё нет этого текста');
        return;
      }
      run(saved.name);
    },
    [saved, dirty, warn],
  );
  const runProcedure = useCallback(() => {
    onServer(onRunProcedure);
  }, [onServer, onRunProcedure]);
  useRunKeys(root, runnable && !r.review, runProcedure, noop);

  if (r.loadError) {
    return (
      <>
        <LoadError error={r.loadError} onRetry={r.retry} />
        {edit && (
          <label className="routine-lost">
            Ваш текст, который ещё не скомпилирован:
            <textarea className="mono" readOnly value={edit.parts.join('\n\n')} />
          </label>
        )}
      </>
    );
  }
  const base = r.base;
  if (!base) return <EmptyState />;

  return (
    <div className="routine-editor" ref={root}>
      <div className="toolbar routine-toolbar">
        {base.readOnly ? (
          <span className="muted">Только просмотр</span>
        ) : (
          <button
            type="button"
            className="primary"
            disabled={r.busy}
            onClick={r.startCompile}
            title="Ctrl+F9"
          >
            Компилировать
          </button>
        )}
        {runnable && (
          <button type="button" disabled={r.busy} onClick={runProcedure} title="F9">
            Выполнить…
          </button>
        )}
        {(runnable || kind === 'function') && (
          <button
            type="button"
            disabled={r.busy}
            title="Пройти по шагам"
            onClick={() => {
              onServer((n) => {
                props.onDebug(kind, n);
              });
            }}
          >
            Отладить
          </button>
        )}
        {base.trigger && (
          <TriggerViewSwitch view={r.view} disabled={r.busy} onChange={r.switchView} />
        )}
        <strong>{base.name || `новый объект (${kind})`}</strong>
        {r.dirty && <span className="muted">Изменён</span>}
        {r.status && (
          <span className={`status-${r.status.kind}`} title={r.status.text}>
            {r.status.text}
          </span>
        )}
      </div>
      {r.form && (
        <TriggerFormView
          connId={connId}
          form={r.form}
          isNew={!base.name}
          readOnly={base.readOnly}
          onChange={r.setForm}
        />
      )}
      <Tabs
        label="Разделы объекта"
        items={[
          ...base.parts.map((p, i) => ({
            id: i,
            label: base.trigger && !r.form ? 'Триггер' : p.title,
          })),
          ...(kind === 'view'
            ? [
                { id: fieldsTab, label: 'Поля' },
                { id: triggersTab, label: 'Триггеры' },
              ]
            : []),
          { id: depsTab, label: 'Зависимости' },
          ...(kind === 'trigger' ? [] : [{ id: grantsTab, label: 'Права' }]),
          { id: historyTab, label: 'История' },
        ]}
        active={tab}
        onChange={setTab}
      />
      <div className="routine-body">
        {base.parts.map((p, i) => (
          <div key={p.title} className="routine-part" hidden={tab !== i}>
            <SqlEditor
              path={`${connId}/${docId}/${String(i)}.sql`}
              connId={connId}
              value={r.parts[i] ?? ''}
              readOnly={base.readOnly}
              onChange={(v) => {
                r.setPart(i, v);
              }}
              onRun={runnable ? runProcedure : undefined}
              onCompile={r.startCompile}
              onOpenObject={onOpenObject}
              onMount={(ed) => {
                editors.current[i] = ed;
              }}
            />
          </div>
        ))}
        {(tab === fieldsTab || tab === triggersTab) && (
          <ViewDetails
            connId={connId}
            name={base.name}
            revision={base.stamp}
            show={tab === fieldsTab ? 'fields' : 'triggers'}
            onOpen={onOpenObject}
          />
        )}
        {tab === grantsTab && <GrantsView connId={connId} kind={kind} name={base.name} />}
        {tab === depsTab && (
          <DepsView
            connId={connId}
            kind={kind}
            name={base.name}
            revision={base.stamp}
            onOpen={onOpenObject}
          />
        )}
        {tab === historyTab && (
          <HistoryView
            key={base.name}
            connId={connId}
            kind={kind}
            name={base.name}
            revision={`${base.stamp}/${String(r.compiles)}`}
            readOnly={base.readOnly}
            partDirty={r.partDirty}
            onTake={(part, v) => {
              r.takeVersion(part, v);
              setTab(part);
            }}
            partTitles={base.parts.map((p) => p.title)}
          />
        )}
      </div>
      {r.review && (
        <CompileDialog
          connId={connId}
          review={r.review}
          edited={routineText({ parts: r.parts, form: r.form })}
          view={r.view}
          onCompile={r.compile}
          onTakeServer={r.takeServer}
          onCancel={r.cancelReview}
        />
      )}
    </div>
  );
}

// revealHit selects a hit in the editor. The source of the hit ends the
// editor text: its line n is n + editor lines - source lines.
function revealHit(ed: CodeEditor, g: Goto) {
  const model = ed.getModel();
  if (!model) return;
  const line = Math.min(model.getLineCount(), Math.max(1, model.getLineCount() - g.lines + g.line));
  const range = {
    startLineNumber: line,
    startColumn: g.column,
    endLineNumber: line,
    endColumn: g.column + g.length,
  };
  ed.setSelection(range);
  ed.revealRangeInCenter(range);
  ed.focus();
}
