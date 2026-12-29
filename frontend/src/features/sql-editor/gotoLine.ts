import * as monaco from 'monaco-editor/editor';

import type { CodeEditor } from './SqlEditor';
import { addAction } from '../../monaco/addAction';

// addGotoLineAction puts "go to line" of Monaco, which has only Ctrl+G, into
// the context menu and on Alt+G too.
export function addGotoLineAction(ed: CodeEditor) {
  addAction(ed, {
    id: 'ember.gotoLine',
    label: 'Перейти к строке…',
    keybindings: [monaco.KeyMod.Alt | monaco.KeyCode.KeyG],
    contextMenuGroupId: 'navigation',
    run: (e) => e.getAction('editor.action.gotoLine')?.run(),
  });
}
