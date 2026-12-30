import { memo } from 'react';

import { ExplorerTree, type ExplorerActions } from './ExplorerTree';
import { useExplorer } from './useExplorer';
import { useFavorites } from './useFavorites';
import { Icon } from '../../shared/Icon';

interface ExplorerPanelProps {
  connId: string;
  profileId: string;
  actions: Omit<ExplorerActions, 'refresh'>;
}

// ExplorerPanel is the tree of objects with its filter. With thousands of open
// nodes it takes long to draw: a change of the workspace alone does not.
export const ExplorerPanel = memo(function ExplorerPanel(props: ExplorerPanelProps) {
  const { connId, profileId, actions } = props;
  const { favorites, toggle } = useFavorites(profileId);
  const ex = useExplorer(connId, favorites);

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
        favorites={favorites}
        onFavorite={toggle}
        filtering={ex.filter !== ''}
        actions={{ ...actions, refresh: () => void ex.refresh() }}
      />
    </aside>
  );
});
