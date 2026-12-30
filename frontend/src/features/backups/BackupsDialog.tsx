import { useCallback, useEffect, useState } from 'react';

import { flushSettings, updateSettings, useSettings } from '../../app/settings';
import { errorText } from '../../shared/errors';
import { Modal } from '../../shared/Modal';
import {
  Backups,
  MakeBackup,
  OpenBackupDir,
  PickBackupDir,
  RestoreBackup,
} from '../../wailsjs/go/api/App';
import type { api, config } from '../../wailsjs/go/models';
import { sizeText } from '../results/blob';

const timeText = (b: config.Backup) => new Date(b.time as string).toLocaleString('ru-RU');

interface RestoreDialogProps {
  backup: config.Backup;
  busy: boolean;
  onAccept: () => void;
  onCancel: () => void;
}

function RestoreDialog({ backup, busy, onAccept, onCancel }: RestoreDialogProps) {
  return (
    <Modal title={`Восстановить копию от ${timeText(backup)}?`} alert onClose={onCancel}>
      <div>
        Подключения, настройки и вкладки станут такими, как в копии. История запросов объединится с
        нынешней, из неё ничего не пропадёт. Нынешние данные перед этом сохранятся отдельной копией.
      </div>
      <div>Программа закроется, данные восстановятся при следующем запуске.</div>
      {busy && (
        <div className="status-error">
          Сначала закончите работу во вкладках: есть незакоммиченные изменения, несохранённые правки
          или выполняются запросы.
        </div>
      )}
      <div className="actions">
        <span className="grow" />
        <button type="button" className="danger" disabled={busy} onClick={onAccept}>
          Восстановить и закрыть программу
        </button>
        <button type="button" autoFocus onClick={onCancel}>
          Отмена
        </button>
      </div>
    </Modal>
  );
}

interface BackupsDialogProps {
  busy: boolean; // closing the program would lose something
  onQuit: () => void;
  onClose: () => void;
}

// BackupsDialog shows the copies of the local data, makes and restores them.
export function BackupsDialog({ busy, onQuit, onClose }: BackupsDialogProps) {
  const off = useSettings((s) => s.backupsOff);
  const custom = useSettings((s) => s.backupDir) !== '';
  const [list, setList] = useState<api.BackupList>();
  const [error, setError] = useState('');
  const [working, setWorking] = useState(false);
  const [restoring, setRestoring] = useState<config.Backup>();

  // The core reads the folder from the settings: they are written first.
  const load = useCallback(() => flushSettings().then(Backups).then(setList), []);
  useEffect(() => {
    load().catch((e: unknown) => {
      setError(errorText(e));
    });
  }, [load]);

  const run = (action: () => Promise<unknown>) => {
    setError('');
    setWorking(true);
    action()
      .then(load)
      .catch((e: unknown) => {
        setError(errorText(e));
      })
      .finally(() => {
        setWorking(false);
      });
  };
  const setDir = (backupDir: string) => {
    setList(undefined);
    updateSettings({ backupDir });
  };

  return (
    <Modal title="Резервные копии" className="backups" onClose={onClose}>
      <div className="muted">
        Копируются подключения, настройки, сниппеты, вкладки с текстами и история запросов. Паролей
        подключений в копии нет, и сами базы не копируются.
      </div>
      <div className="muted">
        Тексты вкладок и локальные версии процедур копируются дословно, вместе с паролями, если они
        написаны прямо в SQL. Не выбирайте папку, доступную другим.
      </div>
      <label>
        <input
          type="checkbox"
          checked={!off}
          onChange={(e) => {
            updateSettings({ backupsOff: !e.target.checked });
          }}
        />{' '}
        Делать копию каждый день
      </label>
      <div className="muted">
        Хранятся копии за 7 последних дней и по одной за каждый из 12 последних месяцев.
      </div>
      <div className="backups-dir">
        <span className="backups-path" title={list?.dir}>
          {list?.dir}
        </span>
        <button
          type="button"
          disabled={working}
          title="Лучше на другом диске или в сети: копия рядом с данными не поможет, если откажет диск"
          onClick={() => {
            run(async () => {
              const dir = await PickBackupDir();
              if (dir) setDir(dir);
            });
          }}
        >
          Выбрать папку…
        </button>
        {custom && (
          <button
            type="button"
            disabled={working}
            onClick={() => {
              run(() => {
                setDir('');
                return Promise.resolve();
              });
            }}
          >
            По умолчанию
          </button>
        )}
        <button
          type="button"
          disabled={!list?.items.length}
          onClick={() => {
            run(OpenBackupDir);
          }}
        >
          Открыть
        </button>
      </div>
      {error && <div className="status-error">{error}</div>}
      <div className="backups-list">
        {list?.items.map((b) => (
          <div key={b.name} className="backups-item">
            <span>{timeText(b)}</span>
            <span className="muted">{sizeText(b.size)}</span>
            <span className="grow" />
            <button
              type="button"
              className="link"
              onClick={() => {
                setRestoring(b);
              }}
            >
              Восстановить…
            </button>
          </div>
        ))}
        {list?.items.length === 0 && <div className="muted">В этой папке копий нет</div>}
      </div>
      <div className="actions">
        <button
          type="button"
          disabled={working}
          onClick={() => {
            run(MakeBackup);
          }}
        >
          Сделать копию сейчас
        </button>
        <span className="grow" />
        <button type="button" className="primary" onClick={onClose}>
          Закрыть
        </button>
      </div>
      {restoring && (
        <RestoreDialog
          backup={restoring}
          busy={busy}
          onCancel={() => {
            setRestoring(undefined);
          }}
          onAccept={() => {
            const { name } = restoring;
            setRestoring(undefined);
            run(async () => {
              await RestoreBackup(name);
              onQuit();
            });
          }}
        />
      )}
    </Modal>
  );
}
