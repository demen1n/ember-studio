import { Icon } from '../../shared/Icon';
import type { DataEditor } from './DataGrid';
import { ReadTx } from './ReadTx';

interface DataToolbarProps {
  ed: DataEditor;
  readOnly: boolean;
  txOpen?: boolean; // the data tab of a table shows and ends its transaction
  onAdd: () => void;
  onDelete: () => void;
  onNull: () => void;
  onOpen: () => void; // the focused cell
  onSave: () => void;
  onReload: () => void;
}

// DataToolbar edits the rows of a DataGrid, saves and reads them again.
export function DataToolbar(p: DataToolbarProps) {
  const { ed, readOnly, txOpen } = p;
  const why = ed.src?.readOnly;
  return (
    <div className="toolbar data-toolbar">
      {readOnly ? (
        <span className="muted">{why ? `только чтение: ${why}` : ''}</span>
      ) : (
        <>
          <button type="button" onClick={p.onAdd}>
            <Icon name="plus" />
            Строка
          </button>
          <button
            type="button"
            title="Пометить выбранные строки на удаление (повторно — снять)"
            onClick={p.onDelete}
          >
            Удалить
          </button>
          <button type="button" title="Записать NULL в текущую ячейку" onClick={p.onNull}>
            NULL
          </button>
        </>
      )}
      <button
        type="button"
        title="Открыть текущую ячейку: длинный текст, BLOB, картинку"
        onClick={p.onOpen}
      >
        Открыть…
      </button>
      {!readOnly && (
        <>
          <button
            type="button"
            className="primary"
            disabled={ed.pending === 0 || ed.busy}
            title={txOpen !== undefined ? 'Ctrl+Alt+C' : undefined}
            onClick={p.onSave}
          >
            Сохранить{ed.pending > 0 ? ` (${String(ed.pending)})` : ''}
          </button>
          <button
            type="button"
            disabled={ed.pending === 0 || ed.busy}
            title={
              txOpen !== undefined
                ? 'Ctrl+Alt+R: отменить правки и завершить транзакцию'
                : undefined
            }
            onClick={ed.revert}
          >
            Отменить правки
          </button>
        </>
      )}
      <button
        type="button"
        disabled={ed.busy || ed.pending > 0}
        onClick={p.onReload}
        title="Перечитать"
        aria-label="Перечитать"
      >
        <Icon name="refresh" />
      </button>
      {txOpen !== undefined && <ReadTx open={txOpen} busy={ed.busy} onEnd={ed.endTx} />}
      {ed.status && (
        <span className={ed.status.ok ? 'status-ok' : 'status-error'} title={ed.status.text}>
          {ed.status.text}
        </span>
      )}
    </div>
  );
}
