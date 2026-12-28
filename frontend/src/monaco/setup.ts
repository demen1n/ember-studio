// Monaco is bundled into the exe: no CDN, the corporate network may be closed.
import './language';

import { loader } from '@monaco-editor/react';
import * as monaco from 'monaco-editor/editor';
// monaco-editor/editor is the bare API: the suggest widget, hover, snippets,
// find and the rest are separate contributions. Without them completion
// providers are registered but never called.
import 'monaco-editor/features/register.all';
import EditorWorker from 'monaco-editor/editor/editor.worker?worker';

import { registerFirebirdSql } from './firebird';
import { defineThemes } from './themes';

self.MonacoEnvironment = {
  getWorker: () => new EditorWorker(),
};

registerFirebirdSql();
defineThemes();
loader.config({ monaco });
