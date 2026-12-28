import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import type { RunError } from './useSqlRunner';

interface ErrorViewProps {
  error: RunError;
  onShow: (offset: number) => void; // the place in the text
}

// ErrorView is shown instead of the result of a statement that failed.
export function ErrorView({ error, onShow }: ErrorViewProps) {
  const { message, codes, at } = error;
  return (
    <div className="sql-error" role="alert">
      <div className="sql-error-head">
        <strong>Не выполнено</strong>
        {codes && <span className="codes">{codes}</span>}
        <span className="grow" />
        {at !== undefined && (
          <button
            type="button"
            onClick={() => {
              onShow(at);
            }}
          >
            К строке
          </button>
        )}
        <button
          type="button"
          onClick={() => {
            void ClipboardSetText([codes, message].filter(Boolean).join('\n'));
          }}
        >
          Копировать
        </button>
      </div>
      <pre>{message}</pre>
    </div>
  );
}
