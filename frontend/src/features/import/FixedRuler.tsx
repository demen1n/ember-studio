interface FixedRulerProps {
  lines: string[];
  bounds: number[];
  onToggle: (pos: number) => void;
}

// rulerMark marks every fifth and tenth position.
function rulerMark(i: number): string {
  if (i % 10 === 0) return String((i / 10) % 10);
  return i % 5 === 0 ? '+' : '·';
}

// FixedRuler shows the lines of a fixed-width file with the column bounds;
// a click on a character starts or stops a column there.
export function FixedRuler({ lines, bounds, onToggle }: FixedRulerProps) {
  const width = lines.reduce((m, l) => Math.max(m, l.length), 0) + 1;
  const marks = new Set(bounds);
  const cells = (text: string, n: number) =>
    Array.from({ length: n }, (_, i) => (
      <span
        key={i}
        className={marks.has(i) ? 'fixed-bound' : undefined}
        onClick={() => {
          if (i > 0) onToggle(i);
        }}
      >
        {text[i] ?? ' '}
      </span>
    ));
  return (
    <div className="fixed-ruler" title="Щелчок ставит или убирает границу столбца">
      <div className="fixed-line fixed-scale">
        {cells(Array.from({ length: width }, (_, i) => rulerMark(i)).join(''), width)}
      </div>
      {lines.map((l, i) => (
        <div key={i} className="fixed-line">
          {cells(l, width)}
        </div>
      ))}
    </div>
  );
}
