import type { stepper as dbg } from '../../wailsjs/go/models';
import { isBlobRef, type Row } from '../results/blob';

// maxRows of SUSPEND are kept on the screen; the others are only counted.
export const maxRows = 1000;

// breakLine is the line a breakpoint goes to: the first statement at the line
// clicked or below it.
export function breakLine(lines: number[], line: number): number | undefined {
  return lines.find((l) => l >= line);
}

export function toggled(set: ReadonlySet<number>, lines: number[], line: number): Set<number> {
  const next = new Set(set);
  // A click on the breakpoint itself takes it away.
  const at = next.has(line) ? line : breakLine(lines, line);
  if (at !== undefined && !next.delete(at)) next.add(at);
  return next;
}

// Breakpoints are lines by source; that of the program itself is ''.
export type Breakpoints = Readonly<Record<string, ReadonlySet<number>>>;

export function pointsOf(all: Breakpoints): { unit: string; line: number }[] {
  return Object.entries(all).flatMap(([unit, lines]) => [...lines].map((line) => ({ unit, line })));
}

export function valueText(v: unknown): string {
  if (v === null || v === undefined) return 'NULL';
  if (isBlobRef(v)) {
    return v.blob === 'text'
      ? `${v.preview ?? ''}… [BLOB, байт: ${String(v.size)}]`
      : `[BLOB, байт: ${String(v.size)}]`;
  }
  if (typeof v === 'boolean') return v ? 'TRUE' : 'FALSE';
  return typeof v === 'string' ? v : JSON.stringify(v);
}

export function withRows(rows: Row[], more: Row[]): Row[] {
  return more.length === 0 || rows.length >= maxRows ? rows : [...rows, ...more].slice(0, maxRows);
}

export interface Note {
  kind: 'error' | 'warn' | 'info';
  text: string;
}

// notes tell why the debugger has stopped, when it is not just the next step.
export function notes(s: dbg.State): Note[] {
  const out: Note[] = [];
  if (s.status === 'failed') {
    out.push({ kind: 'error', text: s.error });
    out.push({
      kind: 'info',
      text: s.handled
        ? 'Вокруг есть WHEN … DO. На сервере он мог бы обработать эту ошибку, но отладчик обработчики пока не выполняет.'
        : 'На сервере выполнение закончилось бы этой ошибкой, и он отменил бы изменения. Их можно только откатить.',
    });
  }
  if (s.status === 'finished') out.push({ kind: 'info', text: 'Выполнено до конца.' });
  if (s.returned) {
    out.push({
      kind: 'info',
      text: `${s.returned.name} вернула ${valueText(s.returned.value)}. Оператор с этим вызовом ещё не закончен.`,
    });
  }
  if (s.note) out.push({ kind: 'info', text: s.note });
  if (s.interrupted) out.push({ kind: 'info', text: 'Прервано. Можно продолжить с этого места.' });
  if (s.refusal) out.push({ kind: 'warn', text: `${s.refusal} Дальше этого места пройти нельзя.` });
  if (s.lasting) out.push({ kind: 'warn', text: s.lasting });
  if (s.late) {
    out.push({
      kind: 'warn',
      text: 'В цикле слишком много строк, чтобы прочитать их заранее. Он может увидеть изменения, сделанные в его теле, хотя на сервере их не видит.',
    });
  }
  return out;
}

export const roleTitles: Record<string, string> = {
  in: 'вход',
  out: 'выход',
  local: 'локальная',
};
