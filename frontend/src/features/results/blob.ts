// A BLOB cell that stays on the Go side until the viewer asks for it.
export interface BlobRef {
  blob: 'text' | 'binary';
  size: number;
  preview?: string;
}

export type Row = unknown[];

export function isBlobRef(v: unknown): v is BlobRef {
  return typeof v === 'object' && v !== null && 'blob' in v;
}
