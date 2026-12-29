import Editor from '@monaco-editor/react';
import * as monaco from 'monaco-editor/editor';
import { useEffect, useRef } from 'react';
import { flushSync } from 'react-dom';

import { addFormatAction } from './formatAction';
import { addGotoLineAction } from './gotoLine';
import { changeCase } from './letterCase';
import { joinLines, splitIndent, splitList } from './lists';
import { addColumnPicker } from './pickColumns';
import { bindModel, definitionAt } from './providers';
import { useCodeFontOptions } from '../../app/fonts';
import { useMonacoTheme } from '../../app/theme';
import { addAction } from '../../monaco/addAction';
import { memberGoto, type OpenObject } from '../workspace/goto';
import { markObjects } from '../../monaco/objectMarks';

export type CodeEditor = monaco.editor.IStandaloneCodeEditor;

interface SqlEditorProps {
  value: string;
  // path names the model; with connId the editor gets completion and hover.
  path?: string;
  connId?: string;
  onChange?: (value: string) => void;
  onRun?: (editor: CodeEditor) => void; // Ctrl+Enter, F9
  onPrepare?: () => void; // Ctrl+F9
  onCompile?: () => void; // Ctrl+F9 too: an editor has one of them
  // The whole text as a script: Ctrl+Shift+Enter, without onRun F9 too.
  onRunScript?: () => void;
  onMount?: (editor: CodeEditor) => void;
  onOpenObject?: OpenObject;
  readOnly?: boolean;
}

export function SqlEditor(props: SqlEditorProps) {
  const { value, path, connId, onChange, onMount, readOnly = false } = props;
  const monacoTheme = useMonacoTheme();
  const font = useCodeFontOptions();
  // Monaco keeps the first callbacks it is given; route them through refs.
  const runRef = useRef(props.onRun);
  const prepareRef = useRef(props.onPrepare);
  const compileRef = useRef(props.onCompile);
  const scriptRef = useRef(props.onRunScript);
  const openRef = useRef(props.onOpenObject);
  useEffect(() => {
    runRef.current = props.onRun;
    prepareRef.current = props.onPrepare;
    compileRef.current = props.onCompile;
    scriptRef.current = props.onRunScript;
    openRef.current = props.onOpenObject;
  }, [props.onRun, props.onPrepare, props.onCompile, props.onRunScript, props.onOpenObject]);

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
        // The wrapper writes value back when it differs from the editor. Were
        // it rendered later, it could be older than what is typed by then and
        // would erase it.
        flushSync(() => onChange?.(v ?? ''));
      }}
      onMount={(ed) => {
        addAction(ed, {
          id: 'ember.run',
          label: 'Выполнить оператор',
          keybindings: [
            monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter,
            ...(props.onRun ? [monaco.KeyCode.F9] : []),
          ],
          ...(props.onRun && inMenu(1)),
          run: (e) => {
            runRef.current?.(e as CodeEditor);
          },
        });
        if (props.onRunScript) {
          addAction(ed, {
            id: 'ember.runScript',
            label: 'Выполнить как скрипт',
            keybindings: [
              ...(props.onRun ? [] : [monaco.KeyCode.F9]),
              monaco.KeyMod.CtrlCmd | monaco.KeyMod.Shift | monaco.KeyCode.Enter,
            ],
            ...inMenu(4),
            run: () => {
              scriptRef.current?.();
            },
          });
        }
        if (props.onPrepare) {
          addAction(ed, {
            id: 'ember.prepare',
            label: 'План',
            ...inMenu(2),
            keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.F9],
            run: () => {
              prepareRef.current?.();
            },
          });
        }
        if (props.onCompile) {
          addAction(ed, {
            id: 'ember.compile',
            label: 'Компилировать',
            ...inMenu(3),
            keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.F9],
            run: () => {
              compileRef.current?.();
            },
          });
        }
        addListActions(ed);
        addCaseActions(ed);
        addFormatAction(ed);
        addGotoLineAction(ed);
        addColumnPicker(ed);
        const model = ed.getModel();
        if (model && connId) {
          const unbindModel = bindModel(model, connId);
          const stopMarks = markObjects(ed, connId);
          unbind.current = () => {
            stopMarks();
            unbindModel();
          };
        }
        // Ctrl+click (Cmd+click) opens the object under the mouse; for a
        // PSQL variable or subroutine it goes to its declaration.
        ed.onMouseDown((e) => {
          const pos = e.target.position;
          const m = ed.getModel();
          if (!pos || !m || !(e.event.ctrlKey || e.event.metaKey)) {
            return;
          }
          void definitionAt(m, pos).then((d) => {
            if (!d) return;
            if (d.kind === 'local') {
              const at = m.getPositionAt(d.offset);
              ed.setPosition(at);
              ed.revealPositionInCenterIfOutsideViewport(at);
              ed.focus();
              return;
            }
            const goto = d.member ? memberGoto(d.memberKind, d.member) : undefined;
            openRef.current?.(d.kind, d.name, goto);
          });
        });
        onMount?.(ed);
      }}
      options={{
        minimap: { enabled: false },
        ...font,
        automaticLayout: true,
        readOnly,
        wordBasedSuggestions: 'off',
        suggest: { showWords: false },
        quickSuggestions: { other: true, comments: false, strings: false },
      }}
    />
  );
}

// inMenu puts an action into the first group of the context menu.
const inMenu = (order: number) => ({
  contextMenuGroupId: '0_run',
  contextMenuOrder: order,
});

// addListActions adds Split and Join of the selection: a list such as
// "col1, col2, col3" one item a line and back. Each is one undo step.
function addListActions(ed: CodeEditor) {
  const replace = (e: CodeEditor, edit: (text: string, sel: monaco.Selection) => string) => {
    const m = e.getModel();
    const sel = e.getSelection();
    if (!m || !sel || sel.isEmpty() || e.getOption(monaco.editor.EditorOption.readOnly)) return;
    const text = edit(m.getValueInRange(sel), sel);
    e.pushUndoStop();
    e.executeEdits('ember.lists', [{ range: sel, text, forceMoveMarkers: true }]);
    e.pushUndoStop();
  };
  addAction(ed, {
    id: 'ember.splitList',
    label: 'Разбить список по строкам',
    keybindings: [monaco.KeyMod.Alt | monaco.KeyMod.Shift | monaco.KeyCode.KeyS],
    contextMenuGroupId: '1_modification',
    run: (e) => {
      replace(e as CodeEditor, (text, sel) => {
        const line = (e as CodeEditor).getModel()?.getLineContent(sel.startLineNumber) ?? '';
        return splitList(text, splitIndent(line, sel.startColumn));
      });
    },
  });
  addAction(ed, {
    id: 'ember.joinLines',
    label: 'Склеить строки в список',
    keybindings: [monaco.KeyMod.Alt | monaco.KeyMod.Shift | monaco.KeyCode.KeyJ],
    contextMenuGroupId: '1_modification',
    run: (e) => {
      replace(e as CodeEditor, joinLines);
    },
  });
}

// addCaseActions adds upper and lower case of the selection on Alt+Up and
// Alt+Down. Without a selection the keys move the line, as Monaco has it.
function addCaseActions(ed: CodeEditor) {
  const add = (id: string, label: string, key: monaco.KeyCode, upper: boolean) => {
    addAction(ed, {
      id,
      label,
      keybindings: [monaco.KeyMod.Alt | key],
      precondition: 'editorHasSelection && !editorReadonly',
      keybindingContext: 'editorTextFocus && editorHasSelection',
      contextMenuGroupId: '1_modification',
      run: (e) => {
        const m = e.getModel();
        const selections = e.getSelections() ?? [];
        if (!m) return;
        const text = m.getValue();
        const edits = selections
          .filter((sel) => !sel.isEmpty())
          .map((range) => {
            const start = m.getOffsetAt(range.getStartPosition());
            const end = m.getOffsetAt(range.getEndPosition());
            return { range, text: changeCase(text, start, end, upper) };
          });
        const ce = e as CodeEditor;
        ce.pushUndoStop();
        ce.executeEdits('ember.case', edits, selections); // the selection stays
        ce.pushUndoStop();
      },
    });
  };
  add('ember.upperCase', 'ЗАГЛАВНЫЕ БУКВЫ', monaco.KeyCode.UpArrow, true);
  add('ember.lowerCase', 'строчные буквы', monaco.KeyCode.DownArrow, false);
}
