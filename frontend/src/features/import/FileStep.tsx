import type { importer } from '../../wailsjs/go/models';
import { delimiters, encodings, type FileOpts } from './model';
import { PreviewTable } from './PreviewTable';

interface FileStepProps {
  file?: FileOpts;
  preview?: importer.Preview;
  onPick: () => void;
  onChange: (o: FileOpts) => void;
}

// FileStep picks a file and says how to read it.
export function FileStep({ file, preview, onPick, onChange }: FileStepProps) {
  if (!file) {
    return (
      <div className="import-step">
        <button type="button" className="primary" onClick={onPick}>
          Выбрать файл…
        </button>
        <span className="muted">CSV, TSV, XLSX или DBF</span>
      </div>
    );
  }
  const set = (patch: Partial<FileOpts>) => {
    onChange({ ...file, ...patch });
  };
  return (
    <div className="te-columns">
      <div className="import-step">
        <button type="button" onClick={onPick}>
          Другой файл…
        </button>
        <span className="import-path" title={file.path}>
          {file.path}
        </span>
        <select
          value={file.format}
          onChange={(e) => {
            set({ format: e.target.value, sheet: '' });
          }}
        >
          <option value="csv">CSV / TSV</option>
          <option value="xlsx">XLSX</option>
          <option value="dbf">DBF</option>
        </select>
        {file.format !== 'xlsx' && (
          <label>
            кодировка{' '}
            <select
              value={file.encoding}
              onChange={(e) => {
                set({ encoding: e.target.value });
              }}
            >
              {encodings.map(([v, t]) => (
                <option key={v} value={v}>
                  {t}
                </option>
              ))}
            </select>
            {file.encoding === 'auto' && preview && (
              <span className="muted"> {preview.encoding}</span>
            )}
          </label>
        )}
        {file.format === 'csv' && <CsvOptions file={file} set={set} />}
        {file.format === 'xlsx' && preview && (
          <XlsxOptions file={file} sheets={preview.sheets} set={set} />
        )}
      </div>
      <div className="te-scroll">
        {preview && <PreviewTable columns={preview.columns} rows={preview.rows} />}
      </div>
    </div>
  );
}

interface OptionsProps {
  file: FileOpts;
  set: (patch: Partial<FileOpts>) => void;
}

function CsvOptions({ file, set }: OptionsProps) {
  return (
    <>
      <label>
        разделитель{' '}
        <select
          value={file.delimiter}
          onChange={(e) => {
            set({ delimiter: e.target.value });
          }}
        >
          {delimiters.map(([v, t]) => (
            <option key={v} value={v}>
              {t}
            </option>
          ))}
        </select>
      </label>
      <label>
        <input
          type="checkbox"
          checked={file.quote}
          onChange={(e) => {
            set({ quote: e.target.checked });
          }}
        />{' '}
        кавычки
      </label>
      <label>
        <input
          type="checkbox"
          checked={file.header}
          onChange={(e) => {
            set({ header: e.target.checked });
          }}
        />{' '}
        первая строка — заголовок
      </label>
    </>
  );
}

function XlsxOptions({ file, sheets, set }: OptionsProps & { sheets: string[] }) {
  return (
    <>
      <label>
        лист{' '}
        <select
          value={file.sheet}
          onChange={(e) => {
            set({ sheet: e.target.value });
          }}
        >
          {sheets.map((s) => (
            <option key={s} value={s}>
              {s}
            </option>
          ))}
        </select>
      </label>
      <label>
        строка заголовка{' '}
        <input
          type="number"
          min={0}
          className="import-num"
          value={file.headerRow}
          onChange={(e) => {
            set({ headerRow: Math.max(0, Number(e.target.value)) });
          }}
        />
      </label>
      <span className="muted">0 — без заголовка</span>
    </>
  );
}
