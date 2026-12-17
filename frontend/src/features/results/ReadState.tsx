import { rowsText } from './numbers';

interface ReadStateProps {
  count: number;
  done: boolean;
  reading: boolean;
  paused: boolean;
  failed: string;
  partial: string; // what counts only the rows read so far, '' for nothing
  onReadAll: () => void;
  onStop: () => void;
}

// ReadState tells how much of a result is read and reads the rest.
export function ReadState(p: ReadStateProps) {
  if (p.reading) {
    return (
      <>
        Чтение… прочитано строк: {rowsText(p.count)}
        <button type="button" onClick={p.onStop}>
          Прервать
        </button>
      </>
    );
  }
  if (p.paused) {
    return (
      <span className="confirm">
        Прочитано строк: {rowsText(p.count)}, это ещё не всё. Дальше может не хватить памяти.
        <button type="button" className="primary" onClick={p.onReadAll}>
          Продолжить
        </button>
        <button type="button" onClick={p.onStop}>
          Остановиться
        </button>
      </span>
    );
  }
  // The cursor closes with the transaction.
  const closed = p.failed.includes('no open result');
  return (
    <>
      <span>
        Прочитано строк: {rowsText(p.count)}
        {!p.done && ' · есть ещё'}
      </span>
      {!p.done && !closed && (
        <button type="button" onClick={p.onReadAll}>
          Загрузить все
        </button>
      )}
      {p.partial && !p.done && <span className="status-warn">{p.partial}</span>}
      {p.failed && !p.done && (
        <span className="status-error">
          {closed
            ? 'Транзакция завершена, остаток не прочитать: выполните запрос заново'
            : `Дочитать не удалось: ${p.failed}`}
        </span>
      )}
    </>
  );
}
