// DebugTarget is what to debug: a procedure or a function, of a package if
// there is one, or block: the text of an EXECUTE BLOCK.
export interface DebugTarget {
  kind: string;
  package: string;
  name: string;
  block: string;
}

export function routineTarget(kind: string, name: string, pack = ''): DebugTarget {
  return { kind, package: pack, name, block: '' };
}

export function blockTarget(block: string): DebugTarget {
  return { kind: '', package: '', name: '', block };
}

export function targetName(t: DebugTarget): string {
  if (t.block) return 'EXECUTE BLOCK';
  return t.package ? `${t.package}.${t.name}` : t.name;
}

export function sameTarget(a: DebugTarget, b: DebugTarget): boolean {
  return a.kind === b.kind && a.package === b.package && a.name === b.name && a.block === b.block;
}
