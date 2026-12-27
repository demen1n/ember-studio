import { EmptyState } from '../../shared/EmptyState';
import { LoadError } from '../../shared/LoadError';
import { ResultGrid, type Row } from '../results/ResultGrid';
import { TriggersTab } from '../table-editor/TriggersTab';
import { fieldColumns } from './columns';
import { useRelationDetails } from './useRelationDetails';

interface ViewDetailsProps {
  connId: string;
  name: string; // '' for a new view
  revision: string; // read again when it changes, e.g. after a compile
  show: 'fields' | 'triggers';
  onOpen: (kind: string, name: string) => void;
}

// ViewDetails lists what a view has besides its text.
export function ViewDetails({ connId, name, revision, show, onOpen }: ViewDetailsProps) {
  const { details, error, retry } = useRelationDetails(connId, 'view', name, revision);

  if (!name) return <EmptyState>Объект ещё не создан</EmptyState>;
  if (error) return <LoadError error={error} onRetry={retry} />;
  if (!details) return <EmptyState />;
  if (show === 'triggers') {
    return <TriggersTab connId={connId} list={details.triggers} onOpen={onOpen} />;
  }
  return (
    <div className="object-card">
      {details.description && <div className="object-header muted">{details.description}</div>}
      <div className="object-body">
        {/* The generated models are classes; the grid takes plain rows. */}
        <ResultGrid columns={fieldColumns} rows={details.fields as object[] as Row[]} />
      </div>
    </div>
  );
}
