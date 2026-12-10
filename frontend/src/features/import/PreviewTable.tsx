interface PreviewTableProps {
  columns: string[];
  rows: string[][];
}

// PreviewTable shows the first rows of a file as they will be read.
export function PreviewTable({ columns, rows }: PreviewTableProps) {
  return (
    <table className="te-grid import-preview">
      <thead>
        <tr>
          {columns.map((c, i) => (
            <th key={i}>{c}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((r, i) => (
          <tr key={i}>
            {columns.map((_, j) => (
              <td key={j}>{r[j] ?? ''}</td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
