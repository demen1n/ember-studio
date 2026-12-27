import { useState } from 'react';

import type { api, search } from '../../wailsjs/go/models';
import type { Goto } from '../workspace/useDocs';
import { searchKinds, useSearch, type SearchOptions } from './useSearch';

interface SearchViewProps {
  connId: string;
  connections: api.Connection[]; // open connections, for "all of them"
  onOpen: (connId: string, kind: string, name: string, goto?: Goto) => void;
}

const kindTitles = new Map(searchKinds);
const routineKinds = new Set(['procedure', 'function', 'package', 'trigger', 'view']);

const flags: [keyof SearchOptions, string][] = [
  ['caseSensitive', 'Учитывать регистр'],
  ['wholeWords', 'Только целые слова'],
  ['regex', 'Регулярное выражение'],
  ['skipComments', 'Не искать в комментариях'],
  ['descriptions', 'Искать в описаниях'],
];

const partTitles: Record<string, string> = {
  header: 'заголовок',
  body: 'тело',
  description: 'описание',
  message: 'сообщение',
  default: 'DEFAULT',
  check: 'CHECK',
};

function partTitle(part: string): string {
  if (part.startsWith('field ')) return `поле ${part.slice(6)}`;
  if (part.startsWith('check ')) return `CHECK ${part.slice(6)}`;
  return partTitles[part] ?? part;
}

// gotoOf tells where a hit is in the editor of a routine; other objects open
// without a place.
function gotoOf(r: api.SearchResult, h: search.Hit): Goto | undefined {
  if (!routineKinds.has(r.kind) || !['', 'header', 'body'].includes(r.part)) return undefined;
  return {
    part: r.part === 'body' ? 1 : 0,
    line: h.line,
    column: h.column,
    length: h.length,
    lines: r.lines,
    seq: Date.now(),
  };
}

// SearchView finds text in the metadata of the connection or of all open
// ones and opens objects at their matches.
export function SearchView({ connId, connections, onOpen }: SearchViewProps) {
  const s = useSearch();
  const [everywhere, setEverywhere] = useState(false);
  const names = new Map(connections.map((c) => [c.id, c.name]));
  const start = () => {
    s.run(everywhere ? connections.map((c) => c.id) : [connId]);
  };
  const set = (patch: Partial<SearchOptions>) => {
    s.setOpts((o) => ({ ...o, ...patch }));
  };

  return (
    <div className="search-view">
      <form
        className="search-form"
        onSubmit={(e) => {
          e.preventDefault();
          start();
        }}
      >
        <div className="search-line">
          <input
            autoFocus
            placeholder="Что искать"
            value={s.opts.text}
            onChange={(e) => {
              set({ text: e.target.value });
            }}
          />
          {s.busy ? (
            <button type="button" onClick={s.stop}>
              Остановить
            </button>
          ) : (
            <button type="submit" className="primary" disabled={s.opts.text === ''}>
              Найти
            </button>
          )}
        </div>
        <div className="search-options">
          {flags.map(([k, title]) => (
            <label key={k}>
              <input
                type="checkbox"
                checked={!!s.opts[k]}
                onChange={(e) => {
                  set({ [k]: e.target.checked });
                }}
              />
              {title}
            </label>
          ))}
          {connections.length > 1 && (
            <label>
              <input
                type="checkbox"
                checked={everywhere}
                onChange={(e) => {
                  setEverywhere(e.target.checked);
                }}
              />
              Во всех открытых подключениях
            </label>
          )}
        </div>
        <div className="search-options">
          {searchKinds.map(([k, title]) => (
            <label key={k}>
              <input
                type="checkbox"
                checked={s.opts.kinds.has(k)}
                onChange={(e) => {
                  const kinds = new Set(s.opts.kinds);
                  if (e.target.checked) kinds.add(k);
                  else kinds.delete(k);
                  set({ kinds });
                }}
              />
              {title}
            </label>
          ))}
        </div>
      </form>
      {s.error && <div className="tree-error">{s.error}</div>}
      {s.busy && <div className="muted search-status">Поиск…</div>}
      {s.results && !s.busy && (
        <div className="muted search-status">
          {s.results.length === 0
            ? 'Ничего не найдено'
            : `Найдено объектов: ${String(s.results.length)}`}
        </div>
      )}
      <div className="search-results">
        {s.results?.map((r) => (
          <div key={`${r.connId}:${r.kind}:${r.name}:${r.part}`} className="search-result">
            <div
              className="search-object"
              onDoubleClick={() => {
                onOpen(r.connId, r.kind, r.name, r.hits[0] && gotoOf(r, r.hits[0]));
              }}
            >
              <span className="muted">{kindTitles.get(r.kind) ?? r.kind}</span>{' '}
              <strong>{r.name}</strong>
              {r.part && <span className="muted"> · {partTitle(r.part)}</span>}
              {everywhere && <span className="muted"> · {names.get(r.connId) ?? ''}</span>}
              <span className="muted"> ({r.total})</span>
            </div>
            {r.hits.map((h) => (
              <div
                key={`${String(h.line)}:${String(h.column)}`}
                className="search-hit"
                title="Двойной щелчок — открыть"
                onDoubleClick={() => {
                  onOpen(r.connId, r.kind, r.name, gotoOf(r, h));
                }}
              >
                <span className="search-line-no">{h.line}</span>
                <HitText hit={h} />
              </div>
            ))}
            {r.total > r.hits.length && (
              <div className="muted search-hit">… ещё {r.total - r.hits.length}</div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

// HitText shows a line with the match highlighted. Columns count UTF-16
// units, as JavaScript strings do.
function HitText({ hit }: { hit: search.Hit }) {
  const from = hit.column - 1;
  const to = from + hit.length;
  return (
    <span className="search-text">
      {hit.text.slice(0, from)}
      <mark>{hit.text.slice(from, to)}</mark>
      {hit.text.slice(to)}
    </span>
  );
}
