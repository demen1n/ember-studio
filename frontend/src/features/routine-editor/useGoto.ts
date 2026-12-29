import * as monaco from 'monaco-editor/editor';
import { type RefObject, useEffect } from 'react';

import { FindPackageRoutine } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { report } from '../../shared/report';
import type { CodeEditor } from '../sql-editor/SqlEditor';
import type { Goto, MemberPlace, Place } from '../workspace/goto';

interface GotoEvents {
  setTab: (part: number) => void;
  warn: (text: string) => void;
}

// useGoto shows the place asked for once the source is loaded and the
// editors of its parts are mounted. parts is their number, 0 before a load.
export function useGoto(
  goto: Goto | undefined,
  parts: number,
  editors: RefObject<CodeEditor[]>,
  { setTab, warn }: GotoEvents,
) {
  useEffect(() => {
    if (!goto || parts === 0) return;
    let stopped = false;
    let tries = 0;
    const show = () => {
      const eds = editors.current.slice(0, parts);
      // Not every: it skips the holes of the editors not mounted yet.
      if (eds.filter(Boolean).length < parts) {
        if (++tries < 20) frame = requestAnimationFrame(show);
        return;
      }
      if (!('member' in goto)) {
        const ed = eds[goto.part];
        setTab(goto.part);
        if (ed) revealHit(ed, goto, () => stopped);
        return;
      }
      showMember(eds, goto, setTab, () => stopped).then(
        (found) => {
          if (!found && !stopped) warn(`${goto.member.name}: нет в тексте пакета`);
        },
        (e: unknown) => {
          report('package routine', e);
        },
      );
    };
    let frame = requestAnimationFrame(show);
    return () => {
      stopped = true;
      cancelAnimationFrame(frame);
    };
  }, [goto, parts, editors, setTab, warn]);
}

// showMember finds the routine in the texts on the screen: they may differ
// from those of the server.
async function showMember(
  eds: CodeEditor[],
  { member }: MemberPlace,
  setTab: (part: number) => void,
  stopped: () => boolean,
): Promise<boolean> {
  const texts = eds.map((ed) => ed.getValue());
  const found = await FindPackageRoutine(texts, member.kind, member.name);
  const at = found as api.PartPlace | null; // nil in Go
  const ed = at ? eds[at.part] : undefined;
  const model = ed?.getModel();
  if (!at || !ed || !model || stopped()) return false;
  setTab(at.part);
  const range = monaco.Range.fromPositions(
    model.getPositionAt(at.start),
    model.getPositionAt(at.end),
  );
  reveal(ed, range, stopped);
  return true;
}

// revealHit selects a hit in the editor. The source of the hit ends the
// editor text: its line n is n + editor lines - source lines.
function revealHit(ed: CodeEditor, g: Place, stopped: () => boolean) {
  const model = ed.getModel();
  if (!model) return;
  const line = Math.min(model.getLineCount(), Math.max(1, model.getLineCount() - g.lines + g.line));
  reveal(ed, new monaco.Range(line, g.column, line, g.column + g.length), stopped);
}

// reveal waits until the part is on the screen: a hidden editor has no size
// and takes no focus, and React may need more than a frame to show it.
function reveal(ed: CodeEditor, range: monaco.Range, stopped: () => boolean, tries = 60) {
  requestAnimationFrame(() => {
    if (stopped() || !ed.getModel()) return; // closed meanwhile
    if (!ed.getDomNode()?.offsetParent) {
      if (tries > 0) reveal(ed, range, stopped, tries - 1);
      return;
    }
    ed.layout();
    ed.setSelection(range);
    ed.revealRangeInCenter(range);
    ed.focus();
  });
}
