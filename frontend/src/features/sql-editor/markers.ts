import * as monaco from 'monaco-editor/editor';

import type { CodeEditor } from './SqlEditor';

const owner = 'fbstudio';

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
