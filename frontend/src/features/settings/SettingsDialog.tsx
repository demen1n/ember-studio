import { useState } from 'react';

import {
  familyCss,
  installedFonts,
  setCodeFont,
  setGridFont,
  useCodeFont,
  useGridFont,
  useGridFontCss,
} from '../../app/fonts';
import {
  codeFontSize,
  defaultFonts,
  gridFontSize,
  interfaceScale,
  updateSettings,
  useDateFormat,
  useSettings,
} from '../../app/settings';
import { asDateFormat, showDate } from '../results/dates';
import { asDecimalMark } from '../results/numbers';
import { scales } from '../../app/scale';
import type { ThemeChoice } from '../../app/settings';
import { setThemeChoice, useThemeChoice } from '../../app/theme';
import { FontFamilyField } from './FontFamilyField';

const preview = `SELECT ID, NAME FROM CUSTOMER -- заказчики
 WHERE ID <> 0 AND TOTAL >= 100.50 || 'Il1 O0'`;

const sizes = ({ min, max }: { min: number; max: number }) =>
  Array.from({ length: max - min + 1 }, (_, i) => min + i);

interface SizeSelectProps {
  value: number;
  range: { min: number; max: number };
  onChange: (n: number) => void;
}

function SizeSelect({ value, range, onChange }: SizeSelectProps) {
  return (
    <select
      value={value}
      onChange={(e) => {
        onChange(Number(e.target.value));
      }}
    >
      {sizes(range).map((n) => (
        <option key={n} value={n}>
          {n}
        </option>
      ))}
    </select>
  );
}

// SettingsDialog changes the settings of the program; a change shows at once
// everywhere.
interface SettingsDialogProps {
  onSnippets: () => void;
  onClose: () => void;
}

export function SettingsDialog({ onSnippets, onClose }: SettingsDialogProps) {
  const theme = useThemeChoice();
  const scale = useSettings((s) => s.scale);
  const code = useCodeFont();
  const grid = useGridFont();
  const gridCss = useGridFontCss();
  const dateFormat = useDateFormat();
  const decimalMark = useSettings((s) => s.decimalMark);
  const endIdleTx = useSettings((s) => s.endIdleTx);
  const [fonts] = useState(installedFonts);
  const [custom, setCustom] = useState(grid.family !== '' && grid.family !== 'code');
  return (
    <div className="modal-backdrop">
      <div className="modal settings">
        <h2>Настройки</h2>
        <fieldset>
          <legend>Оформление</legend>
          <label>
            Тема
            <select
              value={theme}
              onChange={(e) => {
                setThemeChoice(e.target.value as ThemeChoice);
              }}
            >
              <option value="system">Как в системе</option>
              <option value="light">Светлая</option>
              <option value="dark">Тёмная</option>
            </select>
          </label>
          <label title="Размер текста, кнопок и отступов. У кода и таблиц с данными свой размер шрифта, ниже">
            Масштаб интерфейса
            <select
              value={scale}
              onChange={(e) => {
                updateSettings({ scale: Number(e.target.value) });
              }}
            >
              {scales.map((n) => (
                <option key={n} value={n}>
                  {n} %
                </option>
              ))}
            </select>
          </label>
        </fieldset>
        <fieldset>
          <legend>Шрифт кода</legend>
          <label>
            Семейство
            <FontFamilyField
              value={code.family}
              fonts={fonts}
              onChange={(family) => {
                setCodeFont({ family });
              }}
            />
          </label>
          <div className="settings-row">
            <label title="В редакторе: Ctrl+колёсико, Ctrl+=, Ctrl+−, Ctrl+0">
              Размер{' '}
              <SizeSelect
                value={code.size}
                range={codeFontSize}
                onChange={(size) => {
                  setCodeFont({ size });
                }}
              />
            </label>
            <label title="Знаки вроде <> и >= одним символом, если они есть в шрифте">
              <input
                type="checkbox"
                checked={code.ligatures}
                onChange={(e) => {
                  setCodeFont({ ligatures: e.target.checked });
                }}
              />{' '}
              Лигатуры
            </label>
          </div>
          <pre
            style={{
              fontFamily: familyCss(code.family),
              fontSize: code.size,
              fontVariantLigatures: code.ligatures ? 'normal' : 'none',
            }}
          >
            {preview}
          </pre>
        </fieldset>
        <fieldset>
          <legend>Шрифт таблиц с данными</legend>
          <div className="settings-row">
            <label>
              Семейство{' '}
              <select
                value={custom ? 'custom' : grid.family}
                onChange={(e) => {
                  const v = e.target.value;
                  setCustom(v === 'custom');
                  setGridFont({ family: v === 'custom' ? '' : v });
                }}
              >
                <option value="">Как у интерфейса</option>
                <option value="code">Как у кода</option>
                <option value="custom">Другой…</option>
              </select>
            </label>
            <label>
              Размер{' '}
              <SizeSelect
                value={grid.size}
                range={gridFontSize}
                onChange={(size) => {
                  setGridFont({ size });
                }}
              />
            </label>
          </div>
          {custom && (
            <FontFamilyField
              value={grid.family}
              fonts={fonts}
              onChange={(family) => {
                setGridFont({ family });
              }}
            />
          )}
          <div className="settings-sample" style={{ fontFamily: gridCss, fontSize: grid.size }}>
            1 234 567.50 · {showDate('2026-12-15', dateFormat)} · Текст в таблице
          </div>
        </fieldset>
        <fieldset>
          <legend>Даты и числа</legend>
          <label title="В таблицах с данными, при копировании ячейки и в экспорте в CSV и XLSX">
            Формат дат{' '}
            <select
              value={dateFormat}
              onChange={(e) => {
                updateSettings({ dateFormat: asDateFormat(e.target.value) });
              }}
            >
              <option value="dmy">31.12.2026</option>
              <option value="iso">2026-12-31</option>
            </select>
          </label>
          <label title="Как в региональных настройках Excel: иначе 12.05 он примет за дату. Одна ячейка копируется как есть, с точкой">
            Дробная часть в CSV и при копировании таблицы{' '}
            <select
              value={decimalMark}
              onChange={(e) => {
                updateSettings({ decimalMark: asDecimalMark(e.target.value) });
              }}
            >
              <option value="comma">1234,50</option>
              <option value="point">1234.50</option>
            </select>
          </label>
        </fieldset>
        <fieldset>
          <legend>Транзакции</legend>
          <label title="Полученные строки остаются на экране. Транзакции с изменениями не завершаются никогда">
            <input
              type="checkbox"
              checked={endIdleTx}
              onChange={(e) => {
                updateSettings({ endIdleTx: e.target.checked });
              }}
            />{' '}
            Rollback через 10 минут простоя, если изменений не было
          </label>
        </fieldset>
        <div className="actions">
          <button
            type="button"
            onClick={() => {
              setCustom(false);
              updateSettings({
                ...defaultFonts,
                scale: interfaceScale.initial,
                dateFormat: 'dmy',
                decimalMark: 'comma',
                endIdleTx: false,
              });
            }}
          >
            По умолчанию
          </button>
          <button type="button" onClick={onSnippets}>
            Сниппеты…
          </button>
          <span className="grow" />
          <button type="button" className="primary" onClick={onClose}>
            Закрыть
          </button>
        </div>
      </div>
    </div>
  );
}
