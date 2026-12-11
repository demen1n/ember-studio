// Errors of the frontend go to the application log: Wails rejects a failed
// Go call with a string that nobody may see, and Monaco swallows errors of
// completion providers.
import { LogClient } from '../wailsjs/go/api/App';
import { errorText } from './errors';

const perMinute = 30; // a broken hover would report on every mouse move
const sameAgainAfterMs = 10_000;

let windowStart = 0;
let sent = 0;
const lastSent = new Map<string, number>();

export function report(where: string, e: unknown) {
  const now = Date.now();
  if (now - windowStart > 60_000) {
    windowStart = now;
    sent = 0;
  }
  const message = errorText(e);
  const key = `${where}\n${message}`;
  if (sent >= perMinute || now - (lastSent.get(key) ?? 0) < sameAgainAfterMs) {
    return;
  }
  sent++;
  lastSent.set(key, now);
  const stack = e instanceof Error ? (e.stack ?? '') : '';
  LogClient(where, message, stack).catch(() => {
    // the log is unreachable: nothing more to do
  });
}

export function reportUncaught() {
  window.addEventListener('error', (ev) => {
    report('window', ev.error ?? ev.message);
  });
  window.addEventListener('unhandledrejection', (ev) => {
    report('promise', ev.reason);
  });
}
