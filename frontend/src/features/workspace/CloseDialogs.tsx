import { StopScriptDialog } from '../script-runner/StopScriptDialog';
import { CloseTxDialog } from './CloseTxDialog';
import { DiscardDialog } from './DiscardDialog';
import type { useDocClose } from './useDocClose';
import { type Doc, docTitle } from './useDocs';

interface CloseDialogsProps {
  closing: ReturnType<typeof useDocClose>;
  docs: Doc[];
}

// CloseDialogs ask before a tab with something to lose is closed.
export function CloseDialogs({ closing, docs }: CloseDialogsProps) {
  const asking = docs.find((d) => d.id === closing.asking);
  const stopping = docs.find((d) => d.id === closing.stopping);
  return (
    <>
      {(asking?.type === 'object' || asking?.type === 'script' || asking?.type === 'import') && (
        <DiscardDialog
          title={docTitle(asking)}
          message={
            asking.type === 'import'
              ? 'Идёт загрузка: она будет остановлена, незафиксированная пачка отменена.'
              : asking.type === 'script'
                ? 'Скрипт не сохранён в файл, изменения пропадут.'
                : asking.kind === 'table'
                  ? 'Изменения таблицы не применены и пропадут.'
                  : asking.kind === 'exception'
                    ? 'Новый текст исключения не применён и пропадёт.'
                    : 'Изменения не скомпилированы и пропадут.'
          }
          onDiscard={closing.discard}
          onCancel={closing.cancel}
        />
      )}
      {stopping && (
        <StopScriptDialog
          title={docTitle(stopping)}
          query={closing.stoppingQuery}
          debugging={stopping.type === 'debug'}
          onStop={closing.acceptStop}
          onCancel={closing.cancelStop}
        />
      )}
      {asking?.type === 'sql' && (
        <CloseTxDialog
          title={docTitle(asking)}
          error={closing.error}
          onCommit={closing.commit}
          onRollback={closing.rollback}
          onCancel={closing.cancel}
        />
      )}
    </>
  );
}
