import { Component, type ReactNode } from 'react';

import { errorText } from './errors';
import { report } from './report';

interface ErrorBoundaryProps {
  where: string; // for the log
  title: string;
  hint?: string; // what is kept and what is lost
  action?: string;
  hidden?: boolean;
  // onRestart runs on the button. With restartKey it is all the button does:
  // the view comes back when the key changes.
  onRestart?: () => void;
  restartKey?: number;
  // restarted is true for a view that started again after a crash.
  children: (restarted: boolean) => ReactNode;
}

interface ErrorBoundaryState {
  error?: { text: string };
  restarted: boolean;
}

// ErrorBoundary shows an error in place of a view that failed to render:
// without it React removes the whole window.
export class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  override state: ErrorBoundaryState = { restarted: false };

  static getDerivedStateFromError(e: unknown): Partial<ErrorBoundaryState> {
    return { error: { text: errorText(e) } };
  }

  override componentDidCatch(e: unknown) {
    report(`render ${this.props.where}`, e);
  }

  override componentDidUpdate(prev: ErrorBoundaryProps) {
    if (this.state.error && prev.restartKey !== this.props.restartKey) this.clear();
  }

  clear() {
    this.setState({ error: undefined, restarted: true });
  }

  restart = () => {
    this.props.onRestart?.();
    if (this.props.restartKey === undefined) this.clear();
  };

  override render() {
    const { title, hint, action = 'Перезапустить', hidden, children } = this.props;
    const { error, restarted } = this.state;
    if (!error) return children(restarted);
    return (
      <div className="crashed" role="alert" hidden={hidden}>
        <strong>{title}</strong>
        <div className="crashed-text">{error.text}</div>
        {hint && <div className="muted">{hint}</div>}
        <div className="muted">Подробности записаны в лог.</div>
        <button type="button" className="primary" onClick={this.restart}>
          {action}
        </button>
      </div>
    );
  }
}
