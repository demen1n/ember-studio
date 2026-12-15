import { setGridFont, useGridFont } from '../../app/fonts';
import { gridFontSize } from '../../app/settings';

// GridFontControl changes the font size of all data grids.
export function GridFontControl() {
  const { size } = useGridFont();
  return (
    <span className="grid-font" title="Размер шрифта таблиц">
      <button
        type="button"
        disabled={size <= gridFontSize.min}
        onClick={() => {
          setGridFont({ size: size - 1 });
        }}
      >
        A−
      </button>
      <span>{size}</span>
      <button
        type="button"
        disabled={size >= gridFontSize.max}
        onClick={() => {
          setGridFont({ size: size + 1 });
        }}
      >
        A+
      </button>
    </span>
  );
}
