import { useEffect, useState } from 'react';

import { MonitorStatement } from '../../wailsjs/go/api/App';
import type { monitor } from '../../wailsjs/go/models';

interface StatementDetailProps {
  connId: string;
  statement: monitor.Statement;
}

// StatementDetail shows the whole text of a statement and its plan. The
// list has only the beginning; it stays when the statement ends meanwhile.
export function StatementDetail({ connId, statement }: StatementDetailProps) {
  const { id } = statement;
  const [text, setText] = useState<monitor.StatementText>();
  const [gone, setGone] = useState(false);

  useEffect(() => {
    let current = true;
    MonitorStatement(connId, id).then(
      (t) => {
        if (current) setText(t);
      },
      () => {
        if (current) setGone(true);
      },
    );
    return () => {
      current = false;
    };
  }, [connId, id]);

  return (
    <>
      {gone && <div className="te-empty">Запрос уже завершён: показано начало текста</div>}
      <pre>{text?.sql ?? statement.sql}</pre>
      {text?.plan && <pre className="muted">{text.plan}</pre>}
    </>
  );
}
