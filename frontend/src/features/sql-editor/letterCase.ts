// Upper and lower case of a part of an SQL text.

// What the case must not change: comments, q'{strings}', 'strings' and
// "quoted names". An unclosed one runs to the end of the text.
const kept = new RegExp(
  [
    String.raw`--[^\r\n]*`,
    String.raw`/\*[\s\S]*?(?:\*/|$)`,
    String.raw`(?<![\w$])q'(?:\{[\s\S]*?(?:\}'|$)|\([\s\S]*?(?:\)'|$)|\[[\s\S]*?(?:\]'|$)|<[\s\S]*?(?:>'|$)|([^{(\[<])[\s\S]*?(?:\1'|$))`,
    String.raw`'[^']*(?:''[^']*)*(?:'|$)`,
    String.raw`"[^"]*(?:""[^"]*)*(?:"|$)`,
  ].join('|'),
  'gi',
);

// changeCase returns text[start, end) in upper or lower case. It takes the
// whole text: the part may begin inside a comment or a string.
export function changeCase(text: string, start: number, end: number, upper: boolean): string {
  const change = (from: number, to: number) => {
    const s = text.slice(Math.max(from, start), Math.min(to, end));
    return upper ? s.toUpperCase() : s.toLowerCase();
  };
  let out = '';
  let pos = 0;
  for (const m of text.matchAll(kept)) {
    if (m.index >= end) break;
    const stop = m.index + m[0].length;
    if (m.index > start) out += change(pos, m.index);
    if (stop > start) out += text.slice(Math.max(m.index, start), Math.min(stop, end));
    pos = stop;
  }
  return pos < end ? out + change(pos, end) : out;
}
