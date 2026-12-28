import { DiffEditor, type DiffOnMount } from '@monaco-editor/react';
import { useEffect, useRef } from 'react';

import { useCodeFontOptions } from '../app/fonts';
import { useMonacoTheme } from '../app/theme';
import { useObjectMarks } from '../monaco/useObjectMarks';

interface DiffViewProps {
  original: string; // on the left
  modified: string;
  connId?: string; // whose objects are marked
  originalConnId?: string; // of the left side, when it is another database
}

const options = {
  readOnly: true,
  renderSideBySide: true,
  // Side by side in a narrow panel too: the sides have titles above them.
  useInlineViewWhenSpaceIsLimited: false,
  minimap: { enabled: false },
  automaticLayout: true,
};

// DiffView shows two SQL texts side by side.
export function DiffView({ original, modified, connId, originalConnId = connId }: DiffViewProps) {
  const theme = useMonacoTheme();
  const font = useCodeFontOptions();
  const markOriginal = useObjectMarks(originalConnId);
  const markModified = useObjectMarks(connId);
  const editor = useRef<Parameters<DiffOnMount>[0]>(null);

  // DiffEditor disposes the models while its widget still holds them, and
  // Monaco throws. This cleanup runs before the one of DiffEditor.
  useEffect(
    () => () => {
      const models = editor.current?.getModel();
      editor.current?.setModel(null);
      models?.original.dispose();
      models?.modified.dispose();
    },
    [],
  );

  return (
    <DiffEditor
      language="sql"
      theme={theme}
      original={original}
      modified={modified}
      options={{ ...options, ...font }}
      onMount={(e) => {
        editor.current = e;
        markOriginal(e.getOriginalEditor());
        markModified(e.getModifiedEditor());
      }}
    />
  );
}
