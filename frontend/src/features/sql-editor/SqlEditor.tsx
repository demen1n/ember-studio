import Editor from '@monaco-editor/react';
import * as monaco from 'monaco-editor/editor';
import { useEffect, useRef } from 'react';

import { bindModel, definitionAt } from './providers';
import { useMonacoTheme } from '../../app/theme';

export type CodeEditor = monaco.editor.IStandaloneCodeEditor;

interface SqlEditorProps {
  value: string;
  // path names the model; with connId the editor gets completion and hover.
  path?: string;
  connId?: string;
  onChange?: (value: string) => void;
  onRun?: (editor: CodeEditor) => void;
  onCompile?: () => void; // Ctrl+F9
  onRunScript?: () => void; // F9, Ctrl+Shift+Enter: the whole text as a script
  onMount?: (editor: CodeEditor) => void;
  onOpenObject?: (kind: string, name: string) => void;
  readOnly?: boolean;
}

export function SqlEditor(props: SqlEditorProps) {
  const { value, path, connId, onChange, onMount, readOnly = false } = props;
  const monacoTheme = useMonacoTheme();
  // Monaco keeps the first callbacks it is given; route them through refs.
  const runRef = useRef(props.onRun);
  const compileRef = useRef(props.onCompile);
  const scriptRef = useRef(props.onRunScript);
  const openRef = useRef(props.onOpenObject);
  useEffect(() => {
    runRef.current = props.onRun;
    compileRef.current = props.onCompile;
    scriptRef.current = props.onRunScript;
    openRef.current = props.onOpenObject;
  }, [props.onRun, props.onCompile, props.onRunScript, props.onOpenObject]);

  const unbind = useRef<() => void>(undefined);
  useEffect(
    () => () => {
      unbind.current?.();
    },
    [],
  );

  return (
    <Editor
      language="sql"
      theme={monacoTheme}
      path={path}
      value={value}
      onChange={(v) => {
        onChange?.(v ?? '');
      }}
      onMount={(ed) => {
        ed.addAction({
          id: 'fbstudio.run',
          label: 'Выполнить оператор',
          keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter],
          run: (e) => {
            runRef.current?.(e as CodeEditor);
          },
        });
        if (props.onRunScript) {
          ed.addAction({
            id: 'fbstudio.runScript',
            label: 'Выполнить как скрипт',
            keybindings: [
              monaco.KeyCode.F9,
              monaco.KeyMod.CtrlCmd | monaco.KeyMod.Shift | monaco.KeyCode.Enter,
            ],
            run: () => {
              scriptRef.current?.();
            },
          });
        }
        if (props.onCompile) {
          ed.addAction({
            id: 'fbstudio.compile',
            label: 'Компилировать',
            keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.F9],
            run: () => {
              compileRef.current?.();
            },
          });
        }
        const model = ed.getModel();
        if (model && connId) {
          unbind.current = bindModel(model, connId);
        }
        // Ctrl+click (Cmd+click) opens the object under the mouse.
        ed.onMouseDown((e) => {
          const pos = e.target.position;
          const m = ed.getModel();
          if (!pos || !m || !(e.event.ctrlKey || e.event.metaKey)) {
            return;
          }
          void definitionAt(m, pos).then((d) => {
            if (d) {
              openRef.current?.(d.kind, d.name);
            }
          });
        });
        onMount?.(ed);
      }}
      options={{
        minimap: { enabled: false },
        fontSize: 14,
        automaticLayout: true,
        readOnly,
        wordBasedSuggestions: 'off',
        suggest: { showWords: false },
        quickSuggestions: { other: true, comments: false, strings: false },
      }}
    />
  );
}
