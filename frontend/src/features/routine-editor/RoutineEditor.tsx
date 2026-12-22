import { useEffect, useMemo, useRef, useState } from 'react';

import { clearMarkers, markError } from '../sql-editor/markers';
import { type CodeEditor, SqlEditor } from '../sql-editor/SqlEditor';
import type { Goto } from '../workspace/useDocs';
import { CompileDialog } from './CompileDialog';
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
  onRenamed: (name: string) => void;
  onDirty: (dirty: boolean) => void;
}

const depsTab = -1;
const historyTab = -2;

// RoutineEditor edits and compiles a procedure, function, package or trigger.
export function RoutineEditor(props: RoutineEditorProps) {
  const { connId, docId, kind, name, goto, onOpenObject, onRenamed, onDirty } = props;
  const [tab, setTab] = useState(0);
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
  const r = useRoutine(connId, kind, name, events);

  useEffect(() => {
    onDirty(r.dirty);
  }, [r.dirty, onDirty]);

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

  if (r.loadError) return <div className="tree-error">{r.loadError}</div>;
  const base = r.base;
  if (!base) return <div className="empty muted">Загрузка…</div>;

  return (
    <div className="routine-editor">
      <div className="routine-toolbar">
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
      <div className="routine-tabs">
        {base.parts.map((p, i) => (
          <button
            key={p.title}
            type="button"
            className={tab === i ? 'active' : ''}
            onClick={() => {
              setTab(i);
            }}
          >
            {base.trigger && !r.form ? 'Триггер' : p.title}
          </button>
        ))}
        <button
          type="button"
          className={tab === depsTab ? 'active' : ''}
          onClick={() => {
            setTab(depsTab);
          }}
        >
          Зависимости
        </button>
        <button
          type="button"
          className={tab === historyTab ? 'active' : ''}
          onClick={() => {
            setTab(historyTab);
          }}
        >
          История
        </button>
      </div>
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
              onCompile={r.startCompile}
              onOpenObject={onOpenObject}
              onMount={(ed) => {
                editors.current[i] = ed;
              }}
            />
          </div>
        ))}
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
