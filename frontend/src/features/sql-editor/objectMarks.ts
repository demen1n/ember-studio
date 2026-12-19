// Underlines the names of database objects in an SQL editor. The Go side
// finds them: it knows the metadata and what is an alias or a column.
import * as monaco from 'monaco-editor/editor';

import { latestOnly } from './latest';
import type { CodeEditor } from './SqlEditor';
import { report } from '../../shared/report';
import { ObjectNames } from '../../wailsjs/go/api/App';
import { EventsOn } from '../../wailsjs/runtime/runtime';

const delay = 250; // ms after the last change
const maxLength = 1_000_000; // a longer text is a data script: not worth it

const options: monaco.editor.IModelDecorationOptions = {
  inlineClassName: 'sql-object',
  stickiness: monaco.editor.TrackedRangeStickiness.NeverGrowsWhenTypingAtEdges,
};

// markObjects keeps the underlines of an editor up to date; the returned
// function stops it.
export function markObjects(ed: CodeEditor, connId: string): () => void {
  const marks = ed.createDecorationsCollection();
  const stop = new AbortController();
  const stopped = () => stop.signal.aborted;
  let timer: ReturnType<typeof setTimeout> | undefined;

  const update = latestOnly(async () => {
    const model = ed.getModel();
    if (stopped() || !model) return;
    if (model.getValueLength() > maxLength) {
      marks.clear();
      return;
    }
    const version = model.getVersionId();
    let at: number[];
    try {
      at = await ObjectNames(connId, model.getValue());
    } catch (e) {
      report('objects', e);
      return;
    }
    // After a change the offsets are wrong; its own update is on the way.
    if (stopped() || model.isDisposed() || model.getVersionId() !== version) return;
    const list: monaco.editor.IModelDeltaDecoration[] = [];
    for (let i = 0; i + 1 < at.length; i += 2) {
      const range = monaco.Range.fromPositions(
        model.getPositionAt(at[i] ?? 0),
        model.getPositionAt(at[i + 1] ?? 0),
      );
      list.push({ range, options });
    }
    marks.set(list);
  });

  const later = () => {
    clearTimeout(timer);
    timer = setTimeout(update, delay);
  };
  const changes = ed.onDidChangeModelContent(later);
  const offMeta = EventsOn('meta:changed', (id: string) => {
    if (id === connId) update();
  });
  update();

  return () => {
    stop.abort();
    clearTimeout(timer);
    changes.dispose();
    offMeta();
  };
}
