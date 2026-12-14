import { FileStep } from './FileStep';
import { LoadStep } from './LoadStep';
import { MapStep } from './MapStep';
import { mapWarnings, type Step, stepTitles } from './model';
import { RunView } from './RunView';
import { useImport } from './useImport';

interface ImportWizardProps {
  connId: string;
  table: string;
  prod: boolean;
  onDirty: (dirty: boolean) => void;
}

const steps: Step[] = ['file', 'map', 'load'];

// ImportWizard loads a CSV, fixed-width TXT, XLSX or DBF file, or a range
// pasted from a spreadsheet, into a table in three steps:
// the file, the mapping of fields, the load.
export function ImportWizard({ connId, table, prod, onDirty }: ImportWizardProps) {
  const w = useImport(connId, table, onDirty);
  const { target, preview, run } = w;
  const ready: Record<Step, boolean> = {
    file: true,
    map: !!target && !!preview && preview.columns.length > 0,
    load: !!target && !!preview && w.map.length > 0,
  };
  const warnings = target ? mapWarnings(target.fields, w.map) : [];
  const mapped = w.map.filter((m) => m.source !== 'skip').map((m) => m.field);
  const next = steps[steps.indexOf(w.step) + 1];

  return (
    <div className="table-editor">
      <div className="routine-toolbar">
        <strong>Импорт в {table}</strong>
        <div className="sub-tabs">
          {steps.map((s) => (
            <button
              key={s}
              type="button"
              className={s === w.step && !run ? 'active' : ''}
              disabled={!ready[s] || run?.running}
              onClick={() => {
                w.closeRun();
                w.goto(s);
              }}
            >
              {stepTitles[s]}
            </button>
          ))}
        </div>
        <span className="grow" />
        {!run && next && (
          <button
            type="button"
            className="primary"
            disabled={!ready[next]}
            onClick={() => {
              w.goto(next);
            }}
          >
            Далее
          </button>
        )}
      </div>
      {w.error !== '' && <div className="error-banner">{w.error}</div>}
      <div className="te-body">
        {run ? (
          <RunView
            run={run}
            columns={w.columns}
            onCancel={w.cancel}
            onSaveReport={w.saveReport}
            onClose={w.closeRun}
          />
        ) : (
          <>
            {w.step === 'file' && (
              <FileStep
                file={w.file}
                preview={preview}
                onPick={w.pick}
                onPaste={w.paste}
                onChange={w.loadPreview}
              />
            )}
            {w.step === 'map' && target && (
              <MapStep
                fields={target.fields}
                generators={target.generators}
                columns={w.columns}
                map={w.map}
                onChange={w.setMap}
                byName={w.byName}
                onByName={w.setByName}
              />
            )}
            {w.step === 'load' && (
              <LoadStep
                options={w.options}
                mapped={mapped}
                sql={w.sql}
                prod={prod}
                table={table}
                blocked={warnings.length > 0 || w.sql === ''}
                onChange={w.setOptions}
                onStart={w.start}
              />
            )}
          </>
        )}
      </div>
    </div>
  );
}
