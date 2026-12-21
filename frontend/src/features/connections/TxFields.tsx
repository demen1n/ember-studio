import { config } from '../../wailsjs/go/models';

const isolations: [string, string][] = [
  ['', 'Read Committed (по умолчанию)'],
  ['read-committed-no-rec-version', 'Read Committed, no record version'],
  ['read-consistency', 'Read Committed, read consistency (FB 4+)'],
  ['snapshot', 'Snapshot'],
  ['table-stability', 'Snapshot Table Stability'],
];

type Wait = 'wait' | 'nowait' | 'timeout';

interface TxFieldsProps {
  tx: config.Tx | undefined;
  onChange: (tx: config.Tx) => void;
}

// TxFields edit the transaction settings of a profile: isolation and lock
// wait of data transactions, lock timeout of compiles and scripts.
export function TxFields({ tx, onChange }: TxFieldsProps) {
  const t = tx ?? config.Tx.createFrom({});
  const wait: Wait = t.noWait ? 'nowait' : (t.lockTimeout ?? 0) > 0 ? 'timeout' : 'wait';
  const set = (patch: Partial<config.Tx>) => {
    const next = config.Tx.createFrom(t);
    Object.assign(next, patch);
    onChange(next);
  };

  return (
    <fieldset className="tx-fields">
      <legend>Транзакции</legend>
      <label>
        Изоляция (SQL-вкладки, правка и загрузка данных)
        <select
          value={t.isolation ?? ''}
          onChange={(e) => {
            set({ isolation: e.target.value });
          }}
        >
          {isolations.map(([v, title]) => (
            <option key={v} value={v}>
              {title}
            </option>
          ))}
        </select>
      </label>
      <div className="row">
        <label className="grow">
          При блокировке
          <select
            value={wait}
            onChange={(e) => {
              const w = e.target.value as Wait;
              set({
                noWait: w === 'nowait',
                lockTimeout: w === 'timeout' ? Math.max(t.lockTimeout ?? 0, 10) : 0,
              });
            }}
          >
            <option value="wait">Ждать (WAIT)</option>
            <option value="timeout">Ждать не дольше…</option>
            <option value="nowait">Сразу ошибка (NO WAIT)</option>
          </select>
        </label>
        {wait === 'timeout' && (
          <label className="port">
            секунд
            <input
              type="number"
              min={1}
              max={3600}
              value={t.lockTimeout}
              onChange={(e) => {
                set({ lockTimeout: Number(e.target.value) });
              }}
            />
          </label>
        )}
      </div>
      <label>
        Компиляция и скрипты ждут блокировку не дольше, секунд (0 — без предела)
        <input
          type="number"
          min={0}
          max={3600}
          value={t.ddlLockTimeout ?? 0}
          onChange={(e) => {
            set({ ddlLockTimeout: Number(e.target.value) });
          }}
        />
      </label>
    </fieldset>
  );
}
