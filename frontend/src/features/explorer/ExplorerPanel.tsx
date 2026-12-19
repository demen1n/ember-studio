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
          placeholder="Фильтр"
          value={ex.filter}
          onChange={(e) => {
            ex.setFilter(e.target.value);
          }}
        />
        <button
          type="button"
          className="icon"
          title="Обновить метаданные"
          onClick={() => void ex.refresh()}
          disabled={ex.loading}
        >
          <Icon name="refresh" />
        </button>
      </div>
      <label className="explorer-system">
        <input
          type="checkbox"
          checked={ex.showSystem}
          onChange={(e) => {
            ex.setShowSystem(e.target.checked);
          }}
        />
        системные объекты
      </label>
      {ex.error && <div className="tree-error">{ex.error}</div>}
      {ex.loading && <div className="muted explorer-loading">загрузка метаданных…</div>}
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
