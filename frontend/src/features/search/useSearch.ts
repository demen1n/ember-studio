import { useCallback, useRef, useState } from 'react';

import { CancelSearch, SearchMetadata } from '../../wailsjs/go/api/App';
import { search, type api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';

export const searchKinds: [string, string][] = [
  ['domain', 'Домены'],
  ['table', 'Таблицы'],
  ['view', 'Представления'],
  ['procedure', 'Процедуры'],
  ['function', 'Функции'],
  ['package', 'Пакеты'],
  ['trigger', 'Триггеры'],
  ['exception', 'Исключения'],
];

export type SearchOptions = Omit<search.Options, 'kinds'> & { kinds: Set<string> };

const initial: SearchOptions = {
  text: '',
  caseSensitive: false,
  wholeWords: false,
  regex: false,
  skipComments: false,
  descriptions: false,
  kinds: new Set(searchKinds.map(([k]) => k)),
};

// useSearch runs a metadata search over connections; a new search or Stop
// cancels the running one.
export function useSearch() {
  const [opts, setOpts] = useState<SearchOptions>(initial);
  const [results, setResults] = useState<api.SearchResult[]>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const running = useRef('');

  const stop = useCallback(() => {
    if (running.current) void CancelSearch(running.current);
    running.current = '';
    setBusy(false);
  }, []);

  const run = useCallback(
    (connIds: string[]) => {
      if (opts.text === '') return;
      if (running.current) void CancelSearch(running.current);
      const id = `s${crypto.randomUUID().slice(0, 8)}`;
      running.current = id;
      setBusy(true);
      setError('');
      const o = search.Options.createFrom({ ...opts, kinds: [...opts.kinds] });
      SearchMetadata(id, connIds, o)
        .then(
          (rs) => {
            if (running.current === id) setResults(rs);
          },
          (e: unknown) => {
            if (running.current === id) setError(errorText(e));
          },
        )
        .finally(() => {
          if (running.current === id) {
            running.current = '';
            setBusy(false);
          }
        });
    },
    [opts],
  );

  return { opts, setOpts, results, busy, error, run, stop };
}
