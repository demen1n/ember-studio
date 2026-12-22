// What closing a connection, or the program, would lose in its tabs.

// Loss is a reason to ask before a tab goes.
export type Loss = 'running' | 'tx' | 'edits';

export interface LostTab {
  docId: string;
  title: string;
  losses: Loss[];
}

export const lossText: Record<Loss, string> = {
  running: 'выполняется',
  tx: 'незакоммиченные изменения',
  edits: 'несохранённые правки',
};

// lossesOf lists what a tab loses. An import reports its load as edits.
export function lossesOf(
  type: string,
  s: { running: boolean; tx: boolean; edited: boolean },
): Loss[] {
  const out: Loss[] = [];
  if (s.running || (type === 'import' && s.edited)) out.push('running');
  if (s.tx) out.push('tx');
  if (type !== 'import' && s.edited) out.push('edits');
  return out;
}

export interface ConnLosses {
  connId: string;
  name: string;
  env: string;
  tabs: LostTab[];
}

// lossesByConn leaves the open connections that would lose something.
export function lossesByConn(
  connections: { id: string; name: string; env: string }[],
  tabs: Record<string, LostTab[] | undefined>,
): ConnLosses[] {
  return connections
    .map((c) => ({ connId: c.id, name: c.name, env: c.env, tabs: tabs[c.id] ?? [] }))
    .filter((c) => c.tabs.length > 0);
}
