// Column bounds of a fixed-width file: character positions where the
// second, third... column starts.

// toggleBound adds a bound or takes it away, keeping them sorted.
export function toggleBound(bounds: number[], pos: number): number[] {
  return bounds.includes(pos)
    ? bounds.filter((b) => b !== pos)
    : [...bounds, pos].sort((a, b) => a - b);
}

// parseBounds reads "10, 20 35" as bounds: positive, sorted, unique.
export function parseBounds(text: string): number[] {
  const nums = text
    .split(/[\s,;]+/)
    .map(Number)
    .filter((n) => Number.isInteger(n) && n > 0);
  return [...new Set(nums)].sort((a, b) => a - b);
}
