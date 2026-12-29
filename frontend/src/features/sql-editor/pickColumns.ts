// Several columns from the completion list at once: Shift+Up and Shift+Down
// mark them, Enter or Tab inserts all. The list of Monaco has no selection of
// many items, so the marks are ours. They rest on parts of Monaco that are
// not in its types; e2e/columns.e2e.ts tells when an update changes them.
import * as monaco from 'monaco-editor/editor';

import { addAction } from '../../monaco/addAction';
import { columnList, extend, inSpan, type Span } from './pickColumnsModel';

interface SuggestItem {
  completion: monaco.languages.CompletionItem;
  editStart: monaco.IPosition;
}

interface SuggestList {
  items: SuggestItem[];
}

interface SuggestWidget {
  element: { domNode: HTMLElement };
  getFocusedItem: () => { index: number; model: SuggestList } | undefined;
  selectNext: () => void;
  selectPrevious: () => void;
  onDidFocus: (f: () => void) => monaco.IDisposable;
  onDidHide: (f: () => void) => monaco.IDisposable;
}

interface SuggestController extends monaco.editor.IEditorContribution {
  widget: { value: SuggestWidget };
  cancelSuggestWidget: () => void;
}

const rowClass = 'column-marked';

// addColumnPicker lets an editor take several columns from its completion.
export function addColumnPicker(ed: monaco.editor.IStandaloneCodeEditor) {
  const controller = ed.getContribution<SuggestController>('editor.contrib.suggestController');
  if (!controller) return;
  const marked = ed.createContextKey<boolean>('emberColumnsMarked', false);
  let marks: { span: Span; list: SuggestList } | undefined;
  let moving = false; // the focus is moved by us, not by the user
  let watching: SuggestWidget | undefined;

  const paint = () => {
    watching?.element.domNode.querySelectorAll('.monaco-list-row').forEach((row) => {
      const at = Number(row.getAttribute('data-index'));
      row.classList.toggle(rowClass, marks !== undefined && inSpan(marks.span, at));
    });
  };
  // The list draws only the rows in sight and uses them again as it scrolls.
  const rows = new MutationObserver(paint);
  const clear = () => {
    if (!marks) return;
    marks = undefined;
    marked.set(false);
    rows.disconnect();
    paint();
  };

  // The widget is made when it is first needed.
  const widget = () => {
    if (watching) return watching;
    const w = controller.widget.value;
    watching = w;
    w.onDidFocus(() => {
      if (!moving) clear();
    });
    w.onDidHide(clear);
    return w;
  };

  const mark = (by: -1 | 1) => {
    const w = widget();
    const at = w.getFocusedItem();
    if (!at) {
      w.selectNext(); // nothing has the focus yet
      return;
    }
    const isColumn = (i: number) =>
      at.model.items[i]?.completion.kind === monaco.languages.CompletionItemKind.Field;
    if (!isColumn(at.index)) return;
    const from = marks?.list === at.model ? marks.span : { anchor: at.index, focus: at.index };
    const span = extend(from, by, isColumn);
    if (span.focus !== from.focus) {
      moving = true;
      if (by > 0) w.selectNext();
      else w.selectPrevious();
      moving = false;
    }
    marks = { span, list: at.model };
    marked.set(true);
    rows.observe(w.element.domNode, {
      subtree: true,
      childList: true,
      attributeFilter: ['data-index'],
    });
    paint();
  };

  const insert = () => {
    const model = ed.getModel();
    const pos = ed.getPosition();
    if (!marks || !model || !pos) return;
    const { span, list } = marks;
    const items = list.items.filter((_, i) => inSpan(span, i));
    const start = items[0]?.editStart.column ?? pos.column;
    const text = columnList(
      model.getLineContent(pos.lineNumber).slice(0, start - 1),
      items.map((it) => it.completion.insertText),
    );
    const typed = pos.column - start; // the beginning of a name
    const edits = (ed.getSelections() ?? []).map((s) => ({
      range: new monaco.Range(
        s.startLineNumber,
        Math.max(1, s.startColumn - typed),
        s.endLineNumber,
        s.endColumn,
      ),
      text,
      forceMoveMarkers: true,
    }));
    controller.cancelSuggestWidget();
    ed.pushUndoStop();
    ed.executeEdits('ember.columns', edits);
    ed.pushUndoStop();
  };

  const add = (id: string, label: string, keys: number[], when: string, run: () => void) => {
    addAction(ed, {
      id,
      label,
      keybindings: keys,
      precondition: when,
      keybindingContext: 'textInputFocus',
      run,
    });
  };
  const { Shift } = monaco.KeyMod;
  const { DownArrow, UpArrow, Enter, Tab } = monaco.KeyCode;
  add(
    'ember.markNext',
    'Отметить столбец ниже',
    [Shift | DownArrow],
    'suggestWidgetVisible',
    () => {
      mark(1);
    },
  );
  add(
    'ember.markPrevious',
    'Отметить столбец выше',
    [Shift | UpArrow],
    'suggestWidgetVisible',
    () => {
      mark(-1);
    },
  );
  const both = 'suggestWidgetVisible && emberColumnsMarked';
  add('ember.insertMarked', 'Вставить отмеченные столбцы', [Enter, Tab], both, insert);

  ed.onDidChangeModelContent(clear); // the list is another one now
  ed.onDidDispose(() => {
    rows.disconnect();
  });
}
