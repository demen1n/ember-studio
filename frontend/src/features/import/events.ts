// Payloads of the import events; Wails generates types for method results
// only, these follow internal/api/import_run.go.

export interface ImportCounts {
  read: number;
  loaded: number;
  failed: number;
}

export interface ImportProgress extends ImportCounts {
  runId: string;
}

export interface RowError {
  line: number;
  values: string[];
  error: string;
}

export interface ImportDone extends ImportCounts {
  runId: string;
  committed: number;
  cleared: number; // rows deleted for good (dry run: would be), -1 without clearing
  unknown: boolean; // the connection was lost during a COMMIT
  unknownRows: number; // rows it was to save
  dryRun: boolean;
  canceled: boolean;
  error: string;
  elapsedMs: number;
  errors: RowError[]; // the first failed rows
  kept: number; // failed rows in the report
}
