import { Icon } from '../../shared/Icon';
import { CellView, type CellViewProps } from '../results/CellView';

interface LookupCellProps extends CellViewProps {
  onLookup: (row: number, col: number) => void;
}

// LookupCell is a cell of a foreign key: the value and a button that opens
// the rows of the referenced table.
export function LookupCell({ onLookup, ...cell }: LookupCellProps) {
  return (
    <span className="cell-lookup">
      <span className="value">
        <CellView {...cell} />
      </span>
      <button
        type="button"
        tabIndex={-1}
        title="Строки связанной таблицы (F4)"
        aria-label="Строки связанной таблицы"
        onClick={() => {
          onLookup(cell.node.rowIndex ?? 0, cell.col);
        }}
      >
        <Icon name="down" size={14} />
      </button>
    </span>
  );
}
