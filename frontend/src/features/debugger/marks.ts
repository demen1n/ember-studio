import * as monaco from 'monaco-editor/editor';

import type { stepper as dbg } from '../../wailsjs/go/models';
import type { CodeEditor } from '../sql-editor/SqlEditor';

// marksOf are the breakpoints and the statement to run next, or the one that
// failed.
export function marksOf(
  breakpoints: ReadonlySet<number>,
  at: dbg.Place | undefined,
  failed: boolean,
): monaco.editor.IModelDeltaDecoration[] {
  const out: monaco.editor.IModelDeltaDecoration[] = [...breakpoints].map((line) => ({
    range: new monaco.Range(line, 1, line, 1),
    options: { glyphMarginClassName: 'debug-break', isWholeLine: true },
  }));
  if (at) {
    out.push({
      range: new monaco.Range(at.start.line, at.start.column, at.end.line, at.end.column),
      options: { className: failed ? 'debug-failed' : 'debug-at' },
    });
    out.push({
      range: new monaco.Range(at.start.line, 1, at.start.line, 1),
      options: { linesDecorationsClassName: 'debug-arrow' },
    });
  }
  return out;
}

// reveal scrolls to a statement and puts the cursor there.
export function reveal(ed: CodeEditor, at: dbg.Place) {
  const pos = { lineNumber: at.start.line, column: at.start.column };
  ed.layout(); // one just made does not know its height yet
  ed.setPosition(pos);
  ed.revealPositionInCenterIfOutsideViewport(pos);
}

// onMarginClick shows the margin for breakpoints and tells the lines clicked
// there; the returned function stops it.
export function onMarginClick(ed: CodeEditor, click: (line: number) => void): () => void {
  ed.updateOptions({ glyphMargin: true });
  const sub = ed.onMouseDown((e) => {
    if (e.target.type === monaco.editor.MouseTargetType.GUTTER_GLYPH_MARGIN) {
      click(e.target.position.lineNumber);
    }
  });
  return () => {
    sub.dispose();
  };
}
