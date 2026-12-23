import { useState } from 'react';

import type { query } from '../../wailsjs/go/models';
import type { Row } from './blob';
import { CompareResultsDialog } from './CompareResultsDialog';
import { keepResult, useKeptResult } from './keptResult';

interface CompareButtonsProps {
  columns: query.Column[];
  source: string;
  // readAll reads the result to its end; undefined when it could not.
  readAll: () => Promise<Row[] | undefined>;
  onError: (message: string) => void;
}

// CompareButtons puts a result aside and compares another one with it.
export function CompareButtons({ columns, source, readAll, onError }: CompareButtonsProps) {
  const kept = useKeptResult();
  const [after, setAfter] = useState<Row[]>();
  const [busy, setBusy] = useState(false);
  const own = kept?.columns === columns; // the kept one is this result

  // A part of the rows would show the rest as different.
  const withAll = async (done: (rows: Row[]) => void) => {
    setBusy(true);
    const rows = await readAll();
    setBusy(false);
    if (rows) done(rows);
    else onError('Результат прочитан не до конца: сравнивать можно только полные');
  };

  return (
    <>
      <button
        type="button"
        className={own ? 'active' : ''}
        disabled={busy}
        title={
          own
            ? 'Этот результат запомнен. Нажмите, чтобы забыть'
            : 'Запомнить результат, чтобы сравнить с ним другой: из любой вкладки и базы. Результат дочитывается до конца'
        }
        onClick={() => {
          if (own) keepResult(undefined);
          else
            void withAll((rows) => {
              keepResult({ columns, rows, source });
            });
        }}
      >
        {own ? 'Запомнен' : 'Запомнить'}
      </button>
      {kept && !own && (
        <button
          type="button"
          disabled={busy}
          title={`Сравнить с запомненным: ${kept.source}`}
          onClick={() => void withAll(setAfter)}
        >
          Сравнить
        </button>
      )}
      {kept && after && (
        <CompareResultsDialog
          before={kept}
          after={{ columns, rows: after }}
          onClose={() => {
            setAfter(undefined);
          }}
        />
      )}
    </>
  );
}
