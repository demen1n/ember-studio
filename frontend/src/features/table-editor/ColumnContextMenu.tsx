import { ContextMenu } from '../../shared/ContextMenu';
import { columnMenu, type ColumnMenuActions } from './columnMenu';

interface ColumnContextMenuProps extends ColumnMenuActions {
  x: number;
  y: number;
  onClose: () => void;
}

export function ColumnContextMenu({ x, y, onClose, ...actions }: ColumnContextMenuProps) {
  return <ContextMenu x={x} y={y} items={columnMenu(actions)} onClose={onClose} />;
}
