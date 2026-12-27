import { useState } from 'react';

import type { importer } from '../../wailsjs/go/models';
import { parseBounds, toggleBound } from './bounds';
import { FixedRuler } from './FixedRuler';
import { delimiters, encodings, type FileOpts, formats } from './model';
import { PreviewTable } from './PreviewTable';

interface FileStepProps {
  file?: FileOpts;
  preview?: importer.Preview;
  onPick: () => void;
  onPaste: () => void;
  onChange: (o: FileOpts) => void;
}

const pasteHint = 'Диапазон, скопированный из Excel или LibreOffice';

// FileStep picks a file or takes the clipboard, and says how to read it.
export function FileStep({ file, preview, onPick, onPaste, onChange }: FileStepProps) {
  if (!file) {
    return (
      <div className="import-step">
        <button type="button" className="primary" onClick={onPick}>
          Выбрать файл…
        </button>
        <button type="button" onClick={onPaste} title={pasteHint}>
          Вставить из буфера обмена
        </button>
        <span className="muted">CSV, TSV, TXT, XLSX или DBF</span>
      </div>
    );
  }
  const pasted = file.label !== '';
  const set = (patch: Partial<FileOpts>) => {
    onChange({ ...file, ...patch });
  };
  return (
    <div className="te-columns">
      <div className="import-step">
        <button type="button" onClick={onPick}>
          Другой файл…
        </button>
        <button type="button" onClick={onPaste} title={pasteHint}>
          Из буфера
        </button>
        <span className="import-path" title={pasted ? pasteHint : file.path}>
          {pasted ? file.label : file.path}
        </span>
        {!pasted && (
          <select
            value={file.format}
            onChange={(e) => {
              set({ format: e.target.value, sheet: '', bounds: undefined });
            }}
          >
            {formats.map(([v, t]) => (
              <option key={v} value={v}>
                {t}
              </option>
            ))}
          </select>
        )}
        {file.format !== 'xlsx' && !pasted && (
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
        {file.format === 'fixed' && <FixedOptions file={file} set={set} />}
        {file.format === 'xlsx' && preview && (
          <XlsxOptions file={file} sheets={preview.sheets} set={set} />
        )}
      </div>
      {file.format === 'fixed' && preview && (
        <div className="te-scroll fixed-pane">
          <FixedRuler
            lines={preview.lines}
            bounds={file.bounds ?? []}
            onToggle={(pos) => {
              set({ bounds: toggleBound(file.bounds ?? [], pos) });
            }}
          />
        </div>
      )}
      {preview?.problem && (
        <div className="warn-banner">
          Файл читается с ошибками, первая: {preview.problem}. Проверьте разделитель и кавычки.
        </div>
      )}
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
        Кавычки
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

function FixedOptions({ file, set }: OptionsProps) {
  const shown = (file.bounds ?? []).join(', ');
  const [draft, setDraft] = useState<string>(); // being typed
  const apply = () => {
    if (draft === undefined) return;
    const b = parseBounds(draft);
    setDraft(undefined);
    if (b.join(', ') !== shown) set({ bounds: b });
  };
  return (
    <>
      <label title="Позиции, с которых начинаются столбцы со второго, считая с 0">
        границы{' '}
        <input
          className="import-bounds"
          value={draft ?? shown}
          onChange={(e) => {
            setDraft(e.target.value);
          }}
          onBlur={apply}
          onKeyDown={(e) => {
            if (e.key === 'Enter') apply();
          }}
        />
      </label>
      <button
        type="button"
        onClick={() => {
          set({ bounds: undefined });
        }}
      >
        Угадать
      </button>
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
