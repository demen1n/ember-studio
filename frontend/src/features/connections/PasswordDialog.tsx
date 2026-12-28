import { useState } from 'react';
import { Modal } from '../../shared/Modal';

interface PasswordDialogProps {
  profileName: string;
  onSubmit: (password: string) => void;
  onCancel: () => void;
}

export function PasswordDialog({ profileName, onSubmit, onCancel }: PasswordDialogProps) {
  const [password, setPassword] = useState('');

  return (
    <Modal
      title={<>Пароль для «{profileName}»</>}
      onClose={onCancel}
      onSubmit={() => {
        onSubmit(password);
      }}
    >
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
    </Modal>
  );
}
