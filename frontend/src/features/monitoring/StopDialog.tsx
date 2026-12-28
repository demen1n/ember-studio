import { useState } from 'react';
import { Modal } from '../../shared/Modal';

import { errorText } from '../../shared/errors';
import { CancelStatement, DisconnectAttachment } from '../../wailsjs/go/api/App';

// StopTarget is what to stop: a connection or a running statement.
export interface StopTarget {
  kind: 'attachment' | 'statement';
  id: number;
  what: string; // who it is, or the text
}

interface StopDialogProps {
  connId: string;
  prod: boolean;
  target: StopTarget;
  onDone: () => void;
  onCancel: () => void;
}

// StopDialog asks before it disconnects somebody or cancels a statement.
export function StopDialog({ connId, prod, target, onDone, onCancel }: StopDialogProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const attachment = target.kind === 'attachment';
  const stop = () => {
    setBusy(true);
    const run = attachment ? DisconnectAttachment : CancelStatement;
    run(connId, target.id).then(onDone, (e: unknown) => {
      setBusy(false);
      setError(errorText(e));
    });
  };
  return (
    <Modal
      title={
        <>
          {attachment ? 'Отключить от базы?' : 'Прервать запрос?'}
          {prod && ' (PROD)'}
        </>
      }
      alert
      onClose={onCancel}
    >
      <div>{target.what}</div>
      <div className="muted">
        {attachment
          ? 'Сервер закроет подключение и откатит его незавершённые транзакции.'
          : 'Запрос завершится с ошибкой. Подключение и транзакция останутся.'}
      </div>
      {error && <div className="tree-error">{error}</div>}
      <div className="actions">
        <span className="grow" />
        <button type="button" className="danger" disabled={busy} onClick={stop}>
          {attachment ? 'Отключить' : 'Прервать'}
        </button>
        <button type="button" autoFocus onClick={onCancel}>
          Отмена
        </button>
      </div>
    </Modal>
  );
}
