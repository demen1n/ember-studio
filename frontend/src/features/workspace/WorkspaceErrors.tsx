import { ErrorBanner } from '../../shared/ErrorBanner';
import type { useDocClose } from './useDocClose';
import { type Doc, docTitle } from './useDocs';

interface WorkspaceErrorsProps {
  tabs: string; // not read or not saved
  onHideTabs: () => void;
  action: string;
  onHideAction: () => void;
  closing: ReturnType<typeof useDocClose>;
  docs: Doc[];
}

export function WorkspaceErrors({ closing, docs, ...p }: WorkspaceErrorsProps) {
  // The dialog that asks shows the error itself.
  const asking = docs.some((d) => d.id === closing.asking);
  const unclosed = asking ? undefined : docs.find((d) => d.id === closing.failed);
  return (
    <>
      {p.tabs && <ErrorBanner text={p.tabs} onHide={p.onHideTabs} />}
      {p.action && <ErrorBanner text={p.action} onHide={p.onHideAction} />}
      {closing.error && unclosed && (
        <ErrorBanner
          text={`Вкладка «${docTitle(unclosed)}» не закрыта: ${closing.error}`}
          onHide={closing.clearError}
        />
      )}
    </>
  );
}
