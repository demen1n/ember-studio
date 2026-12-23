// Snippets of the user: a short name that completion turns into a text.

export interface Snippet {
  name: string;
  text: string; // with places to fill: $1, ${1:default}, $0 for the cursor
}

// toMonaco escapes what Monaco would take for a place or a variable. In
// Firebird $ is a letter of names: RDB$DATABASE, RDB$1. A place is $1 or
// ${1...} that no name goes before.
export function toMonaco(text: string): string {
  return text.replace(/\\/g, '\\\\').replace(/\$/g, (d, at: number, all: string) => {
    const inName = at > 0 && /[\p{L}\p{N}_$]/u.test(all.charAt(at - 1));
    return !inName && /^(\d|\{\d+[:}])/.test(all.slice(at + 1)) ? d : `\\${d}`;
  });
}

// fitting are the snippets to offer for a typed word: a list opened after a
// dot or a colon asks for names of something.
export function fitting(list: Snippet[], word: string, before: string): Snippet[] {
  if (before === '.' || before === ':') return [];
  const w = word.toLowerCase();
  return list.filter((s) => w !== '' && s.name.toLowerCase().startsWith(w));
}

// problem is why the list cannot be saved, '' when it can.
export function problem(list: Snippet[]): string {
  const seen = new Set<string>();
  for (const s of list) {
    const name = s.name.toLowerCase();
    if (!/^[\p{L}_][\p{L}\p{N}_]*$/u.test(s.name)) {
      return s.name === ''
        ? 'У сниппета нет сокращения'
        : `«${s.name}»: в сокращении только буквы, цифры и _, первой — буква`;
    }
    if (seen.has(name)) return `Сокращение «${s.name}» повторяется`;
    if (s.text.trim() === '') return `«${s.name}»: нет текста`;
    seen.add(name);
  }
  return '';
}
