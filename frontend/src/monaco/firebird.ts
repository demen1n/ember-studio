// Firebird SQL and PSQL for Monaco. The language keeps the id "sql", which
// the editors and completion providers use. Monaco's own "sql" is T-SQL.
import * as monaco from 'monaco-editor/editor';

import { builtins, keywords, types } from './firebirdWords';

const conf: monaco.languages.LanguageConfiguration = {
  comments: { lineComment: '--', blockComment: ['/*', '*/'] },
  brackets: [
    ['(', ')'],
    ['[', ']'],
  ],
  autoClosingPairs: [
    { open: '(', close: ')' },
    { open: '[', close: ']' },
    { open: "'", close: "'", notIn: ['string', 'comment'] },
    { open: '"', close: '"', notIn: ['string', 'comment'] },
  ],
  surroundingPairs: [
    { open: '(', close: ')' },
    { open: "'", close: "'" },
    { open: '"', close: '"' },
  ],
  // Monaco's default word, but with $ inside: ABC$DEF is one name.
  wordPattern: /(-?\d*\.\d\w*)|([^`~!@#%^&*()\-=+[{\]}\\|;:'",.<>/?\s]+)/g,
};

const language: monaco.languages.IMonarchLanguage = {
  defaultToken: '',
  tokenPostfix: '.sql',
  ignoreCase: true,
  brackets: [
    { open: '(', close: ')', token: 'delimiter.parenthesis' },
    { open: '[', close: ']', token: 'delimiter.square' },
  ],
  types,
  keywords,
  builtins,
  tokenizer: {
    root: [
      [/\s+/, 'white'],
      [/--.*$/, 'comment'],
      [/\/\*/, 'comment', '@comment'],
      // q-strings: q'{...}', q'(...)', q'[...]', q'<...>' or q'X...X'.
      [/[qQ]'\{/, 'string', '@qbrace'],
      [/[qQ]'\(/, 'string', '@qparen'],
      [/[qQ]'\[/, 'string', '@qsquare'],
      [/[qQ]'</, 'string', '@qangle'],
      [/[qQ]'(.)/, { token: 'string', next: '@qstring.$1' }],
      [/[xX]'/, 'string', '@string'],
      [/'/, 'string', '@string'],
      [/"/, 'identifier.quote', '@quoted'],
      [/:[a-zA-Z_][\w$]*/, 'variable'],
      [/:"(?:[^"]|"")*"/, 'variable'],
      [/0[xX][0-9a-fA-F]+/, 'number.hex'],
      [/(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?/, 'number'],
      [
        /[a-zA-Z_][\w$]*/,
        {
          cases: {
            '@types': 'type',
            '@keywords': 'keyword',
            '@builtins': 'predefined',
            '@default': 'identifier',
          },
        },
      ],
      [/[()[\]]/, '@brackets'],
      [/[;,.]/, 'delimiter'],
      [/[<>=!^~*/+\-|%]+/, 'operator'],
    ],
    comment: [
      [/[^*/]+/, 'comment'],
      [/\*\//, 'comment', '@pop'],
      [/[*/]/, 'comment'],
    ],
    string: [
      [/[^']+/, 'string'],
      [/''/, 'string'],
      [/'/, 'string', '@pop'],
    ],
    quoted: [
      [/[^"]+/, 'identifier'],
      [/""/, 'identifier'],
      [/"/, 'identifier.quote', '@pop'],
    ],
    // $S2 is the opening character of the q-string.
    qstring: [
      [
        /(.)'/,
        {
          cases: {
            '$1==$S2': { token: 'string', next: '@pop' },
            '@default': 'string',
          },
        },
      ],
      [/./, 'string'],
    ],
    qbrace: [
      [/\}'/, 'string', '@pop'],
      [/./, 'string'],
    ],
    qparen: [
      [/\)'/, 'string', '@pop'],
      [/./, 'string'],
    ],
    qsquare: [
      [/\]'/, 'string', '@pop'],
      [/./, 'string'],
    ],
    qangle: [
      [/>'/, 'string', '@pop'],
      [/./, 'string'],
    ],
  },
};

export function registerFirebirdSql() {
  monaco.languages.register({ id: 'sql', extensions: ['.sql'], aliases: ['Firebird SQL', 'sql'] });
  monaco.languages.setLanguageConfiguration('sql', conf);
  monaco.languages.setMonarchTokensProvider('sql', language);
}
