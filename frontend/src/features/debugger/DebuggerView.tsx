import { useEffect, useRef, useState } from 'react';

import { EmptyState } from '../../shared/EmptyState';
import { LoadError } from '../../shared/LoadError';
import { Splitter } from '../../shared/Splitter';
import { useStoredSize } from '../../shared/useStoredSize';
import { ParamsDialog } from '../sql-editor/ParamsDialog';
import { type CodeEditor, SqlEditor } from '../sql-editor/SqlEditor';
import type { ParamValues } from '../sql-editor/useSqlRunner';
import { CommitDialog } from './CommitDialog';
import { marksOf, onMarginClick, reveal } from './marks';
import { breakLine, notes } from './model';
import { useDebugger } from './useDebugger';
import { useDebugKeys } from './useDebugKeys';
import { StackPanel } from './StackPanel';
import type { DebugTarget } from './target';
import { RowsPanel, VariablesPanel } from './VariablesPanel';
import './debugger.css';

interface DebuggerViewProps {
  connId: string;
  docId: string;
  target: DebugTarget;
  prod: boolean;
  readOnly: boolean;
  onBusy: (docId: string, busy: boolean) => void;
  onOpenObject: (kind: string, name: string) => void;
}

// DebuggerView steps through a routine or an EXECUTE BLOCK.
export function DebuggerView(props: DebuggerViewProps) {
  const { connId, docId, target, prod, readOnly, onBusy, onOpenObject } = props;
  const [busyOf] = useState(() => (b: boolean) => {
    onBusy(docId, b);
  });
  const d = useDebugger(connId, docId, target, busyOf);
  const [asking, setAsking] = useState(false);
  const [committing, setCommitting] = useState(false);
  const [last, setLast] = useState<ParamValues>({});
  const [width, setWidth] = useStoredSize('debugger', 420, 200, 1200);
  const [editor, setEditor] = useState<CodeEditor>();
  const root = useRef<HTMLDivElement>(null);
  const { program, state, frame, breakpoints, busy } = d;
  const deep = (state?.frames.length ?? 0) > 1;
  const paused = state?.status === 'paused';
  const canRun = paused && !busy && !state.refusal;

  const begin = () => {
    if (!program || busy) return;
    if (program.params.length > 0) setAsking(true);
    else void d.start({});
  };
  const go = () => {
    if (canRun && !state.lasting) void d.run('continue');
    else if (!state) begin();
  };
  const step = () => {
    if (canRun && !state.lasting) void d.run('step');
  };
  const into = () => {
    if (canRun && !state.lasting) void d.run('into');
  };
  const out = () => {
    if (canRun && !state.lasting && deep) void d.run('out');
  };
  const cursorLine = () => editor?.getPosition()?.lineNumber ?? 1;
  const toCursor = () => {
    if (!canRun || state.lasting) return;
    void d.run('continue', { line: breakLine(d.lines, cursorLine()) });
  };
  useDebugKeys(root, {
    F9: go,
    F8: step,
    F7: into,
    'Shift+F8': out,
    F4: toCursor,
    F5: () => {
      d.toggle(cursorLine());
    },
  });

  // A click in the margin sets a breakpoint, the last toggle knows the lines.
  const toggle = useRef(d.toggle);
  useEffect(() => {
    toggle.current = d.toggle;
  });
  useEffect(() => {
    if (!editor) return;
    return onMarginClick(editor, (line) => {
      toggle.current(line);
    });
  }, [editor]);

  const at = frame?.at;
  const failed = state?.status === 'failed' && d.level === 0;
  useEffect(() => {
    if (!editor) return;
    const marks = editor.createDecorationsCollection(marksOf(breakpoints, at, failed));
    return () => {
      marks.clear();
    };
  }, [editor, breakpoints, at, failed, d.text]);
  useEffect(() => {
    if (editor && at) reveal(editor, at);
  }, [editor, at]);

  if (!program) {
    return d.error ? <LoadError error={d.error} onRetry={d.retry} /> : <EmptyState />;
  }

  return (
    <div className="debugger-view" ref={root}>
      <div className="toolbar">
        <button type="button" className={state ? '' : 'primary'} disabled={busy} onClick={begin}>
          {state ? 'Начать заново…' : 'Начать отладку'}
        </button>
        <button
          type="button"
          disabled={!canRun || !!state.lasting}
          title="До точки останова или до конца, F9"
          onClick={go}
        >
          Продолжить
        </button>
        <button
          type="button"
          disabled={!canRun || !!state.lasting}
          title="Выполнить один оператор вместе с вызовами, F8"
          onClick={step}
        >
          Шаг
        </button>
        <button
          type="button"
          disabled={!canRun || !!state.lasting}
          title="Зайти в следующий вызов оператора, F7"
          onClick={into}
        >
          Зайти
        </button>
        <button
          type="button"
          disabled={!canRun || !!state.lasting || !deep}
          title="Выполнить до возврата в вызвавший код, Shift+F8"
          onClick={out}
        >
          Выйти
        </button>
        <button
          type="button"
          disabled={!canRun || !!state.lasting}
          title="Выполнить до строки с курсором, F4"
          onClick={toCursor}
        >
          До курсора
        </button>
        {busy && (
          <button type="button" onClick={d.cancel}>
            Прервать
          </button>
        )}
        <span className="grow" />
        {state?.status === 'finished' && !readOnly && (
          <button
            type="button"
            disabled={busy}
            title="Сохранить изменения в базе"
            onClick={() => {
              setCommitting(true);
            }}
          >
            Commit…
          </button>
        )}
        {state && (
          <button
            type="button"
            disabled={busy}
            title="Закончить отладку, изменения откатить"
            onClick={() => void d.end(false)}
          >
            Rollback
          </button>
        )}
      </div>
      <div className="debug-notes" role="status">
        {d.error && <div className="debug-note error">{d.error}</div>}
        {!state && d.result && <div className="debug-note info">{d.result}</div>}
        {state &&
          notes(state).map((n) => (
            <div key={n.text} className={`debug-note ${n.kind}`}>
              {n.text}
            </div>
          ))}
        {paused && state.lasting && (
          <div className="debug-note">
            <button
              type="button"
              disabled={busy}
              onClick={() => void d.run('step', { lasting: true })}
            >
              Всё равно выполнить
            </button>
          </div>
        )}
      </div>
      <div className="debug-body">
        <div className="debug-source">
          <SqlEditor
            key={d.unit}
            path={`${connId}/${docId}/debug/${d.unit}.sql`}
            connId={connId}
            value={d.text}
            readOnly
            onMount={setEditor}
            onOpenObject={onOpenObject}
          />
        </div>
        <Splitter size={width} onResize={setWidth} after />
        <div className="debug-side" style={{ width }}>
          {state ? (
            <>
              {deep && <StackPanel frames={state.frames} level={d.level} onPick={d.setLevel} />}
              <div className="debug-scroll">
                <VariablesPanel vars={frame?.vars ?? []} />
              </div>
              {program.outputs.length > 0 && (
                <RowsPanel
                  title={target.kind === 'function' ? 'Результат функции' : 'Строки SUSPEND'}
                  columns={program.outputs}
                  rows={d.rows}
                  total={state.suspended}
                />
              )}
            </>
          ) : (
            <Limits block={target.block !== ''} kind={target.kind} />
          )}
        </div>
      </div>
      {asking && (
        <ParamsDialog
          names={program.params.map((p) => p.param)}
          initial={last}
          hints={program.params}
          submit="Начать"
          onSubmit={(values) => {
            setAsking(false);
            setLast(values);
            void d.start(values);
          }}
          onCancel={() => {
            setAsking(false);
          }}
        />
      )}
      {committing && (
        <CommitDialog
          prod={prod}
          onConfirm={() => {
            setCommitting(false);
            void d.end(true);
          }}
          onCancel={() => {
            setCommitting(false);
          }}
        />
      )}
    </div>
  );
}

// Limits tell how a run under the debugger differs from one on the server.
function Limits({ block, kind }: { block: boolean; kind: string }) {
  return (
    <div className="debug-limits">
      <p>
        Точка останова ставится щелчком слева от номера строки или клавишей F5. F8 выполняет один
        оператор, F7 заходит в вызов, Shift+F8 выходит из него, F9 продолжает до точки останова, F4
        — до курсора.
      </p>
      <p>Что важно знать:</p>
      <ul>
        <li>
          {block ? 'Блок' : kind === 'function' ? 'Функция' : 'Процедура'} действительно меняет
          данные, но в отдельной транзакции. Без Commit всё откатывается, а до этого строки остаются
          заблокированными.
        </li>
        <li>
          Генераторы не возвращаются. Автономные транзакции внутри триггеров и вызовов, в которые вы
          не зашли, тоже не отменить.
        </li>
        <li>
          Запросы и триггеры сервер выполняет целиком. Поэтому нельзя зайти в функцию внутри запроса
          или условной части выражения: после AND и OR, в CASE.
        </li>
        <li>
          В процедуру из SELECT … FROM зайти можно, если запрос просто перебирает её строки: без
          соединений, сортировки, FIRST, агрегатов и вложенных запросов.
        </li>
        <li>
          Пока есть точки останова в других процедурах, отладчик сам заходит во все вызовы. Так
          выполнение идёт медленнее.
        </li>
        {block ? (
          <li>
            Это копия текста: правки в редакторе на неё не влияют. Незакоммиченных изменений
            редактора блок не видит, а на строках, которые они затронули, возможен конфликт
            блокировок.
          </li>
        ) : (
          <li>
            Операторы идут с вашими правами, а не с правами отлаживаемого кода. Поэтому с SQL
            SECURITY DEFINER и правами, выданными ему самому, результат может отличаться.
          </li>
        )}
        <li>Обработчики WHEN … DO пока не выполняются: на ошибке отладка заканчивается.</li>
      </ul>
    </div>
  );
}
