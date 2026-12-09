import { DdlView } from './DdlView';
import { RelationCard } from './RelationCard';

interface ObjectViewProps {
  connId: string;
  kind: string;
  name: string;
}

export function ObjectView({ connId, kind, name }: ObjectViewProps) {
  if (kind === 'table' || kind === 'view') {
    return <RelationCard connId={connId} kind={kind} name={name} />;
  }
  return (
    <div className="object-card">
      <div className="object-header">
        <strong>{name}</strong> <span className="muted">{kind}</span>
      </div>
      <div className="object-body">
        <DdlView connId={connId} kind={kind} name={name} />
      </div>
    </div>
  );
}
