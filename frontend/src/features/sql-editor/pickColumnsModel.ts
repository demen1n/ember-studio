// Span is a run of marked items of the completion list, both ends included.
export interface Span {
  anchor: number; // where the marking began
  focus: number;
}

export const inSpan = ({ anchor, focus }: Span, i: number) =>
  i >= Math.min(anchor, focus) && i <= Math.max(anchor, focus);

// extend moves the end of the span by a step. It does not leave the columns:
// there is nothing to mark at the edge of the list or in a table name.
export function extend(span: Span, by: -1 | 1, isColumn: (i: number) => boolean): Span {
  const focus = span.focus + by;
  return isColumn(focus) ? { ...span, focus } : span;
}

const qualifierRe = /(?:[\p{L}_][\p{L}\p{N}_$]*|"(?:[^"]|"")+")\s*\.\s*$/u;

// columnList is the text for the marked columns. The alias before the cursor,
// if there is one, belongs to the first of them: the others get it too.
export function columnList(before: string, columns: string[]) {
  const alias = (qualifierRe.exec(before)?.[0] ?? '').replace(
    /\s/g,
    (s, at: number, all: string) => (all.startsWith('"') && at < all.lastIndexOf('"') ? s : ''),
  );
  return columns.join(`, ${alias}`);
}
