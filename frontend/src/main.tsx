import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import './monaco/setup';
import { App } from './app/App';
import { registerSqlProviders } from './features/sql-editor/providers';
import { reportUncaught } from './shared/report';

reportUncaught();
registerSqlProviders();

const container = document.getElementById('root');
if (!container) {
  throw new Error('root element not found');
}

createRoot(container).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
