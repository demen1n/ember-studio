import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import './monaco/setup';
import { App } from './app/App';
import { initCodeZoom } from './app/codeZoom';
import { initFonts } from './app/fonts';
import { initSettings } from './app/settings';
import { applyTheme } from './app/theme';
import { registerSqlProviders } from './features/sql-editor/providers';
import { reportUncaught } from './shared/report';

reportUncaught();
registerSqlProviders();

const container = document.getElementById('root');
if (!container) {
  throw new Error('root element not found');
}

await initSettings();
applyTheme();
await initFonts();
initCodeZoom();

createRoot(container).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
