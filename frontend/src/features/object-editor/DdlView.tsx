import Editor from '@monaco-editor/react';
import { useEffect, useState } from 'react';

import { ObjectDDL } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';

interface DdlViewProps {
  connId: string;
  kind: string;
  name: string;
}

export function DdlView({ connId, kind, name }: DdlViewProps) {
  const [ddl, setDdl] = useState('');

  useEffect(() => {
    ObjectDDL(connId, kind, name).then(setDdl, (e: unknown) => {
      setDdl(`-- ${errorText(e)}`);
    });
  }, [connId, kind, name]);

  return (
    <Editor
      language="sql"
      theme="vs-dark"
      value={ddl}
      options={{ readOnly: true, minimap: { enabled: false }, fontSize: 14, automaticLayout: true }}
    />
  );
}
