import type { stepper as dbg } from '../../wailsjs/go/models';
import type { Row } from '../results/blob';
import { roleTitles, valueText } from './model';

const nullClass = (v: unknown) => (v === null ? 'muted' : undefined);

export function VariablesPanel({ vars }: { vars: dbg.Variable[] }) {
  return (
    <table className="te-grid debug-vars" aria-label="Переменные">
      <thead>
        <tr>
          <th>Переменная</th>
          <th>Значение</th>
          <th>Тип</th>
        </tr>
      </thead>
      <tbody>
        {vars.map((v) => (
          <tr key={`${v.role}:${v.name}`} className={v.changed ? 'changed' : undefined}>
            <td title={`${v.name}, ${roleTitles[v.role] ?? v.role}`}>
              {v.name} <span className="muted">{v.role === 'local' ? '' : roleTitles[v.role]}</span>
            </td>
            <td className={nullClass(v.value)} title={valueText(v.value)}>
              {valueText(v.value)}
            </td>
            <td className="muted" title={v.type}>
              {v.type}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

interface RowsPanelProps {
  title: string;
  columns: string[];
  rows: Row[];
  total: number;
}

// RowsPanel shows what SUSPEND has returned.
export function RowsPanel({ title, columns, rows, total }: RowsPanelProps) {
  return (
    <>
      <div className="muted debug-caption">
        {total > rows.length
          ? `${title}: первые ${String(rows.length)} из ${String(total)}`
          : `${title}: ${String(total)}`}
      </div>
      {rows.length > 0 && (
        <div className="debug-scroll">
          <table className="te-grid" aria-label={title}>
            <thead>
              <tr>
                {columns.map((c) => (
                  <th key={c}>{c}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((r, i) => (
                <tr key={i}>
                  {r.map((v, j) => (
                    <td key={j} className={nullClass(v)} title={valueText(v)}>
                      {valueText(v)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
