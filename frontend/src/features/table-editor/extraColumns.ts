// Columns of the grid that are shown on demand.
import { useScale } from '../../app/scale';
import { useStoredFlag } from '../../shared/useStoredSize';

export type ExtraColumn = 'charset' | 'collate' | 'computed' | 'target';

const widths: Record<ExtraColumn, number> = {
  charset: 100,
  collate: 130,
  computed: 180,
  target: 160,
};

export const extraTitles: Record<ExtraColumn, string> = {
  charset: 'Charset',
  collate: 'Collate',
  computed: 'Computed by',
  target: 'Ссылается на',
};

export interface ExtraColumns {
  shown: { id: ExtraColumn; width: number }[];
  all: { id: ExtraColumn; on: boolean; toggle: () => void }[];
}

export function useExtraColumns(): ExtraColumns {
  const scale = useScale();
  const flags = {
    charset: useStoredFlag('te.col.charset', false),
    collate: useStoredFlag('te.col.collate', false),
    computed: useStoredFlag('te.col.computed', false),
    target: useStoredFlag('te.col.target', false),
  };
  const all = (Object.keys(flags) as ExtraColumn[]).map((id) => {
    const [on, set] = flags[id];
    return {
      id,
      on,
      toggle: () => {
        set(!on);
      },
    };
  });
  const shown = all.filter((c) => c.on).map(({ id }) => ({ id, width: widths[id] * scale }));
  return { shown, all };
}
