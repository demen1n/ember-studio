import { useState } from 'react';

import { getSettings, updateSettings } from '../../app/settings';
import { problem, type Snippet } from './model';

const example = 'select ${1:*}\nfrom ${2:таблица}\nwhere $0';

// SnippetsDialog edits the snippets of the user. Nothing changes until they
// are saved.
export function SnippetsDialog({ onClose }: { onClose: () => void }) {
  const [list, setList] = useState<Snippet[]>(() =>
    getSettings().snippets.map((s) => ({ name: s.name, text: s.text })),
  );
  const [at, setAt] = useState(0);
  const [error, setError] = useState('');
  const chosen = list[at];
  const patch = (p: Partial<Snippet>) => {
    setError('');
    setList(list.map((s, i) => (i === at ? { ...s, ...p } : s)));
  };
  const save = () => {
    const why = problem(list);
    if (why) {
      setError(why);
      return;
    }
    updateSettings({ snippets: list });
    onClose();
  };

  return (
    <div className="modal-backdrop">
      <div className="modal snippets" role="dialog" aria-labelledby="snippets-title">
        <h2 id="snippets-title">Сниппеты</h2>
        <div className="muted">
          Наберите в редакторе сокращение и выберите его в списке подсказок. <code>$1</code>,{' '}
          <code>{'${2:текст}'}</code> — места для ввода, между ними переходит Tab; <code>$0</code> —
          где остаётся курсор.
        </div>
        <div className="snippets-body">
          <div className="snippets-list">
            {list.map((s, i) => (
              <button
                key={i}
                type="button"
                className={i === at ? 'active' : ''}
                onClick={() => {
                  setAt(i);
                }}
              >
                {s.name || 'без имени'}
              </button>
            ))}
            <button
              type="button"
              onClick={() => {
                setList([...list, { name: '', text: list.length === 0 ? example : '' }]);
                setAt(list.length);
              }}
            >
              + Добавить
            </button>
          </div>
          {chosen ? (
            <div className="snippets-edit" key={at}>
              <label>
                Сокращение
                <input
                  className="mono"
                  value={chosen.name}
                  autoFocus
                  spellCheck={false}
                  onChange={(e) => {
                    patch({ name: e.target.value.trim() });
                  }}
                />
              </label>
              <textarea
                className="mono"
                aria-label="Текст"
                spellCheck={false}
                value={chosen.text}
                onChange={(e) => {
                  patch({ text: e.target.value });
                }}
              />
              <button
                type="button"
                onClick={() => {
                  setError('');
                  setList(list.filter((_, i) => i !== at));
                  setAt(Math.max(0, at - 1));
                }}
              >
                Удалить
              </button>
            </div>
          ) : (
            <div className="snippets-edit muted">Своих сниппетов пока нет.</div>
          )}
        </div>
        {error && <div className="status-error">{error}</div>}
        <div className="actions">
          <span className="grow" />
          <button type="button" className="primary" onClick={save}>
            Сохранить
          </button>
          <button type="button" onClick={onClose}>
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}
