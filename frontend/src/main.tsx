import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import './monaco/setup';
import { App } from './app/App';
import { initCodeZoom } from './app/codeZoom';
import { initFonts } from './app/fonts';
import { reloadWindow } from './app/reload';
import { applyScale } from './app/scale';
import { initSettings } from './app/settings';
import { applyTheme } from './app/theme';
import { registerSqlProviders } from './features/sql-editor/providers';
import { ErrorBoundary } from './shared/ErrorBoundary';
import { reportUncaught } from './shared/report';

reportUncaught();
registerSqlProviders();

const container = document.getElementById('root');
if (!container) {
  throw new Error('root element not found');
}

await initSettings();
applyTheme();
applyScale();
await initFonts();
initCodeZoom();

createRoot(container).render(
  <StrictMode>
    <ErrorBoundary
      where="app"
      title="Окно не удалось показать"
      hint="Перезагрузка закроет соединения и откатит открытые транзакции. Текст SQL-редакторов сохранён в черновиках."
      action="Перезагрузить окно"
      onRestart={() => {
        void reloadWindow();
      }}
    >
      {() => <App />}
    </ErrorBoundary>
  </StrictMode>,
);
