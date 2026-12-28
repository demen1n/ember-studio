import {
  type ReactNode,
  type SubmitEvent,
  useEffect,
  useEffectEvent,
  useId,
  useLayoutEffect,
  useRef,
  useState,
} from 'react';

import { focusables, isShown, nextFocus } from './modals';

interface ModalProps {
  title?: ReactNode;
  label?: string; // in place of a title
  alert?: boolean; // a question or a warning, not a form
  className?: string;
  // onClose answers Escape; without it Escape does nothing.
  onClose?: () => void;
  // keepsInput asks for a second Escape once something was typed.
  keepsInput?: boolean;
  onSubmit?: () => void; // makes it a form
  children: ReactNode;
}

// Modal is the frame of a dialog: Escape closes it, Tab stays inside, and the
// focus goes back to where it was.
export function Modal(props: ModalProps) {
  const { title, label, alert, className = '', onClose, keepsInput, onSubmit, children } = props;
  const backdrop = useRef<HTMLDivElement>(null);
  const [before] = useState(() => document.activeElement); // autoFocus comes later
  const [typed, setTyped] = useState(false);
  const [warned, setWarned] = useState(false);
  const titleId = useId();

  useLayoutEffect(() => {
    const root = backdrop.current;
    const box = root?.firstElementChild;
    if (root && !root.contains(document.activeElement) && box instanceof HTMLElement) box.focus();
    return () => {
      // Who closed the dialog may have moved the focus already.
      const now = document.activeElement;
      if (now && now !== document.body && !root?.contains(now)) return;
      if (before instanceof HTMLElement && before.isConnected) before.focus();
    };
  }, [before]);

  const onKey = useEffectEvent((e: KeyboardEvent) => {
    const root = backdrop.current;
    if (e.defaultPrevented || e.isComposing || !root || !isShown(root)) return;
    // Of several only the last one answers.
    if ([...document.querySelectorAll('.modal-backdrop')].filter(isShown).at(-1) !== root) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      if (keepsInput && typed && !warned) setWarned(true);
      else onClose?.();
    }
    if (e.key === 'Tab') {
      const list = focusables(root);
      const at = list.findIndex((x) => x === document.activeElement);
      const to = nextFocus(list.length, at, e.shiftKey);
      if (to === undefined) return;
      e.preventDefault();
      list[to]?.focus();
    }
  });
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      onKey(e);
    };
    window.addEventListener('keydown', key);
    return () => {
      window.removeEventListener('keydown', key);
    };
  }, []);

  const box = {
    className: `modal ${className}`.trim(),
    role: alert ? 'alertdialog' : 'dialog',
    'aria-modal': true,
    'aria-label': label,
    'aria-labelledby': title === undefined ? undefined : titleId,
    tabIndex: -1,
    onInput: () => {
      setTyped(true);
      setWarned(false);
    },
  };
  const content = (
    <>
      {title !== undefined && <h2 id={titleId}>{title}</h2>}
      {children}
      {warned && (
        <div className="muted" role="status">
          Введённое пропадёт. Нажмите Esc ещё раз, чтобы закрыть окно.
        </div>
      )}
    </>
  );
  return (
    <div ref={backdrop} className="modal-backdrop">
      {onSubmit ? (
        <form
          {...box}
          onSubmit={(e: SubmitEvent<HTMLFormElement>) => {
            e.preventDefault();
            onSubmit();
          }}
        >
          {content}
        </form>
      ) : (
        <div {...box}>{content}</div>
      )}
    </div>
  );
}
