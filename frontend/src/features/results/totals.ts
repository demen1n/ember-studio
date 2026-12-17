// Totals of the columns of a result, counted from the rows on the client.
import type { api, query } from '../../wailsjs/go/models';
import type { Row } from './blob';
import { compareDecimal, divide, ExactSum, formatDecimal } from './decimal';
import { isNumericType } from './numbers';

export type TotalFn = 'sum' | 'avg' | 'min' | 'max' | 'count';

// ColumnTotal holds every total a column has, as text; null is NULL.
export type ColumnTotal = Partial<Record<TotalFn, string | null>>;

const floats = new Set(['FLOAT', 'DOUBLE', 'D_FLOAT']);
// Their text sorts as the values do. With a time zone it does not.
const times = new Set(['DATE', 'TIME', 'TIMESTAMP']);

// totalFns are the totals of a column type, the default one first. Text
// has no minimum: the server would order it by a collation.
export function totalFns(type: string): TotalFn[] {
  if (isNumericType(type)) return ['sum', 'avg', 'min', 'max', 'count'];
  return times.has(type) ? ['count', 'min', 'max'] : ['count'];
}

const formatFloat = (v: number) => String(Number(v.toPrecision(15)));

class ColumnAcc {
  private count = 0;
  private exact = new ExactSum();
  private float = 0;
  private nan = false;
  private min?: number | string;
  private max?: number | string;
  private numeric: boolean;

  constructor(private type: string) {
    this.numeric = isNumericType(type);
  }

  add(v: unknown) {
    if (v === null || v === undefined) return;
    this.count++;
    if (typeof v !== 'number' && typeof v !== 'string') return;
    if (this.numeric) this.addNumber(v);
    else if (times.has(this.type)) {
      if (this.min === undefined || v < this.min) this.min = v;
      if (this.max === undefined || v > this.max) this.max = v;
    }
  }

  total(): ColumnTotal {
    const out: ColumnTotal = { count: String(this.count) };
    const fns = totalFns(this.type);
    if (fns.includes('min')) {
      out.min = this.text(this.min);
      out.max = this.text(this.max);
    }
    if (!this.numeric) return out;
    if (this.count === 0 || this.nan) {
      out.sum = out.avg = this.nan ? 'NaN' : null;
    } else if (floats.has(this.type)) {
      out.sum = formatFloat(this.float);
      out.avg = formatFloat(this.float / this.count);
    } else {
      const sum = this.exact.total();
      out.sum = formatDecimal(sum);
      out.avg = formatDecimal(divide(sum, this.count));
    }
    return out;
  }

  private text(v: number | string | undefined) {
    if (this.nan) return 'NaN';
    return v === undefined ? null : String(v);
  }

  private addNumber(v: number | string) {
    if (floats.has(this.type)) {
      const n = Number(v); // NaN and infinity come as text
      if (Number.isFinite(n)) this.float += n;
      else this.nan = true;
    } else if (!this.exact.add(v)) this.nan = true;
    if (this.nan) return;
    if (this.min === undefined || compareDecimal(v, this.min) < 0) this.min = v;
    if (this.max === undefined || compareDecimal(v, this.max) > 0) this.max = v;
  }
}

// Totals takes the rows of a result as they are read.
export class Totals {
  private cols: ColumnAcc[];
  private taken = 0;

  constructor(columns: query.Column[]) {
    this.cols = columns.map((c) => new ColumnAcc(c.type));
  }

  // take adds the rows after those already taken.
  take(rows: Row[]) {
    for (; this.taken < rows.length; this.taken++) {
      const row = rows[this.taken] ?? [];
      this.cols.forEach((c, i) => {
        c.add(row[i]);
      });
    }
  }

  result(): ColumnTotal[] {
    return this.cols.map((c) => c.total());
  }
}

// serverTotal makes a total of what the server counted for a column. The
// average is ours: the server cuts that of integers to an integer.
export function serverTotal(type: string, t: api.ColumnTotals): ColumnTotal {
  const text = (v: unknown) => (typeof v === 'number' || typeof v === 'string' ? String(v) : null);
  const out: ColumnTotal = { count: text(t.count) };
  const fns = totalFns(type);
  if (fns.includes('min')) {
    out.min = text(t.min);
    out.max = text(t.max);
  }
  if (!fns.includes('sum')) return out;
  const sum: unknown = t.sum;
  const n = Number(t.count);
  if (n === 0 || (typeof sum !== 'number' && typeof sum !== 'string')) {
    out.sum = out.avg = null;
  } else if (floats.has(type)) {
    out.sum = formatFloat(Number(sum));
    out.avg = formatFloat(Number(sum) / n);
  } else {
    const exact = new ExactSum();
    const ok = exact.add(sum);
    out.sum = ok ? formatDecimal(exact.total()) : String(sum);
    out.avg = ok ? formatDecimal(divide(exact.total(), n)) : String(sum);
  }
  return out;
}
