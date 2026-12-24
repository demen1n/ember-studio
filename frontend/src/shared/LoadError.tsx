interface LoadErrorProps {
  error: string;
  busy?: boolean; // it is being read again
  onRetry: () => void;
}

// LoadError stands in for what could not be read, with a way to try again.
export function LoadError({ error, busy, onRetry }: LoadErrorProps) {
  return (
    <div className="load-error" role="alert">
      <span>{error}</span>
      <button type="button" disabled={busy} onClick={onRetry}>
        Повторить
      </button>
    </div>
  );
}
