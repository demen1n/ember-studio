import Editor from '@monaco-editor/react';
import { useEffect, useState } from 'react';

import { ObjectDDL } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';
import { useMonacoTheme } from '../../app/theme';

interface DdlViewProps {
  connId: string;
  kind: string;
  name: string;
}

export function DdlView({ connId, kind, name }: DdlViewProps) {
  const monacoTheme = useMonacoTheme();
  const [ddl, setDdl] = useState('');

  useEffect(() => {
    let current = true; // a late answer must not replace the next object
    const show = (text: string) => {
      if (current) setDdl(text);
    };
    ObjectDDL(connId, kind, name).then(show, (e: unknown) => {
      show(`-- ${errorText(e)}`);
    });
    return () => {
      current = false;
    };
  }, [connId, kind, name]);

  return (
    <Editor
      language="sql"
      theme={monacoTheme}
      value={ddl}
      options={{ readOnly: true, minimap: { enabled: false }, fontSize: 14, automaticLayout: true }}
    />
  );
}
