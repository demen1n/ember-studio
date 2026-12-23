import type * as monaco from 'monaco-editor/editor';

// addAction adds an action that goes away with its editor. Monaco keeps the
// commands of actions in a global list and does not take them out by itself:
// through them every closed editor, with the tab around it, stayed in memory.
export function addAction(
  editor: monaco.editor.IStandaloneCodeEditor,
  action: monaco.editor.IActionDescriptor,
) {
  const added = editor.addAction(action);
  editor.onDidDispose(() => {
    added.dispose();
  });
}
