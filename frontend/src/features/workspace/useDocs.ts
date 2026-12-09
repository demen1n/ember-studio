import { useCallback, useState } from 'react';

export type Doc =
  | { id: string; type: 'sql'; title: string; text: string }
  | { id: string; type: 'object'; kind: string; name: string };

let seq = 0;
const nextId = () => `d${String(++seq)}`;

export function docTitle(d: Doc): string {
  return d.type === 'sql' ? d.title : d.name;
}

// useDocs keeps the tabs of one connection: SQL editors and object cards.
export function useDocs() {
  const [docs, setDocs] = useState<Doc[]>(() => [
    { id: nextId(), type: 'sql', title: 'SQL', text: '' },
  ]);
  const [activeId, setActiveId] = useState(() => docs[0]?.id);

  const openObject = useCallback(
    (kind: string, name: string) => {
      const found = docs.find((d) => d.type === 'object' && d.kind === kind && d.name === name);
      if (found) {
        setActiveId(found.id);
        return;
      }
      const doc: Doc = { id: nextId(), type: 'object', kind, name };
      setDocs((list) => [...list, doc]);
      setActiveId(doc.id);
    },
    [docs],
  );

  const openSql = useCallback((title: string, text: string) => {
    const doc: Doc = { id: nextId(), type: 'sql', title, text };
    setDocs((list) => [...list, doc]);
    setActiveId(doc.id);
  }, []);

  const setText = useCallback((id: string, text: string) => {
    setDocs((list) => list.map((d) => (d.id === id && d.type === 'sql' ? { ...d, text } : d)));
  }, []);

  const close = useCallback((id: string) => {
    setDocs((list) => list.filter((d) => d.id !== id));
  }, []);

  const active = docs.find((d) => d.id === activeId) ?? docs.at(-1);

  return { docs, active, setActiveId, openObject, openSql, setText, close };
}
