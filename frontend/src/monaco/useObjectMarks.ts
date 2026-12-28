import type * as monaco from 'monaco-editor/editor';
import { useEffect, useState } from 'react';

import { markObjects } from './objectMarks';

// useObjectMarks marks the objects of a connection in an editor that only
// shows a text. The result takes the editor once it is mounted.
export function useObjectMarks(connId?: string) {
  const [editor, setEditor] = useState<monaco.editor.ICodeEditor>();
  useEffect(() => (editor && connId ? markObjects(editor, connId) : undefined), [editor, connId]);
  return setEditor;
}
