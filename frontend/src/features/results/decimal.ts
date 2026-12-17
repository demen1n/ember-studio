// Exact decimal arithmetic for totals: NUMERIC, INT128 and DECFLOAT come as
// text, as a JavaScript number would lose digits.

export interface Decimal {
  digits: bigint; // the value times 10^scale
  scale: number;
}

const plain = /^([-+]?)(\d*)\.?(\d*)(?:[eE]([-+]?\d+))?$/;

// split reads a number as signed digits and a scale; undefined for NaN,
// infinity and what is not a number.
function split(v: string): { digits: string; scale: number } | undefined {
  const m = plain.exec(v);
  if (!m) return undefined;
  const [, sign = '', int = '', frac = '', exp = '0'] = m;
  if (int + frac === '') return undefined;
  const scale = frac.length - Number(exp);
  const digits = (sign === '-' ? '-' : '') + int + frac;
  return scale < 0 ? { digits: digits + '0'.repeat(-scale), scale: 0 } : { digits, scale };
}

const pow10 = (n: number) => 10n ** BigInt(n);

const align = (d: Decimal, scale: number) => d.digits * pow10(scale - d.scale);

export function formatDecimal({ digits, scale }: Decimal): string {
  const s = (digits < 0n ? -digits : digits).toString().padStart(scale + 1, '0');
  const at = s.length - scale;
  return (digits < 0n ? '-' : '') + s.slice(0, at) + (scale > 0 ? `.${s.slice(at)}` : '');
}

// compareDecimal orders two numbers given as JavaScript numbers or text.
export function compareDecimal(a: number | string, b: number | string): number {
  const rough = Number(a) - Number(b);
  if (rough !== 0 || a === b) return rough;
  const x = split(String(a));
  const y = split(String(b));
  if (!x || !y) return 0;
  const scale = Math.max(x.scale, y.scale);
  const p = align({ digits: BigInt(x.digits), scale: x.scale }, scale);
  const q = align({ digits: BigInt(y.digits), scale: y.scale }, scale);
  return p < q ? -1 : p > q ? 1 : 0;
}

const exactDigits = 15; // a number of so many digits is exact, sign aside
const flushAt = 2 ** 52;

// ExactSum adds decimals without rounding. Short ones pile up in a plain
// number and go to a bigint before it would lose digits: much faster on
// long results.
export class ExactSum {
  private parts = new Map<number, { small: number; big: bigint }>(); // by scale

  // add returns false for what is not a finite number.
  add(v: number | string): boolean {
    if (typeof v === 'number' && Number.isSafeInteger(v) && Math.abs(v) < 10 ** exactDigits) {
      this.put(0, v);
      return true;
    }
    const d = split(String(v));
    if (!d) return false;
    if (d.digits.length <= exactDigits) this.put(d.scale, Number(d.digits));
    else this.part(d.scale).big += BigInt(d.digits);
    return true;
  }

  total(): Decimal {
    const scale = Math.max(0, ...this.parts.keys());
    let digits = 0n;
    for (const [s, p] of this.parts) {
      digits += align({ digits: p.big + BigInt(p.small), scale: s }, scale);
    }
    return { digits, scale };
  }

  private part(scale: number) {
    let p = this.parts.get(scale);
    if (!p) {
      p = { small: 0, big: 0n };
      this.parts.set(scale, p);
    }
    return p;
  }

  private put(scale: number, n: number) {
    const p = this.part(scale);
    p.small += n;
    if (Math.abs(p.small) > flushAt) {
      p.big += BigInt(p.small);
      p.small = 0;
    }
  }
}

const extraDigits = 6;

// divide returns d / n rounded to six more digits than d has; those of
// them that are trailing zeros are dropped.
export function divide(d: Decimal, n: number): Decimal {
  const by = BigInt(n);
  const x = d.digits * pow10(extraDigits) * 2n;
  let digits = (x + (x < 0n ? -by : by)) / (by * 2n); // half away from zero
  let scale = d.scale + extraDigits;
  while (scale > d.scale && digits % 10n === 0n) {
    digits /= 10n;
    scale--;
  }
  return { digits, scale };
}
