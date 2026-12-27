import { useState } from 'react';

import type { api } from '../../wailsjs/go/models';
import {
  computeStatistics,
  setGenerator,
  setMessage,
  switchObject,
} from '../object-actions/actions';
import { useObjectActions } from '../object-actions/context';

interface HeadProps {
  connId: string;
  name: string;
  card: api.ObjectCard;
}

// GeneratorHead shows the value of a generator now and sets another.
export function GeneratorHead({ connId, name, card, onRead }: HeadProps & { onRead: () => void }) {
  const ask = useObjectActions();
  const [value, setValue] = useState('');
  return (
    <form
      className="toolbar"
      onSubmit={(e) => {
        e.preventDefault();
        ask(setGenerator(connId, name, value));
      }}
    >
      <span>Текущее значение:</span>
      <strong className="generator-value">{card.valueError ? '—' : card.value}</strong>
      {card.valueError && <span className="status-error">{card.valueError}</span>}
      <button type="button" onClick={onRead} title="Прочитать значение ещё раз">
        Обновить
      </button>
      {!card.system && (
        <>
          <input
            aria-label="Новое значение"
            placeholder="Новое значение"
            inputMode="numeric"
            value={value}
            onChange={(e) => {
              setValue(e.target.value);
            }}
          />
          <button type="submit" disabled={!/^\s*[+-]?\d+\s*$/.test(value)}>
            Установить…
          </button>
        </>
      )}
    </form>
  );
}

interface ExceptionHeadProps extends HeadProps {
  draft: string;
  onDraft: (text: string) => void;
}

// ExceptionHead edits the text of an exception.
export function ExceptionHead({ connId, name, card, draft, onDraft }: ExceptionHeadProps) {
  const ask = useObjectActions();
  return (
    <div className="toolbar exception-head">
      <textarea
        aria-label="Текст исключения"
        rows={3}
        readOnly={card.system}
        value={draft}
        onChange={(e) => {
          onDraft(e.target.value);
        }}
      />
      {!card.system && (
        <button
          type="button"
          disabled={draft === card.message}
          onClick={() => {
            ask(setMessage(connId, name, draft));
          }}
        >
          Изменить…
        </button>
      )}
    </div>
  );
}

// IndexHead tells about an index, turns it on or off and counts its
// selectivity anew.
export function IndexHead({ connId, name, card }: HeadProps) {
  const ask = useObjectActions();
  const stat = card.statistics;
  return (
    <div className="toolbar">
      <span>
        {card.active ? 'Активен' : 'Отключён'}
        {card.constraint && `, ограничение ${card.constraint}`}
      </span>
      <span className="muted" title="Доля строк на одно значение ключа: чем меньше, тем лучше">
        Селективность: {stat == null ? 'не считалась' : stat.toPrecision(4)}
      </span>
      {!card.system && (
        <>
          <button
            type="button"
            disabled={card.active && card.constraint !== ''}
            title={card.constraint ? 'Индекс ограничения отключить нельзя' : undefined}
            onClick={() => {
              ask(switchObject(connId, 'index', name, !card.active));
            }}
          >
            {card.active ? 'Отключить…' : 'Включить…'}
          </button>
          <button
            type="button"
            disabled={!card.active}
            onClick={() => {
              ask(computeStatistics(connId, 'index', name));
            }}
          >
            Пересчитать статистику…
          </button>
        </>
      )}
    </div>
  );
}
