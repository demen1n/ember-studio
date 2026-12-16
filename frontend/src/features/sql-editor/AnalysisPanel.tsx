import { useState } from 'react';

import type { query } from '../../wailsjs/go/models';
import { groupThousands } from '../results/numbers';

interface AnalysisPanelProps {
  analysis?: query.Analysis;
  more: boolean; // the result has rows that are not read yet
}

// The kinds of work in the order of the bar; the colors follow them.
const kinds = [
  { key: 'idxReads', title: 'По индексу', hint: 'Записей прочитано по индексу' },
  { key: 'seqReads', title: 'Без индекса', hint: 'Записей прочитано без индекса (natural)' },
  { key: 'inserts', title: 'Добавлено', hint: 'Записей добавлено' },
  { key: 'updates', title: 'Изменено', hint: 'Записей изменено' },
  { key: 'deletes', title: 'Удалено', hint: 'Записей удалено' },
] as const;

// Record versions removed on the way; they are not part of the bar.
const garbage = [
  {
    key: 'backouts',
    title: 'Backouts',
    hint: 'Версий записей убрано при отмене изменений: ошибка оператора, откат',
  },
  {
    key: 'purges',
    title: 'Purges',
    hint: 'Старых версий записей вычищено самим оператором. В SuperServer это обычно делает фоновый поток сервера, тогда здесь 0',
  },
  {
    key: 'expunges',
    title: 'Expunges',
    hint: 'Ранее удалённых записей вычищено окончательно самим оператором. В SuperServer до версии 4 это тоже делает фоновый поток',
  },
] as const;

function total(t: query.TableWork): number {
  return kinds.reduce((n, k) => n + t[k.key], 0);
}

function time(ms: number): string {
  return `${groupThousands(ms < 10 ? ms.toFixed(1) : Math.round(ms))} мс`;
}

// AnalysisPanel shows the work of the last statement: time, pages, and the
// records read and changed by table, as numbers and as bars in one scale.
export function AnalysisPanel({ analysis, more }: AnalysisPanelProps) {
  const [system, setSystem] = useState(false);

  if (!analysis) {
    return (
      <div className="analysis-panel muted">
        Выполните оператор, чтобы увидеть, сколько записей он прочитал и изменил в каждой таблице.
      </div>
    );
  }
  const { stats, tables } = analysis;
  const shown = tables.filter((t) => system || !t.system);
  const hidden = tables.filter((t) => t.system).length;
  const max = Math.max(1, ...shown.map(total));

  return (
    <div className="analysis-panel">
      <dl className="analysis-summary">
        <div title="Подготовка и выполнение, до открытия курсора">
          <dt>Выполнение</dt>
          <dd>{time(analysis.execMs)}</dd>
        </div>
        <div title="Чтение всех загруженных строк результата">
          <dt>Чтение строк</dt>
          <dd>{time(analysis.fetchMs)}</dd>
        </div>
        {stats && (
          <>
            <div title="Обращения к страницам в кэше (fetches)">
              <dt>Обращения к страницам</dt>
              <dd>{groupThousands(stats.fetches)}</dd>
            </div>
            <div title="Страниц прочитано с диска (reads)">
              <dt>Прочитано с диска</dt>
              <dd>{groupThousands(stats.reads)}</dd>
            </div>
            <div title="Страниц изменено в кэше (marks)">
              <dt>Изменено страниц</dt>
              <dd>{groupThousands(stats.marks)}</dd>
            </div>
            <div title="Страниц записано на диск (writes)">
              <dt>Записано на диск</dt>
              <dd>{groupThousands(stats.writes)}</dd>
            </div>
          </>
        )}
      </dl>
      {more && (
        <div className="muted">
          Результат прочитан не до конца: числа относятся к уже загруженным строкам.
        </div>
      )}
      {!stats && <div className="muted">Сервер не сообщил счётчики этого оператора.</div>}
      {hidden > 0 && (
        <label className="plan-mode">
          <input
            type="checkbox"
            checked={system}
            onChange={(e) => {
              setSystem(e.target.checked);
            }}
          />
          системные таблицы ({hidden}): их сервер читает при подготовке запроса
        </label>
      )}
      {stats && shown.length === 0 && (
        <div className="muted">Записи пользовательских таблиц не читались и не менялись.</div>
      )}
      {shown.length > 0 && (
        <table className="te-grid analysis-tables">
          <thead>
            <tr>
              <th className="name">Таблица</th>
              <th className="bar" title="Все полосы в одном масштабе">
                Записей
              </th>
              {kinds.map((k) => (
                <th key={k.key} className="num" title={k.hint}>
                  <i className={`work-swatch ${k.key}`} />
                  {k.title}
                </th>
              ))}
              {garbage.map((k) => (
                <th key={k.key} className="num garbage" title={k.hint}>
                  {k.title}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {shown.map((t) => (
              <tr key={t.name}>
                <td className={t.system ? 'name muted' : 'name'} title={t.name}>
                  {t.name}
                </td>
                <td>
                  <WorkBar table={t} max={max} />
                </td>
                {[...kinds, ...garbage].map((k) => (
                  <td key={k.key} className={t[k.key] === 0 ? 'num muted' : 'num'}>
                    {groupThousands(t[k.key])}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

// WorkBar is the work on a table as a bar; max fills the whole width. The
// numbers are in the same row, so it is hidden from screen readers.
function WorkBar({ table, max }: { table: query.TableWork; max: number }) {
  return (
    <div
      className="work-bar"
      style={{ width: `${String((total(table) / max) * 100)}%` }}
      aria-hidden
    >
      {kinds
        .filter((k) => table[k.key] > 0)
        .map((k) => (
          <span
            key={k.key}
            className={k.key}
            style={{ flexGrow: table[k.key] }}
            title={`${table.name} · ${k.title.toLowerCase()}: ${groupThousands(table[k.key])}`}
          />
        ))}
    </div>
  );
}
