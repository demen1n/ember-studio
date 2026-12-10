import { useEffect, useState } from 'react';

import { BlobText, SaveBlob } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';
import type { BlobRef } from './blob';

interface BlobViewerProps {
  connId: string;
  docId: string;
  row: number;
  col: number;
  blob: BlobRef;
  onClose: () => void;
}

export function BlobViewer({ connId, docId, row, col, blob, onClose }: BlobViewerProps) {
  const [text, setText] = useState('');
  const [status, setStatus] = useState('');

  useEffect(() => {
    if (blob.blob !== 'text') {
      return;
    }
    BlobText(connId, docId, row, col).then(setText, (e: unknown) => {
      setStatus(errorText(e));
    });
  }, [connId, docId, row, col, blob.blob]);

  const save = () => {
    SaveBlob(connId, docId, row, col).then(
      (path) => {
        setStatus(path ? `Сохранено: ${path}` : '');
      },
      (e: unknown) => {
        setStatus(errorText(e));
      },
    );
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div
        className="modal blob-viewer"
        onClick={(e) => {
          e.stopPropagation();
        }}
      >
        <h2>
          BLOB, строка {row + 1}, {blob.blob === 'text' ? 'текст' : 'бинарные данные'}, {blob.size}{' '}
          байт
        </h2>
        {blob.blob === 'text' && <textarea readOnly value={text} />}
        {status && <div className="muted">{status}</div>}
        <div className="actions">
          <button type="button" onClick={save}>
            Сохранить в файл…
          </button>
          <span className="grow" />
          <button type="button" className="primary" onClick={onClose}>
            Закрыть
          </button>
        </div>
      </div>
    </div>
  );
}
