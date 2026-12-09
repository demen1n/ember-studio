import { useState, type SubmitEvent } from 'react';

interface PasswordDialogProps {
  profileName: string;
  onSubmit: (password: string) => void;
  onCancel: () => void;
}

export function PasswordDialog({ profileName, onSubmit, onCancel }: PasswordDialogProps) {
  const [password, setPassword] = useState('');

  function submit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault();
    onSubmit(password);
  }

  return (
    <div className="modal-backdrop">
      <form className="modal" onSubmit={submit}>
        <h2>Пароль для «{profileName}»</h2>
        <input
          type="password"
          value={password}
          onChange={(e) => {
            setPassword(e.target.value);
          }}
          autoFocus
          autoComplete="off"
        />
        <div className="actions">
          <span className="grow" />
          <button type="button" onClick={onCancel}>
            Отмена
          </button>
          <button type="submit" className="primary">
            Подключиться
          </button>
        </div>
      </form>
    </div>
  );
}
