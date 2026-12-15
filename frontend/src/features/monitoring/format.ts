// ageText shows a duration in seconds: 45 с, 12:05, 3:07:00, 2 д 04:10:00.
export function ageText(seconds: number): string {
  const s = Math.max(0, seconds);
  if (s < 60) return `${String(s)} с`;
  const two = (n: number) => String(n).padStart(2, '0');
  const days = Math.floor(s / 86400);
  const hours = Math.floor((s % 86400) / 3600);
  const tail = `${two(Math.floor((s % 3600) / 60))}:${two(s % 60)}`;
  if (days > 0) return `${String(days)} д ${two(hours)}:${tail}`;
  return hours > 0 ? `${String(hours)}:${tail}` : tail;
}

export const numberText = (n: number) => n.toLocaleString('ru-RU');

const states = ['простаивает', 'работает', 'открыт курсор'];

export const stateText = (s: number) => states[s] ?? String(s);

export const stateActive = 1;
