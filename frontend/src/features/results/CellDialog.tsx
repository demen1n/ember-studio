import { useEffect, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Modal } from '../../shared/Modal';
import {
  BlobImage,
  BlobText,
  OpenTextFile,
  PickBlobFile,
  SaveBlob,
  SaveTextFile,
} from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { param, withLinesOf } from '../data-editor/model';
import { type FileRef, isBlobRef, isFileRef, sizeText } from './blob';

// CellTarget is a cell shown whole; row is its index in the result, for a
// BLOB that is still on the Go side.
export interface CellTarget {
  row: number;
  col: number;
  title: string;
  value: unknown;
}

interface CellDialogProps {
  connId: string;
  docId: string;
  target: CellTarget;
  edit?: 'text' | 'file'; // what may be put into the cell; undefined to look only
  onApply?: (v: string | FileRef | null) => void;
  onClose: () => void;
}

// CellDialog shows a long text, a BLOB or a picture of a cell, saves it to a
// file and, in an editable grid, changes it.
export function CellDialog({ connId, docId, target, edit, onApply, onClose }: CellDialogProps) {
  const { value, row, col } = target;
  const blob = isBlobRef(value) ? value : undefined;
  const file = isFileRef(value) ? value : undefined;
  const binary = blob?.blob === 'binary' || file !== undefined || edit === 'file';
  const [text, setText] = useState(blob || file ? '' : (param(value) ?? ''));
  const [before, setBefore] = useState(text); // as read
  const [edited, setEdited] = useState(false);
  const [image, setImage] = useState('');
  const [loading, setLoading] = useState(blob !== undefined);
  const [error, setError] = useState('');
  const [note, setNote] = useState('');
  const kind = blob?.blob;

  useEffect(() => {
    if (!kind) return;
    let gone = false;
    const read =
      kind === 'binary'
        ? BlobImage(connId, docId, row, col).then((url) => {
            if (!gone) setImage(url);
          })
        : BlobText(connId, docId, row, col).then((t) => {
            if (gone) return;
            setText(t);
            setBefore(t);
          });
    read
      .catch((e: unknown) => {
        if (!gone) setError(errorText(e));
      })
      .finally(() => {
        if (!gone) setLoading(false);
      });
    return () => {
      gone = true;
    };
  }, [kind, connId, docId, row, col]);

  const run = (action: () => Promise<unknown>) => {
    setNote('');
    action().catch((e: unknown) => {
      setNote(errorText(e));
    });
  };
  const save = () => {
    run(async () => {
      const path = await (blob && !edited
        ? SaveBlob(connId, docId, row, col)
        : SaveTextFile(withLinesOf(before, text)));
      if (path) setNote(`Сохранено: ${path}`);
    });
  };
  const load = () => {
    run(() =>
      edit === 'file'
        ? PickBlobFile(connId).then((f: api.PickedFile | null) => {
            if (f) onApply?.({ file: f.token, name: f.name, size: f.size });
          })
        : OpenTextFile().then((f: api.ScriptFile | null) => {
            if (!f) return;
            setText(f.text);
            setEdited(true);
          }),
    );
  };
  const apply = () => {
    if (edited) onApply?.(withLinesOf(before, text));
    else if (value === null || value === undefined) onApply?.('');
    else onClose(); // the text is as it was
  };

  const about = blob
    ? ` · ${binary ? 'двоичные данные' : 'текст'}, ${sizeText(blob.size)}`
    : file
      ? ` · файл ${file.name}, ${sizeText(file.size)}`
      : '';
  return (
    <Modal
      title={target.title + about}
      className="modal-wide blob-viewer"
      keepsInput
      onClose={onClose}
    >
      {error && <div className="tree-error">{error}</div>}
      {!binary && (
        <textarea
          value={text}
          readOnly={edit !== 'text' || loading || !!error}
          onChange={(e) => {
            setText(e.target.value);
            setEdited(true);
          }}
        />
      )}
      {image && (
        <div className="blob-image">
          <img src={image} alt={target.title} />
        </div>
      )}
      {binary && !image && !loading && !error && (
        <div className="muted">
          {file
            ? 'Файл попадёт в базу, когда вы сохраните строки.'
            : blob
              ? 'Это не картинка: содержимое можно сохранить в файл.'
              : 'Пусто.'}
        </div>
      )}
      {note && <div className="muted">{note}</div>}
      <div className="actions">
        <button type="button" disabled={loading || !!error || (binary && !blob)} onClick={save}>
          Сохранить в файл…
        </button>
        {edit && (
          <>
            <button type="button" disabled={loading} onClick={load}>
              Загрузить из файла…
            </button>
            <button
              type="button"
              onClick={() => {
                onApply?.(null);
              }}
            >
              NULL
            </button>
          </>
        )}
        <span className="grow" />
        {edit === 'text' && (
          <button type="button" className="primary" disabled={loading || !!error} onClick={apply}>
            Применить
          </button>
        )}
        <button type="button" onClick={onClose} autoFocus>
          {edit === 'text' ? 'Отмена' : 'Закрыть'}
        </button>
      </div>
    </Modal>
  );
}
