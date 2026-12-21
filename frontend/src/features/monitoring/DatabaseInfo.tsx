import { useDateFormat } from '../../app/settings';
import type { monitor } from '../../wailsjs/go/models';
import { statTerms } from '../../shared/statTerms';
import { showDate } from '../results/dates';
import { numberText } from './format';

const backupStates = ['обычное', 'файл заморожен (nbackup)', 'слияние после nbackup'];

const megabytes = (bytes: number) => `${numberText(Math.round(bytes / 1024 / 1024))} МБ`;

// DatabaseInfo shows the state of the database and its transaction counters.
export function DatabaseInfo({ db }: { db: monitor.Database }) {
  const dateFormat = useDateFormat();
  const rows: [string, string, string?][] = [
    ['Размер', megabytes(db.pageSize * db.pages)],
    ['Размер страницы', numberText(db.pageSize)],
    ['Страниц в кэше', numberText(db.pageBuffers)],
    ['Создана', showDate(db.created, dateFormat)],
    ['Следующая транзакция', numberText(db.nextTransaction)],
    ['Старейшая (OIT)', numberText(db.oldestTransaction)],
    ['Старейшая активная (OAT)', numberText(db.oldestActive)],
    ['Старейший снимок (OST)', numberText(db.oldestSnapshot)],
    [
      'Отставание OAT',
      numberText(db.nextTransaction - db.oldestActive),
      'Сколько транзакций началось после старейшей активной: пока она открыта, старые версии записей не убираются',
    ],
    ['Интервал sweep', db.sweepInterval ? numberText(db.sweepInterval) : 'выключен'],
    ['Forced writes', db.forcedWrites ? 'включены' : 'выключены'],
    ['Режим', db.readOnly ? 'только чтение' : 'чтение и запись'],
    ['Состояние файла', backupStates[db.backupState] ?? String(db.backupState)],
    ...(['fetches', 'reads', 'marks', 'writes'] as const).map((k): [string, string, string] => [
      statTerms[k].title,
      numberText(db.stats[k]),
      statTerms[k].hint,
    ]),
  ];
  return (
    <dl className="monitor-database">
      {rows.map(([title, value, tip]) => (
        <div key={title} title={tip} style={{ display: 'contents' }}>
          <dt title={tip}>{title}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  );
}
