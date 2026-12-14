// Split and join lists such as column lists: "a, b, c" to one item a line
// and back.

// splitItems splits text at top-level commas: commas inside parentheses,
// 'strings' and "quoted names" stay. Items are trimmed, empty ones dropped.
export function splitItems(text: string): string[] {
  const items: string[] = [];
  let depth = 0;
  let quote = '';
  let start = 0;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote) {
      if (c === quote) quote = '';
      continue;
    }
    if (c === "'" || c === '"') quote = c;
    else if (c === '(') depth++;
    else if (c === ')') depth = Math.max(0, depth - 1);
    else if (c === ',' && depth === 0) {
      items.push(text.slice(start, i));
      start = i + 1;
    }
  }
  items.push(text.slice(start));
  return items.map((s) => s.trim()).filter((s) => s !== '');
}

// splitList puts the items of a list one a line, each but the last ending
// with a comma; lines after the first start with indent.
export function splitList(text: string, indent: string): string {
  return splitItems(text).join(`,\n${indent}`);
}

// joinLines joins lines into one: "a,\nb\nc" → "a, b, c". A line that ends
// with a comma keeps it; others get one.
export function joinLines(text: string): string {
  const lines = text
    .split(/\r?\n/)
    .map((s) => s.trim())
    .filter((s) => s !== '');
  return lines.map((s, i) => (i === lines.length - 1 || s.endsWith(',') ? s : `${s},`)).join(' ');
}

// splitIndent is the indent of the lines after the first: the selection
// starts at column (1-based) of line. At the start of its text the line's
// own indent; inside it, spaces up to the column, to align the items.
export function splitIndent(line: string, column: number): string {
  const lead = /^\s*/.exec(line)?.[0] ?? '';
  return column - 1 <= lead.length ? lead : ' '.repeat(column - 1);
}
