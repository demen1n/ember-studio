// The cells chosen in a grid to copy. AG Grid Community has no ranges.
// Rows and columns are numbers in the order on the screen.
export interface CellPos {
  row: number;
  col: number;
}

export interface CellRange {
  from: CellPos; // stays where the choice began
  to: CellPos;
}

export interface Box {
  top: number;
  bottom: number; // Infinity: to the end of the result, read or not
  left: number;
  right: number;
}

export const boxOf = ({ from, to }: CellRange): Box => ({
  top: Math.min(from.row, to.row),
  bottom: Math.max(from.row, to.row),
  left: Math.min(from.col, to.col),
  right: Math.max(from.col, to.col),
});

export const inBox = (b: Box, { row, col }: CellPos) =>
  row >= b.top && row <= b.bottom && col >= b.left && col <= b.right;

const steps: Partial<Record<string, [number, number]>> = {
  ArrowUp: [-1, 0],
  ArrowDown: [1, 0],
  ArrowLeft: [0, -1],
  ArrowRight: [0, 1],
};

// step moves pos by an arrow key inside of a grid of rows × cols, to its
// edge with `far`; undefined for other keys.
export function step(
  pos: CellPos,
  key: string,
  rows: number,
  cols: number,
  far: boolean,
): CellPos | undefined {
  const d = steps[key];
  if (!d) return undefined;
  const [down, right] = d;
  const move = (at: number, by: number, count: number) => {
    if (by === 0) return at;
    const last = Math.max(0, count - 1);
    if (far) return by < 0 ? 0 : last;
    return Math.min(last, Math.max(0, at + by));
  };
  return { row: move(pos.row, down, rows), col: move(pos.col, right, cols) };
}
