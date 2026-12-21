import { ExplorerTree, type ExplorerActions } from './ExplorerTree';
import { useExplorer } from './useExplorer';
import { Icon } from '../../shared/Icon';

interface ExplorerPanelProps {
  connId: string;
  actions: Omit<ExplorerActions, 'refresh'>;
}

export function ExplorerPanel({ connId, actions }: ExplorerPanelProps) {
  const ex = useExplorer(connId);

  return (
    <aside className="explorer">
      <div className="explorer-toolbar">
        <input
          type="search"
          placeholder="Фильтр объектов"
          value={ex.filter}
          onChange={(e) => {
            ex.setFilter(e.target.value);
          }}
        />
        <button
          type="button"
          className="toggle"
          title={ex.showSystem ? 'Скрыть системные объекты' : 'Показать системные объекты'}
          aria-pressed={ex.showSystem}
          onClick={() => {
            ex.setShowSystem(!ex.showSystem);
          }}
        >
          RDB$
        </button>
        <button
          type="button"
          title="Обновить метаданные"
          onClick={() => void ex.refresh()}
          disabled={ex.loading}
        >
          <Icon name="refresh" />
        </button>
      </div>
      {ex.error && <div className="tree-error">{ex.error}</div>}
      {ex.loading && <div className="muted explorer-loading">Загрузка метаданных…</div>}
      <ExplorerTree
        connId={connId}
        revision={ex.revision}
        groups={ex.groups}
        filtering={ex.filter !== ''}
        actions={{ ...actions, refresh: () => void ex.refresh() }}
      />
    </aside>
  );
}
