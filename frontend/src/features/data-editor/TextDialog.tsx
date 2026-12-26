import { useEffect, useState } from 'react';

import { BlobText } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';
import { isBlobRef } from '../results/blob';
import { param, withLinesOf } from './model';

// TextTarget is the cell the dialog edits; row is its index in the result
// for a BLOB that is still on the Go side.
export interface TextTarget {
  rowId: string;
  row: number;
  col: number;
  title: string;
  value: unknown;
}

interface TextDialogProps {
  connId: string;
  docId: string;
  target: TextTarget;
  readOnly: boolean;
  onApply: (v: string | null) => void;
  onClose: () => void;
}

// TextDialog edits a long text or a text BLOB of a cell.
export function TextDialog({ connId, docId, target, readOnly, onApply, onClose }: TextDialogProps) {
  const blob = isBlobRef(target.value);
  const [text, setText] = useState(blob ? '' : (param(target.value) ?? ''));
  const [before, setBefore] = useState(text); // as read
  const [edited, setEdited] = useState(false);
  const [loading, setLoading] = useState(blob);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!blob) return;
    BlobText(connId, docId, target.row, target.col)
      .then(
        (t) => {
          setText(t);
          setBefore(t);
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      )
      .finally(() => {
        setLoading(false);
      });
  }, [blob, connId, docId, target.row, target.col]);

  return (
    <div className="modal-backdrop">
      <div className="modal modal-wide blob-viewer">
        <h2>{target.title}</h2>
        {error && <div className="tree-error">{error}</div>}
        <textarea
          value={text}
          readOnly={readOnly || loading || !!error}
          onChange={(e) => {
            setText(e.target.value);
            setEdited(true);
          }}
        />
        <div className="actions">
          {!readOnly && (
            <button
              type="button"
              onClick={() => {
                onApply(null);
              }}
            >
              NULL
            </button>
          )}
          <span className="grow" />
          {!readOnly && (
            <button
              type="button"
              className="primary"
              disabled={loading || !!error}
              onClick={() => {
                if (edited) onApply(withLinesOf(before, text));
                else if (target.value === null || target.value === undefined) onApply('');
                else onClose(); // the text is as it was
              }}
            >
              Применить
            </button>
          )}
          <button type="button" onClick={onClose} autoFocus>
            {readOnly ? 'Закрыть' : 'Отмена'}
          </button>
        </div>
      </div>
    </div>
  );
}
