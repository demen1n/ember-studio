// Completion and hover for every SQL editor. Monaco providers are global
// per language, so each editor model is bound to its connection here.
import * as monaco from 'monaco-editor/editor';

import { Complete, Definition, Hover } from '../../wailsjs/go/api/App';
import type { complete } from '../../wailsjs/go/models';
import { getSettings } from '../../app/settings';
import { report } from '../../shared/report';
import { fitting, toMonaco } from '../snippets/model';

const connOf = new Map<string, string>();

// bindModel makes completion of a model use a connection; the returned
// function unbinds it.
export function bindModel(model: monaco.editor.ITextModel, connId: string): () => void {
  const key = model.uri.toString();
  connOf.set(key, connId);
  return () => {
    connOf.delete(key);
  };
}

const kinds: Record<string, monaco.languages.CompletionItemKind> = {
  table: monaco.languages.CompletionItemKind.Class,
  view: monaco.languages.CompletionItemKind.Interface,
  procedure: monaco.languages.CompletionItemKind.Method,
  function: monaco.languages.CompletionItemKind.Function,
  builtin: monaco.languages.CompletionItemKind.Function,
  package: monaco.languages.CompletionItemKind.Module,
  generator: monaco.languages.CompletionItemKind.Constant,
  exception: monaco.languages.CompletionItemKind.Event,
  field: monaco.languages.CompletionItemKind.Field,
  alias: monaco.languages.CompletionItemKind.Variable,
  variable: monaco.languages.CompletionItemKind.Variable,
  domain: monaco.languages.CompletionItemKind.TypeParameter,
  join: monaco.languages.CompletionItemKind.Reference,
  keyword: monaco.languages.CompletionItemKind.Keyword,
};

const maxItems = 300; // the Go side caps its answer

// ownSnippets are the snippets of the user that fit the word before the
// cursor. They go first: their names are chosen to be typed.
function ownSnippets(
  model: monaco.editor.ITextModel,
  position: monaco.Position,
): monaco.languages.CompletionItem[] {
  const { word, startColumn } = model.getWordUntilPosition(position);
  const before = model.getLineContent(position.lineNumber).charAt(startColumn - 2);
  return fitting(getSettings().snippets, word, before).map((s) => ({
    label: { label: s.name, description: 'сниппет' },
    kind: monaco.languages.CompletionItemKind.Snippet,
    detail: 'сниппет',
    documentation: s.text,
    insertText: toMonaco(s.text),
    insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
    sortText: ` ${s.name}`,
    range: new monaco.Range(position.lineNumber, startColumn, position.lineNumber, position.column),
  }));
}

let registered = false;

export function registerSqlProviders() {
  if (registered) {
    return;
  }
  registered = true;

  monaco.languages.registerCompletionItemProvider('sql', {
    // ':' opens the variables of a PSQL body; elsewhere the answer is empty.
    triggerCharacters: ['.', ' ', ':'],
    provideCompletionItems: async (model, position, context) => {
      const connId = connOf.get(model.uri.toString());
      if (!connId) {
        return { suggestions: [] };
      }
      const trigger =
        context.triggerKind === monaco.languages.CompletionTriggerKind.TriggerCharacter
          ? (context.triggerCharacter ?? '')
          : '';
      let res: Awaited<ReturnType<typeof Complete>>;
      try {
        res = await Complete(connId, model.getValue(), model.getOffsetAt(position), trigger);
      } catch (e) {
        report('complete', e);
        return { suggestions: [] };
      }
      const start = model.getPositionAt(res.from);
      const range = new monaco.Range(
        start.lineNumber,
        start.column,
        position.lineNumber,
        position.column,
      );
      return {
        // While the metadata load, the next letter asks again. So it does after
        // a space: more fits there than what is worth opening the list for.
        incomplete: res.loading || trigger === ' ' || res.items.length >= maxItems,
        suggestions: [
          ...ownSnippets(model, position),
          ...res.items.map((it, i) => ({
            label: { label: it.label, description: it.detail },
            kind: kinds[it.kind] ?? monaco.languages.CompletionItemKind.Text,
            detail: it.detail,
            insertText: it.insert,
            insertTextRules: it.snippet
              ? monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet
              : undefined,
            filterText: it.label,
            sortText: String(i).padStart(4, '0'),
            range,
          })),
        ],
      };
    },
  });

  monaco.languages.registerHoverProvider('sql', {
    provideHover: async (model, position) => {
      const connId = connOf.get(model.uri.toString());
      if (!connId) {
        return null;
      }
      let md: string;
      try {
        md = await Hover(connId, model.getValue(), model.getOffsetAt(position));
      } catch (e) {
        report('hover', e);
        return null;
      }
      if (!md) {
        return null;
      }
      const word = model.getWordAtPosition(position);
      return {
        contents: [{ value: md }],
        range: word
          ? new monaco.Range(
              position.lineNumber,
              word.startColumn,
              position.lineNumber,
              word.endColumn,
            )
          : undefined,
      };
    },
  });
}

// definitionAt returns the object under a position, or null.
export async function definitionAt(
  model: monaco.editor.ITextModel,
  position: monaco.IPosition,
): Promise<complete.Definition | null> {
  const connId = connOf.get(model.uri.toString());
  if (!connId) {
    return null;
  }
  try {
    return await Definition(connId, model.getValue(), model.getOffsetAt(position));
  } catch (e) {
    report('definition', e);
    return null;
  }
}
