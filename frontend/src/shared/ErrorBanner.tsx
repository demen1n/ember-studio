import { ClipboardSetText } from '../wailsjs/runtime/runtime';

interface ErrorBannerProps {
  text: string;
  onHide?: () => void; // undefined: it goes with its cause
}

// ErrorBanner tells at the top about something that failed.
export function ErrorBanner({ text, onHide }: ErrorBannerProps) {
  return (
    <div className="error-banner" role="alert">
      <span className="error-banner-text">{text}</span>
      <button type="button" onClick={() => void ClipboardSetText(text)}>
        Копировать
      </button>
      {onHide && (
        <button type="button" onClick={onHide}>
          Скрыть
        </button>
      )}
    </div>
  );
}
