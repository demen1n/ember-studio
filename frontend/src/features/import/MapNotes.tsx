interface MapNotesProps {
  warnings: string[]; // the load cannot start
  hints: string[]; // it can
}

// MapNotes tells what is wrong with a mapping and what to check in it.
export function MapNotes({ warnings, hints }: MapNotesProps) {
  return (
    <>
      {warnings.length > 0 && (
        <div className="warn-banner">
          {warnings.map((w) => (
            <div key={w}>{w}</div>
          ))}
        </div>
      )}
      {hints.length > 0 && (
        <div className="info-banner">
          {hints.map((h) => (
            <div key={h}>{h}</div>
          ))}
        </div>
      )}
    </>
  );
}
