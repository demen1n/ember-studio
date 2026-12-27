import { RoutineEditor } from '../routine-editor/RoutineEditor';
import type { Goto } from '../workspace/useDocs';
import { TableEditor } from '../table-editor/TableEditor';
import { DdlView } from './DdlView';
import { RelationCard } from './RelationCard';

interface ObjectViewProps {
  connId: string;
  docId: string;
  kind: string;
  name: string;
  goto?: Goto;
  prod: boolean;
  onOpenObject: (kind: string, name: string) => void;
  onImport: (table: string) => void;
  onRunProcedure: (name: string) => void;
  onRenamed: (docId: string, name: string) => void;
  onDirty: (docId: string, dirty: boolean) => void;
  onClose: (docId: string) => void;
}

const routineKinds = new Set(['procedure', 'function', 'package', 'trigger']);

export function ObjectView(props: ObjectViewProps) {
  const {
    connId,
    docId,
    kind,
    name,
    goto,
    prod,
    onOpenObject,
    onImport,
    onRunProcedure,
    onRenamed,
    onDirty,
    onClose,
  } = props;
  if (kind === 'table') {
    return (
      <TableEditor
        connId={connId}
        docId={docId}
        name={name}
        prod={prod}
        onOpenObject={onOpenObject}
        onImport={onImport}
        onRenamed={(n) => {
          onRenamed(docId, n);
        }}
        onDropped={() => {
          onDirty(docId, false);
          onClose(docId);
        }}
        onDirty={(d) => {
          onDirty(docId, d);
        }}
      />
    );
  }
  if (kind === 'view') {
    return <RelationCard connId={connId} name={name} onOpenObject={onOpenObject} />;
  }
  if (routineKinds.has(kind)) {
    return (
      <RoutineEditor
        connId={connId}
        docId={docId}
        kind={kind}
        name={name}
        goto={goto}
        onOpenObject={onOpenObject}
        onRunProcedure={onRunProcedure}
        onRenamed={(n) => {
          onRenamed(docId, n);
        }}
        onDirty={(d) => {
          onDirty(docId, d);
        }}
      />
    );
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
