// fuzzyMatch reports whether every character of query appears in text in
// order, case-insensitively: "cstord" matches "CUSTOMER_ORDERS".
export function fuzzyMatch(text: string, query: string): boolean {
  if (query === '') return true;
  const t = text.toLowerCase();
  const q = query.toLowerCase();
  let i = 0;
  for (const ch of t) {
    if (ch === q[i]) i++;
    if (i === q.length) return true;
  }
  return false;
}
