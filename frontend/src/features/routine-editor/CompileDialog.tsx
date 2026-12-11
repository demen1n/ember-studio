import { DiffEditor } from '@monaco-editor/react';

import type { meta } from '../../wailsjs/go/models';
import { type Review, routineText } from './useRoutine';
import { useMonacoTheme } from '../../app/theme';

interface CompileDialogProps {
  review: Review;
  edited: string;
  onCompile: () => void;
  onTakeServer: (r: meta.Routine) => void;
  onCancel: () => void;
}

// CompileDialog shows the difference with the server version before a
// compile and warns when somebody changed the object meanwhile.
export function CompileDialog({
  review,
  edited,
  onCompile,
  onTakeServer,
  onCancel,
}: CompileDialogProps) {
  const monacoTheme = useMonacoTheme();
  const { server, changed } = review;
  const original = server
    ? routineText(
        server.parts.map((p) => p.sql),
        server.trigger,
      )
    : '';
  return (
    <div className="modal-backdrop">
      <div className="modal modal-wide">
        <h2>Компилировать?</h2>
        {changed && (
          <div className="warn-banner">
            {server
              ? 'Объект изменили на сервере после открытия. Слева — текущая версия на сервере: компиляция её перезапишет.'
              : 'Объект удалили на сервере после открытия. Компиляция создаст его заново.'}
          </div>
        )}
        <div className="diff-labels muted">
          <span>На сервере</span>
          <span>В редакторе</span>
        </div>
        <div className="diff-view">
          <DiffEditor
            language="sql"
            theme={monacoTheme}
            original={original}
            modified={edited}
            options={{
              readOnly: true,
              renderSideBySide: true,
              minimap: { enabled: false },
              automaticLayout: true,
            }}
          />
        </div>
        <div className="actions">
          {changed && server && (
            <button
              type="button"
              onClick={() => {
                onTakeServer(server);
              }}
            >
              Взять версию с сервера
            </button>
          )}
          <span className="grow" />
          <button type="button" className="primary" onClick={onCompile}>
            Компилировать
          </button>
          <button type="button" onClick={onCancel} autoFocus>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
