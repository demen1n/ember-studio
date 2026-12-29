import { useState } from 'react';

import { TestConnection } from '../../wailsjs/go/api/App';
import { api } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { Modal } from '../../shared/Modal';
import { envs } from './env';
import { TxFields } from './TxFields';

const charsets = ['UTF8', 'WIN1251', 'NONE'];

interface ProfileFormProps {
  initial?: api.Profile;
  onSave: (input: api.ProfileInput) => Promise<unknown>;
  onCancel: () => void;
}

type Status =
  | { kind: 'idle' }
  | { kind: 'busy' }
  | { kind: 'ok'; text: string }
  | { kind: 'error'; text: string };

function emptyInput(): api.ProfileInput {
  return api.ProfileInput.createFrom({
    host: 'localhost',
    port: 3050,
    user: 'SYSDBA',
    charset: 'UTF8',
    env: 'dev',
    password: '',
  });
}

function fromProfile(p: api.Profile): api.ProfileInput {
  const input = api.ProfileInput.createFrom(p);
  input.password = '';
  return input;
}

export function ProfileForm({ initial, onSave, onCancel }: ProfileFormProps) {
  const [form, setForm] = useState(() => (initial ? fromProfile(initial) : emptyInput()));
  const [status, setStatus] = useState<Status>({ kind: 'idle' });

  function set<K extends keyof api.ProfileInput>(key: K, value: api.ProfileInput[K]) {
    setForm((f) => {
      const next = api.ProfileInput.createFrom(f);
      next[key] = value;
      return next;
    });
  }

  async function test() {
    setStatus({ kind: 'busy' });
    try {
      const info = await TestConnection(form);
      setStatus({
        kind: 'ok',
        text: `Firebird ${info.version}, ODS ${info.ods}, кодировка базы ${info.charset}, ${info.cipher ? `шифрование ${info.cipher}` : 'без шифрования'}`,
      });
    } catch (e) {
      setStatus({ kind: 'error', text: errorText(e) });
    }
  }

  async function submit() {
    setStatus({ kind: 'busy' });
    try {
      await onSave(form);
    } catch (err) {
      setStatus({ kind: 'error', text: errorText(err) });
    }
  }

  const busy = status.kind === 'busy';

  return (
    <Modal
      title={initial ? 'Подключение' : 'Новое подключение'}
      className="profile-form"
      keepsInput
      onClose={busy ? undefined : onCancel}
      onSubmit={() => void submit()}
    >
      <label>
        Имя
        <input
          value={form.name}
          onChange={(e) => {
            set('name', e.target.value);
          }}
          autoFocus
          required
        />
      </label>
      <div className="row">
        <label className="grow">
          Хост
          <input
            value={form.host}
            onChange={(e) => {
              set('host', e.target.value);
            }}
            required
          />
        </label>
        <label className="port">
          Порт
          <input
            type="number"
            min={1}
            max={65535}
            value={form.port}
            onChange={(e) => {
              set('port', Number(e.target.value));
            }}
          />
        </label>
      </div>
      <label>
        База (путь на сервере или алиас)
        <input
          value={form.database}
          onChange={(e) => {
            set('database', e.target.value);
          }}
          required
        />
      </label>
      <div className="row">
        <label className="grow">
          Пользователь
          <input
            value={form.user}
            onChange={(e) => {
              set('user', e.target.value);
            }}
            required
          />
        </label>
        <label className="grow">
          Роль
          <input
            value={form.role}
            onChange={(e) => {
              set('role', e.target.value);
            }}
          />
        </label>
      </div>
      <label>
        Пароль
        <input
          type="password"
          value={form.password}
          placeholder={initial?.hasPassword ? 'Сохранён, оставьте пустым' : ''}
          onChange={(e) => {
            set('password', e.target.value);
          }}
          autoComplete="off"
        />
      </label>
      <div className="row">
        <label className="grow">
          Кодировка соединения
          <select
            value={form.charset}
            onChange={(e) => {
              set('charset', e.target.value);
            }}
          >
            {charsets.map((c) => (
              <option key={c}>{c}</option>
            ))}
          </select>
        </label>
        <label className="grow">
          Окружение
          <select
            value={form.env}
            onChange={(e) => {
              set('env', e.target.value);
            }}
          >
            {envs.map((env) => (
              <option key={env}>{env}</option>
            ))}
          </select>
        </label>
      </div>
      <label className="check">
        <input
          type="checkbox"
          checked={form.readOnly}
          onChange={(e) => {
            set('readOnly', e.target.checked);
          }}
        />
        Только чтение (транзакции READ ONLY)
      </label>
      <label
        className="check"
        title="Не подключаться, если сервер не шифрует соединение. Иначе оно шифруется, только когда сервер это умеет"
      >
        <input
          type="checkbox"
          checked={form.requireCrypt}
          onChange={(e) => {
            set('requireCrypt', e.target.checked);
          }}
        />
        Требовать шифрование
      </label>
      <TxFields
        tx={form.tx}
        onChange={(tx) => {
          set('tx', tx);
        }}
      />

      {status.kind === 'ok' && <p className="status ok">{status.text}</p>}
      {status.kind === 'error' && <p className="status error">{status.text}</p>}

      <div className="actions">
        <button type="button" onClick={() => void test()} disabled={busy}>
          Проверить подключение
        </button>
        <span className="grow" />
        <button type="button" onClick={onCancel} disabled={busy}>
          Отмена
        </button>
        <button type="submit" className="primary" disabled={busy}>
          Сохранить
        </button>
      </div>
    </Modal>
  );
}
