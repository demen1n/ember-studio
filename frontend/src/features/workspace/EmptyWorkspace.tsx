interface EmptyWorkspaceProps {
  onNewSql: () => void;
  onNewScript: () => void;
  onOpenScript: () => void;
  onImport: () => void;
  onSearch: () => void;
}

// EmptyWorkspace is shown when all tabs are closed.
export function EmptyWorkspace(p: EmptyWorkspaceProps) {
  return (
    <div className="empty empty-actions">
      <button type="button" className="primary" onClick={p.onNewSql}>
        Новый SQL-редактор
      </button>
      <button type="button" onClick={p.onNewScript}>
        Новый скрипт
      </button>
      <button type="button" onClick={p.onOpenScript}>
        Открыть скрипт из файла…
      </button>
      <button type="button" onClick={p.onImport}>
        Импорт данных в таблицу…
      </button>
      <button type="button" onClick={p.onSearch}>
        Поиск в метаданных <kbd>Ctrl+Shift+F</kbd>
      </button>
      <p className="muted">
        Объект открывают двойным щелчком в дереве или по имени: <kbd>Ctrl+P</kbd>.
      </p>
    </div>
  );
}
