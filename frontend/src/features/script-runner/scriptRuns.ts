import { CancelScript, RunScript } from '../../wailsjs/go/api/App';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { ScriptRuns } from './runs';

// scriptRuns are the script runs of the window.
export const scriptRuns = new ScriptRuns({
  run: (connId, runId, text, opt) =>
    RunScript(connId, runId, text, opt.continueOnError, opt.autoDDL),
  cancel: CancelScript,
  onProgress: (fn) => {
    EventsOn('script:progress', fn);
  },
  onDone: (fn) => {
    EventsOn('script:done', fn);
  },
});
