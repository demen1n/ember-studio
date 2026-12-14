import { gridFontMax, gridFontMin, setGridFont, useGridFont } from '../../app/gridFont';

// GridFontControl changes the font size of all data grids.
export function GridFontControl() {
  const size = useGridFont();
  return (
    <span className="grid-font" title="Размер шрифта таблиц">
      <button
        type="button"
        disabled={size <= gridFontMin}
        onClick={() => {
          setGridFont(size - 1);
        }}
      >
        A−
      </button>
      <span>{size}</span>
      <button
        type="button"
        disabled={size >= gridFontMax}
        onClick={() => {
          setGridFont(size + 1);
        }}
      >
        A+
      </button>
    </span>
  );
}
