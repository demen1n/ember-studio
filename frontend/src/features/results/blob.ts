// A BLOB cell that stays on the Go side until the viewer asks for it.
export interface BlobRef {
  blob: 'text' | 'binary';
  size: number;
  preview?: string;
  hash?: string; // of a text, to tell whether it changed
}

export type Row = unknown[];

export function isBlobRef(v: unknown): v is BlobRef {
  return typeof v === 'object' && v !== null && 'blob' in v;
}

// FileRef is a file chosen for a binary BLOB; it is read when the row is
// saved. file is its token on the Go side.
export interface FileRef {
  file: string;
  name: string;
  size: number;
}

export function isFileRef(v: unknown): v is FileRef {
  return typeof v === 'object' && v !== null && 'file' in v;
}

export function sizeText(n: number): string {
  if (n < 1024) return `${String(n)} Б`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} КБ`;
  return `${(n / 1024 / 1024).toFixed(1)} МБ`;
}
