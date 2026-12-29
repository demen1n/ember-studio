import * as monaco from 'monaco-editor/editor';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { OpenScriptFile, SaveScriptFile } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { ErrorBanner } from '../../shared/ErrorBanner';
import { errorText } from '../../shared/errors';
import { clearMarkers, markError, selectRange } from '../sql-editor/markers';
import { type CodeEditor, SqlEditor } from '../sql-editor/SqlEditor';
import type { ScriptDoc } from '../workspace/useDocs';
import type { ScriptDone, ScriptEvent } from './events';
import { ScriptProgressView } from './ScriptProgressView';
import { SummaryDialog } from './SummaryDialog';
import { useScriptRun } from './useScriptRun';
import { Icon } from '../../shared/Icon';
import { addAction } from '../../monaco/addAction';
import type { OpenObject } from '../workspace/goto';

interface ScriptDocViewProps {
  connId: string;
  prod: boolean;
  doc: ScriptDoc;
  onChange: (id: string, patch: Partial<ScriptDoc>) => void;
  onOpenScript: (f: api.ScriptFile) => void;
  onDirty: (id: string, dirty: boolean) => void;
  onOpenObject: OpenObject;
}

// ScriptDocView edits a script file and runs it with a progress panel.
export function ScriptDocView(props: ScriptDocViewProps) {
  const { connId, prod, doc, onChange, onOpenScript, onDirty, onOpenObject } = props;
  const editor = useRef<CodeEditor>(undefined);
  const [cont, setCont] = useState(false);
  const [autoDDL, setAutoDDL] = useState(true);
  const [fileError, setFileError] = useState('');

  const events = useMemo(
    () => ({
      onDone: (_d: ScriptDone, first?: ScriptEvent) => {
        const ed = editor.current;
        if (!ed) return;
        clearMarkers(ed);
        if (first?.error && first.error.offset >= 0) {
          markError(ed, first.error.offset, first.error.message);
        }
      },
    }),
    [],
  );
  const runner = useScriptRun(connId, doc.id, prod, events);

  const dirty = doc.text !== doc.saved;
  useEffect(() => {
    onDirty(doc.id, dirty);
  }, [doc.id, dirty, onDirty]);

  const run = useCallback(() => {
    runner.run(doc.text, { continueOnError: cont, autoDDL });
  }, [runner, doc.text, cont, autoDDL]);

  const file = (p: Promise<api.ScriptFile | null>, apply: (f: api.ScriptFile) => void) => {
    setFileError('');
    p.then(
      (f) => {
        if (f) apply(f);
      },
      (e: unknown) => {
        setFileError(errorText(e));
      },
    );
  };
  const save = (saveAs: boolean) => {
    file(SaveScriptFile(doc.path, doc.text, doc.encoding, saveAs), (f) => {
      onChange(doc.id, { path: f.path, title: f.name, saved: f.text });
    });
  };

  // Monaco keeps the first command handler: route Ctrl+S through a ref.
  const saveRef = useRef(save);
  useEffect(() => {
    saveRef.current = save;
  });

  return (
    <div className="sql-doc">
      <div className="toolbar sql-toolbar">
        <button
          type="button"
          onClick={() => {
            file(OpenScriptFile(), onOpenScript);
          }}
        >
          Открыть…
        </button>
        <button
          type="button"
          onClick={() => {
            save(false);
          }}
          title="Ctrl+S"
        >
          Сохранить
        </button>
        <button
          type="button"
          onClick={() => {
            save(true);
          }}
        >
          Сохранить как…
        </button>
        <span className="sep" />
        <button
          type="button"
          className="primary"
          disabled={runner.running}
          onClick={run}
          title="F9"
        >
          <Icon name="play" />
          Выполнить скрипт
        </button>
        <label className="check">
          <input
            type="checkbox"
            checked={cont}
            onChange={(e) => {
              setCont(e.target.checked);
            }}
          />
          Продолжать при ошибках
        </label>
        <label
          className="check"
          title="Коммитить каждый DDL сразу, как isql: иначе созданные в скрипте объекты не видны DML до COMMIT"
        >
          <input
            type="checkbox"
            checked={autoDDL}
            onChange={(e) => {
              setAutoDDL(e.target.checked);
            }}
          />
          AUTODDL
        </label>
        <span className="grow" />
        <span className="muted" title={doc.path}>
          {doc.path || 'не сохранён'} · {doc.encoding}
        </span>
      </div>
      {fileError && <ErrorBanner text={fileError} />}
      <div className="sql-doc-main">
        <div className="sql-doc-editor">
          <SqlEditor
            path={`${connId}/${doc.id}.sql`}
            connId={connId}
            value={doc.text}
            onChange={(t) => {
              onChange(doc.id, { text: t });
            }}
            onRunScript={run}
            onOpenObject={onOpenObject}
            onMount={(ed) => {
              editor.current = ed;
              addAction(ed, {
                id: 'ember.saveScript',
                label: 'Сохранить скрипт',
                keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS],
                run: () => {
                  saveRef.current(false);
                },
              });
            }}
          />
        </div>
        <div className="result-panel">
          <ScriptProgressView
            plan={runner.plan}
            events={runner.events}
            running={runner.running}
            done={runner.done}
            error={runner.error}
            onCancel={runner.cancel}
            onSelect={(start, end) => {
              if (editor.current) selectRange(editor.current, start, end);
            }}
          />
        </div>
      </div>
      {runner.confirm && (
        <SummaryDialog
          plan={runner.confirm.plan}
          onRun={runner.confirm.start}
          onCancel={runner.dismissConfirm}
        />
      )}
    </div>
  );
}
