import Editor from '@monaco-editor/react';
import * as monaco from 'monaco-editor/editor';
import { useEffect, useRef } from 'react';

export type CodeEditor = monaco.editor.IStandaloneCodeEditor;

interface SqlEditorProps {
  value: string;
  onChange?: (value: string) => void;
  onRun?: (editor: CodeEditor) => void;
  onMount?: (editor: CodeEditor) => void;
  readOnly?: boolean;
}

export function SqlEditor({ value, onChange, onRun, onMount, readOnly = false }: SqlEditorProps) {
  // Monaco keeps the first callbacks it is given; route them through a ref.
  const runRef = useRef(onRun);
  useEffect(() => {
    runRef.current = onRun;
  }, [onRun]);

  return (
    <Editor
      language="sql"
      theme="vs-dark"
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
        onMount?.(ed);
      }}
      options={{ minimap: { enabled: false }, fontSize: 14, automaticLayout: true, readOnly }}
    />
  );
}
