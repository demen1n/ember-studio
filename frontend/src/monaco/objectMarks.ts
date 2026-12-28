// Marks the names of database objects in an SQL text: all are underlined,
// domains have the colour of types too. The Go side finds them: it knows the
// metadata and what is an alias or a column.
import * as monaco from 'monaco-editor/editor';

import { latestOnly } from '../shared/latest';
import { report } from '../shared/report';
import { ObjectNames } from '../wailsjs/go/api/App';
import type { api } from '../wailsjs/go/models';
import { EventsOn } from '../wailsjs/runtime/runtime';

const delay = 250; // ms after the last change
const maxLength = 1_000_000; // a longer text is a data script: not worth it

const mark = (inlineClassName: string): monaco.editor.IModelDecorationOptions => ({
  inlineClassName,
  stickiness: monaco.editor.TrackedRangeStickiness.NeverGrowsWhenTypingAtEdges,
});
const object = mark('sql-object');
const domain = mark('sql-object sql-domain');

// markObjects keeps the marks of an editor up to date; the returned
// function stops it.
export function markObjects(ed: monaco.editor.ICodeEditor, connId: string): () => void {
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
    let found: api.ObjectMarks;
    try {
      found = await ObjectNames(connId, model.getValue());
    } catch (e) {
      report('objects', e);
      return;
    }
    // After a change the offsets are wrong; its own update is on the way.
    if (stopped() || model.isDisposed() || model.getVersionId() !== version) return;
    const list: monaco.editor.IModelDeltaDecoration[] = [];
    const add = (at: number[], options: monaco.editor.IModelDecorationOptions) => {
      for (let i = 0; i + 1 < at.length; i += 2) {
        const range = monaco.Range.fromPositions(
          model.getPositionAt(at[i] ?? 0),
          model.getPositionAt(at[i + 1] ?? 0),
        );
        list.push({ range, options });
      }
    };
    add(found.objects, object);
    add(found.domains, domain);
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
