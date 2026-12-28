import * as monaco from 'monaco-editor/editor';

import type { CodeEditor } from './SqlEditor';

const owner = 'ember';

// markError underlines the word at a UTF-16 offset of the editor text and
// moves the cursor there.
export function markError(editor: CodeEditor, offset: number, message: string) {
  const model = editor.getModel();
  if (!model) {
    return;
  }
  const pos = model.getPositionAt(offset);
  const word = model.getWordAtPosition(pos);
  monaco.editor.setModelMarkers(model, owner, [
    {
      severity: monaco.MarkerSeverity.Error,
      message,
      startLineNumber: pos.lineNumber,
      startColumn: word?.startColumn ?? pos.column,
      endLineNumber: pos.lineNumber,
      endColumn: word?.endColumn ?? pos.column + 1,
    },
  ]);
  editor.setPosition(pos);
  editor.revealPositionInCenterIfOutsideViewport(pos);
}

// showLine puts the cursor at a UTF-16 offset of the text.
export function showLine(editor: CodeEditor, offset: number) {
  const pos = editor.getModel()?.getPositionAt(offset);
  if (!pos) return;
  editor.setPosition(pos);
  editor.revealPositionInCenterIfOutsideViewport(pos);
  editor.focus();
}

export function clearMarkers(editor: CodeEditor) {
  const model = editor.getModel();
  if (model) {
    monaco.editor.setModelMarkers(model, owner, []);
  }
}

// selectionOffsets returns cursor and selection as UTF-16 offsets.
export function selectionOffsets(editor: CodeEditor) {
  const model = editor.getModel();
  const sel = editor.getSelection();
  const pos = editor.getPosition();
  if (!model || !sel || !pos) {
    return { text: '', cursor: 0, start: 0, end: 0 };
  }
  return {
    text: model.getValue(),
    cursor: model.getOffsetAt(pos),
    start: model.getOffsetAt(sel.getStartPosition()),
    end: model.getOffsetAt(sel.getEndPosition()),
  };
}

// selectRange selects UTF-16 offsets start..end of the editor text and
// scrolls to them.
export function selectRange(editor: CodeEditor, start: number, end: number) {
  const model = editor.getModel();
  if (!model) {
    return;
  }
  const a = model.getPositionAt(start);
  const b = model.getPositionAt(end);
  const range = new monaco.Range(a.lineNumber, a.column, b.lineNumber, b.column);
  editor.setSelection(range);
  editor.revealRangeInCenterIfOutsideViewport(range);
  editor.focus();
}
