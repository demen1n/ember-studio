import { useEffect, useState } from 'react';

import { seconds } from './summary';

// RunningNote tells for how long a statement runs; mount it with the run.
export function RunningNote({ cancelling }: { cancelling: boolean }) {
  const [started] = useState(() => performance.now());
  const [ms, setMs] = useState(0);
  useEffect(() => {
    const timer = window.setInterval(() => {
      setMs(performance.now() - started);
    }, 500);
    return () => {
      window.clearInterval(timer);
    };
  }, [started]);
  return (
    <span className="stats">
      {cancelling ? 'Отменяется…' : 'Выполняется…'}
      {ms >= 1000 && ` ${seconds(ms)}`}
    </span>
  );
}
