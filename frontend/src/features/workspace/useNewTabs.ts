import { useState } from 'react';

import { OpenScriptFile } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import type { useDocs } from './useDocs';

// useNewTabs has the commands that open a tab from nothing or from a file.
export function useNewTabs(docs: ReturnType<typeof useDocs>) {
  const [error, setError] = useState('');
  return {
    error,
    clearError: () => {
      setError('');
    },
    newSql: () => {
      docs.openSql('SQL', '');
    },
    newScript: () => {
      docs.openScript();
    },
    newImport: () => {
      docs.openImport('');
    },
    openScriptFile: () => {
      OpenScriptFile().then(
        (f: api.ScriptFile | null) => {
          if (f) docs.openScript(f);
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      );
    },
  };
}
