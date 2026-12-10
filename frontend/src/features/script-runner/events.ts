// Payloads of the script events; Wails generates types for method results
// only, these follow internal/api/scripts.go.
import type { api } from '../../wailsjs/go/models';

export type ItemStatus = 'pending' | 'ok' | 'error' | 'skipped' | 'rolled-back';

export interface ScriptEvent {
  index: number;
  status: ItemStatus;
  elapsedMs: number;
  affected: number;
  error?: api.SQLError | null;
  note: string;
}

export interface ScriptProgress {
  runId: string;
  events: ScriptEvent[];
}

export interface ScriptDone {
  runId: string;
  ok: number;
  failed: number;
  skipped: number;
  rolledBack: number;
  canceled: boolean;
  error: string;
  elapsedMs: number;
}
