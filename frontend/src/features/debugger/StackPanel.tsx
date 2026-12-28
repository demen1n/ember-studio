import type { stepper as dbg } from '../../wailsjs/go/models';

interface StackPanelProps {
  frames: dbg.Frame[];
  level: number;
  onPick: (level: number) => void;
}

// StackPanel lists the calls under way, the current one first; a click shows
// the source and the variables of a caller.
export function StackPanel({ frames, level, onPick }: StackPanelProps) {
  return (
    <ul className="debug-stack" aria-label="Стек вызовов">
      {frames.map((f, i) => (
        <li key={frames.length - i}>
          <button
            type="button"
            className="quiet"
            aria-current={i === level}
            onClick={() => {
              onPick(i);
            }}
          >
            {f.name}
            {f.at && <span className="muted"> строка {f.at.start.line}</span>}
          </button>
        </li>
      ))}
    </ul>
  );
}
