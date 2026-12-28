import Editor from '@monaco-editor/react';

import { ObjectDDL } from '../../wailsjs/go/api/App';
import { LoadError } from '../../shared/LoadError';
import { useLoaded } from '../../shared/useLoaded';
import { useCodeFontOptions } from '../../app/fonts';
import { useMonacoTheme } from '../../app/theme';
import { useObjectMarks } from '../../monaco/useObjectMarks';

interface DdlViewProps {
  connId: string;
  kind: string;
  name: string;
}

export function DdlView({ connId, kind, name }: DdlViewProps) {
  const monacoTheme = useMonacoTheme();
  const font = useCodeFontOptions();
  const mark = useObjectMarks(connId);
  const { value, error, busy, retry } = useLoaded(connId, [connId, kind, name].join('\n'), () =>
    ObjectDDL(connId, kind, name),
  );

  if (error) return <LoadError error={error} busy={busy} onRetry={retry} />;
  return (
    <Editor
      language="sql"
      theme={monacoTheme}
      value={value ?? ''}
      onMount={mark}
      options={{ readOnly: true, minimap: { enabled: false }, ...font, automaticLayout: true }}
    />
  );
}
