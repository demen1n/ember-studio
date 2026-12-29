// Place is a place in the source of a routine: a search hit. Line counts
// from the start of the stored source, which ends the editor part and has
// lines lines. seq changes to show the same place again.
export interface Place {
  part: number;
  line: number;
  column: number;
  length: number;
  lines: number;
  seq: number;
}

// MemberPlace is a routine of a package, wherever its text is now.
export interface MemberPlace {
  member: { kind: string; name: string };
  seq: number;
}

// Goto is what to show in an object that opens.
export type Goto = Place | MemberPlace;

// OpenObject opens an object, or shows its tab.
export type OpenObject = (kind: string, name: string, goto?: Goto) => void;

export const memberGoto = (kind: string, name: string): MemberPlace => ({
  member: { kind, name },
  seq: Date.now(),
});
