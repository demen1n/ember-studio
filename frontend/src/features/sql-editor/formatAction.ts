import * as monaco from 'monaco-editor/editor';

import { FormatSQL } from '../../wailsjs/go/api/App';
import { report } from '../../shared/report';
import type { CodeEditor } from './SqlEditor';
import { addAction } from '../../monaco/addAction';

interface Messages extends monaco.editor.IEditorContribution {
  showMessage: (text: string, at: monaco.IPosition) => void;
}

// addFormatAction lays out the queries of the text, or those of the
// selection, on Alt+Shift+F, as one undo step.
export function addFormatAction(ed: CodeEditor) {
  addAction(ed, {
    id: 'ember.format',
    label: 'Форматировать запросы',
    keybindings: [monaco.KeyMod.Alt | monaco.KeyMod.Shift | monaco.KeyCode.KeyF],
    precondition: '!editorReadonly',
    contextMenuGroupId: '1_modification',
    run: () =>
      format(ed).catch((e: unknown) => {
        report('format', e);
      }),
  });
}

async function format(ed: CodeEditor) {
  const m = ed.getModel();
  const sel = ed.getSelection();
  if (!m || !sel) return;
  const version = m.getVersionId();
  const edits = await FormatSQL(
    m.getValue(),
    m.getOffsetAt(sel.getStartPosition()),
    m.getOffsetAt(sel.getEndPosition()),
  );
  if (m.isDisposed() || m.getVersionId() !== version) return; // typed meanwhile
  if (edits.length === 0) {
    ed.getContribution<Messages>('editor.contrib.messageController')?.showMessage(
      'Менять нечего. Форматируются SELECT, INSERT, UPDATE, DELETE и MERGE, но не DDL и тела процедур',
      sel.getPosition(),
    );
    return;
  }
  ed.pushUndoStop();
  ed.executeEdits(
    'ember.format',
    edits.map((e) => ({
      range: monaco.Range.fromPositions(m.getPositionAt(e.start), m.getPositionAt(e.end)),
      text: e.text,
    })),
  );
  ed.pushUndoStop();
}
