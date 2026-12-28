import { RoutineEditor } from '../routine-editor/RoutineEditor';
import type { Goto } from '../workspace/useDocs';
import { TableEditor } from '../table-editor/TableEditor';
import { ObjectCard } from './ObjectCard';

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
  onDebugProcedure: (name: string) => void;
  onRenamed: (docId: string, name: string) => void;
  onDirty: (docId: string, dirty: boolean) => void;
  onClose: (docId: string) => void;
}

const routineKinds = new Set(['procedure', 'function', 'package', 'trigger', 'view']);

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
    onDebugProcedure,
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
        onDebugProcedure={onDebugProcedure}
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
    <ObjectCard
      connId={connId}
      kind={kind}
      name={name}
      onOpenObject={onOpenObject}
      onDirty={(d) => {
        onDirty(docId, d);
      }}
    />
  );
}
